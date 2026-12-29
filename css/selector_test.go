package css //nolint:testpackage // reads the package's selectors

import (
	"errors"
	"strings"
	"testing"

	"github.com/lantervale/ember/internal/dom"
)

func mustSelector(t *testing.T, src string) Selector {
	t.Helper()
	sels, err := ParseSelectors(src)
	if err != nil {
		t.Fatalf("%q: %v", src, err)
	}
	if len(sels) != 1 {
		t.Fatalf("%q: %d selectors", src, len(sels))
	}
	return sels[0]
}

func TestSpecificity(t *testing.T) {
	cases := []struct {
		src  string
		want Specificity
	}{
		{"*", Specificity{0, 0, 0}},
		{"div", Specificity{0, 0, 1}},
		{"DIV.a.b", Specificity{0, 2, 1}},
		{"#x", Specificity{1, 0, 0}},
		{"nav > div p.item:hover", Specificity{0, 2, 3}},
		{"#a #b .c", Specificity{2, 1, 0}},
		{":not(#a, .b)", Specificity{1, 0, 0}},
		{"button:not(:disabled):focus-visible", Specificity{0, 2, 1}},
		{":root", Specificity{0, 1, 0}},
		{"p:first-child:last-child", Specificity{0, 2, 1}},
		{`input[type="checkbox"][checked]`, Specificity{0, 2, 1}},
		{"h2 + p ~ .x", Specificity{0, 1, 2}},
		{":is(#a, .b) span", Specificity{1, 0, 1}},
		{"div:where(#a, .b) span", Specificity{0, 0, 2}},
		{"button:enabled:only-child", Specificity{0, 2, 1}},
		{"li:nth-last-child(2):first-of-type", Specificity{0, 2, 1}},
	}
	for _, c := range cases {
		if got := mustSelector(t, c.src).Specificity(); got != c.want {
			t.Errorf("%q: got %v, want %v", c.src, got, c.want)
		}
	}
}

func TestSelectorString(t *testing.T) {
	for _, src := range []string{`input[type="range"]`, "nav > div p.item:hover", "#a .b", "button:not(:disabled)",
		"h2 + p ~ ul > li", "a:is(.x, .y)"} {
		if got := mustSelector(t, src).String(); got != src {
			t.Errorf("got %q, want %q", got, src)
		}
	}
}

func TestMatches(t *testing.T) {
	a1 := el(dom.Span, "", "item")
	a1.SetAttr("title", "tip")
	a2 := el(dom.Span, "", "item", "on")
	dom.SetState(a2, dom.Hover, true)
	a3 := el(dom.Span, "last")
	dom.SetState(a3, dom.Disabled, true)
	ul := with(el(dom.Div, ""),
		with(el(dom.P, ""), dom.NewText("x "), a1, dom.NewText(" y")),
		with(el(dom.P, ""), a2),
		with(el(dom.P, ""), a3),
	)
	nav := with(el(dom.Nav, "main"), ul)
	body := topOf(with(el(dom.Body, ""), nav))

	cases := []struct {
		src  string
		e    *dom.Node
		want bool
	}{
		{"span", a1, true},
		{"SPAN", a1, true},
		{"*", a1, true},
		{"nav span", a1, true},
		{"nav > span", a1, false},
		{"nav > div > p > span", a1, true},
		{"body p > span.item", a2, true},
		{"#main span#last", a3, true},
		{".item.on", a1, false},
		{".item.on", a2, true},
		{"span:hover", a2, true},
		{"span:hover", a1, false},
		{"span:disabled", a3, true},
		{"span:not(:disabled)", a3, false},
		{"span:not(.on, #last)", a1, true},
		{"span:not(.on, #last)", a2, false},
		{"p:first-child > span", a1, true},
		{"p:first-child > span", a2, false},
		{"p:last-child span", a3, true},
		{"span:first-child:last-child", a1, true},
		{":root", body, true},
		{":root", nav, false},
		{"body:first-child", body, false},
		{"div nav", ul, false},
		{":not(nav span)", a1, false},
		{"section span", a1, false},
		{"[title]", a1, true},
		{`span[title="tip"]`, a1, true},
		{`span[title=tip]`, a1, true},
		{`span[title="Tip"]`, a1, false},
		{"[title]", a2, false},
		{"[ID=last]", a3, true},
		{`[class="item on"]`, a2, true},
	}
	for _, c := range cases {
		if got := mustSelector(t, c.src).Matches(c.e); got != c.want {
			t.Errorf("%q on <%s>: got %v", c.src, dom.TagOf(c.e), got)
		}
	}
}

func TestParseSelectorsErrors(t *testing.T) {
	for _, src := range []string{"", "p,", ".", "p span > ", "p ~ ", "+ p", "[x^y]", "[x=y z]", "[x=y s i]", "[x^=]",
		"[=y]", "[x=]", "p|span",
		":hover()", ":not()", "p::nope", "p::before:hover", "p::before span", "p::after::before", "p:: before", "p.b#1x",
		":not(::before)", "p:not(::highlight(foo))", ":not(.a, ::after)"} {
		if _, err := ParseSelectors(src); err == nil {
			t.Errorf("%q: no error", src)
		}
	}
}

func TestSelectorNamesFoldOnlyASCIICase(t *testing.T) {
	for _, src := range []string{"p:FiRSt-cHIlD", ":LinK", "P", ":lAnG(en)", "p::BeFoRe"} {
		if _, err := ParseSelectors(src); err != nil {
			t.Errorf("%q: %v", src, err)
		}
	}
	for _, src := range []string{"p:fİrst-child", "p:fırst-child", ":linK"} {
		if _, err := ParseSelectors(src); err == nil {
			t.Errorf("%q: a letter outside ASCII folds to none of a name's", src)
		}
	}
}

func TestNthChild(t *testing.T) {
	var rows []*dom.Node
	body := el(dom.Tbody, "")
	for range 6 {
		r := el(dom.Tr, "")
		body.Append(dom.NewText(" "), r)
		rows = append(rows, r)
	}
	for src, want := range map[string][]bool{
		"tr:nth-child(odd)":    {true, false, true, false, true, false},
		"tr:nth-child(even)":   {false, true, false, true, false, true},
		"tr:nth-child(3)":      {false, false, true, false, false, false},
		"tr:nth-child(3n)":     {false, false, true, false, false, true},
		"tr:nth-child(2n + 1)": {true, false, true, false, true, false},
		"tr:nth-child(-n + 2)": {true, true, false, false, false, false},
		"tr:nth-child(n+5)":    {false, false, false, false, true, true},
		"tr:nth-child(+3n-1)":  {false, true, false, false, true, false},
	} {
		s := mustSelector(t, src)
		for i, r := range rows {
			if got := s.Matches(r); got != want[i] {
				t.Errorf("%s on row %d: %v", src, i+1, got)
			}
		}
		if s.Specificity() != (Specificity{0, 1, 1}) {
			t.Errorf("%s: specificity %v", src, s.Specificity())
		}
	}
	if _, err := ParseSelectors("tr:nth-child(x)"); err == nil {
		t.Error("tr:nth-child(x) parsed")
	}
}

// TestOnlyAnAAndAnAreaAreLinks: an href is held on any element, and makes a link of these two,
// as in Chrome (TestOnlyAnAAndAnAreaAreLinksAsInChrome).
func TestOnlyAnAAndAnAreaAreLinks(t *testing.T) {
	link, anyLink := mustSelector(t, ":link"), mustSelector(t, ":any-link")
	held := mustSelector(t, "[href]")

	for name, want := range map[string]bool{
		"a": true, "area": true, "div": false, "link": false, "base": false, "button": false, "x-link": false,
	} {
		n := dom.NewElementNS("http://www.w3.org/1999/xhtml", name)
		n.SetAttr("href", "#x")

		if got := link.Matches(n); got != want || anyLink.Matches(n) != want {
			t.Errorf("a %s with an href is a link: %v, want %v", name, got, want)
		}
		if !held.Matches(n) {
			t.Errorf("a %s does not hold its href", name)
		}
	}
}

func TestLinkMatchesWhatHasAnHrefAndVisitedNothing(t *testing.T) {
	link, plain := el(dom.A, "a"), el(dom.A, "b")
	link.SetAttr("href", "/next")
	if !mustSelector(t, "a:link").Matches(link) || !mustSelector(t, ":any-link").Matches(link) {
		t.Error("an element with an href is a link")
	}
	if mustSelector(t, ":link").Matches(plain) {
		t.Error("an element without an href is no link")
	}
	if mustSelector(t, "a:visited").Matches(link) {
		t.Error("nothing is visited: ui keeps no history")
	}
	sels, err := ParseSelectors("footer a:link, footer a:visited")
	if err != nil || len(sels) != 2 {
		t.Fatalf("a rule naming :visited is kept: %v", err)
	}
}

func TestHeadingMatchesAHeadingByItsLevel(t *testing.T) {
	h1 := el(dom.H1, "h1")
	h3 := el(dom.H3, "h3")
	p := el(dom.P, "p")
	p.SetAttr("role", "heading")
	shifted := el(dom.H2, "shifted")
	reset := el(dom.H1, "reset")
	reset.SetAttr("headingoffset", "1")
	reset.SetAttr("headingreset", "")
	inReset := with(el(dom.Div, ""), reset)
	inReset.SetAttr("headingoffset", "3")
	clamped := el(dom.H6, "clamped")
	outer := with(el(dom.Div, ""), shifted, inReset)
	outer.SetAttr("headingoffset", "2")
	big := with(el(dom.Div, ""), clamped)
	big.SetAttr("headingoffset", "8")
	negative := with(el(dom.Div, ""), h3)
	negative.SetAttr("headingoffset", "-3")
	with(el(dom.Div, ""), h1, p, outer, big, negative)

	for _, c := range []struct {
		sel  string
		e    *dom.Node
		want bool
	}{
		{":heading", h1, true},
		{":heading", p, false},
		{":heading(1)", h1, true},
		{":heading(2)", h1, false},
		{":heading(0, 1, 2)", h1, true},
		{":heading(3)", h3, true},
		{":heading(4)", shifted, true},
		{":heading(2)", reset, true},
		{":heading(9)", clamped, true},
		{"h1:heading(1)", h1, true},
	} {
		if got := mustSelector(t, c.sel).Matches(c.e); got != c.want {
			t.Errorf("%s on #%s: %v, want %v", c.sel, c.e.ID(), got, c.want)
		}
	}
}

func TestHeadingTakesLevelsAsIntegers(t *testing.T) {
	for _, src := range []string{":heading", ":heading(2)", ":heading(99999)", ":heading(0, 1, 2)", ":heading(-1)"} {
		if got := mustSelector(t, src).String(); got != src {
			t.Errorf("%s reads back as %s", src, got)
		}
	}
	for _, src := range []string{":heading()", ":heading(1.0)", ":heading(n)", ":heading(odd)", ":heading(2n+1)",
		":heading(2, 3n)", ":heading(2 of .foo)", ":heading(calc(1))", ":heading(1 2)", ":heading(1,)"} {
		if _, err := ParseSelectors(src); err == nil {
			t.Errorf("%s is read, want it refused", src)
		}
	}
	if got := mustSelector(t, ":heading(1)").Specificity(); got != (Specificity{0, 1, 0}) {
		t.Errorf(":heading(1) weighs %v, want a class", got)
	}
}

func TestAPartTakesTheClassesAndElementsItMayHave(t *testing.T) {
	for _, src := range []string{"::part(foo):focus", "::part(foo):hover", "::part(foo)::before",
		"::part(foo)::first-letter", "::part(foo)::file-selector-button", "::part(foo):is(:focus)",
		"::part(foo):lang(en)", "::part(foo):dir(ltr)", "::part(foo):disabled", "::part(foo):checked",
		"::part(foo):is(ul)", "::part(foo):where(nav ul)", "div::part(foo):hover::after"} {
		s := mustSelector(t, src)
		if got := s.String(); !strings.HasSuffix(got, src) {
			t.Errorf("%s reads back as %s", src, got)
		}
		if s.PseudoElement() != "part" {
			t.Errorf("%s is of ::%s, want ::part", src, s.PseudoElement())
		}
	}
	for _, src := range []string{"::part(foo):has(li)", "::part(foo) + ::part(bar)", "::part(foo):first-child",
		"::part(foo):nth-child(2)", "::part(foo).a", "::part(foo)[a]", "::part(foo) div", "::part(foo):empty",
		"::part(foo)::before:hover", "::part(foo):no-such-class"} {
		if _, err := ParseSelectors(src); err == nil {
			t.Errorf("%s is read, want it refused", src)
		}
	}
}

func TestAnAttributeSelectorTakesANamespaceAndTheSFlag(t *testing.T) {
	e := el(dom.Div, "")
	e.SetAttr("foo", "BAR")
	e.SetAttr("align", "LEFT")
	e.SetAttr("lang", "en-GB")
	for _, c := range []struct {
		sel  string
		want bool
	}{
		{"[*|foo='bar' i]", true},
		{"[*|foo='BAR' s]", true},
		{"[|foo='BAR']", true},
		{"[foo='bar' s]", false},
		{"[align='left']", true},
		{"[align='left' s]", false},
		{"[align='LEFT' S]", true},
		{"[lang|='en']", true},
		{"[*|lang|='en']", true},
		{"*|div[foo]", true},
		{"*|*[foo]", true},
	} {
		if got := mustSelector(t, c.sel).Matches(e); got != c.want {
			t.Errorf("%s: %v, want %v", c.sel, got, c.want)
		}
	}
	for _, src := range []string{"[x|foo]", "[x|foo='bar' i]", "x|div", "|div", "x|*"} {
		_, err := ParseSelectors(src)
		var unread *SelectorError
		if !errors.As(err, &unread) || !unread.unmatched {
			t.Errorf("%s: %v, want it read as matching nothing", src, err)
		}
	}
	for _, src := range []string{"[foo='bar' j]", "[foo='bar' i s]", "[*foo]", "[*|]", "[|]", "[foo|]"} {
		if _, err := ParseSelectors(src); err == nil {
			t.Errorf("%s is read, want it refused", src)
		}
	}
}
