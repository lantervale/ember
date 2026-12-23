package css //nolint:testpackage // reads the unexported An+B reader and writer

import (
	"testing"

	"github.com/lantervale/ember/ui/internal/selectors"
)

func TestAnPlusBIsReadAsCSSSyntaxHasIt(t *testing.T) {
	for src, want := range map[string]string{
		"odd":               "2n+1",
		"EVEN":              "2n",
		"7":                 "7",
		"-3":                "-3",
		"1n+0":              "n",
		"n+0":               "n",
		"-n+0":              "-n",
		"N":                 "n",
		"+n+3":              "n+3",
		" +n + 7 ":          "n+7",
		"  N- 123":          "n-123",
		"n- 10":             "n-10",
		"-n\n- 1":           "-n-1",
		" 23n\n\n+\n\n123 ": "23n+123",
		"2n-1":              "2n-1",
		"-2n+5":             "-2n+5",
	} {
		a, b, ok := anPlusB(trim(componentsOf(src)))
		if !ok {
			t.Errorf("%q is refused", src)
			continue
		}
		if got := selectors.AnPlusB(a, b); got != want {
			t.Errorf("%q is written %q, want %q", src, got, want)
		}
	}
}

func TestAnPlusBRefusesTheSpacesItDoesNotAllow(t *testing.T) {
	for _, src := range []string{"n- 1 2", "n-b1", "n-+1", "n-1n", "-n -b1", "-1n- b1", "-n-13b1", "-n-+1",
		"-n+n", "+ 1n", "  n +12 3", "  12 n ", "+12n-0+1", "+12N -- 1", "+12 N ", "+ n + 7", "1.5n", "", "+-n"} {
		if a, b, ok := anPlusB(componentsOf(src)); ok {
			t.Errorf("%q is read as %d and %d", src, a, b)
		}
	}
}

func TestAnNthSelectorIsWrittenWithItsArgumentInItsShortestForm(t *testing.T) {
	for src, want := range map[string]string{
		"li:nth-child( +n + 7 )":          "li:nth-child(n+7)",
		"li:NTH-LAST-CHILD(odd)":          "li:nth-last-child(2n+1)",
		"p:nth-of-type(1n+0).x":           "p:nth-of-type(n).x",
		"p:nth-last-of-type(-n\n- 1) > a": "p:nth-last-of-type(-n-1) > a",
	} {
		sels, err := ParseSelectors(src)
		if err != nil || len(sels) != 1 {
			t.Errorf("%q: %v", src, err)
			continue
		}
		if got := selectorWritten(sels[0]); got != want {
			t.Errorf("%q is written %q, want %q", src, got, want)
		}
	}
	if _, err := ParseSelectors("li:nth-child(+ 1n)"); err == nil {
		t.Error("li:nth-child(+ 1n) is read")
	}
}

func TestASelectorIsWrittenAsCSSOMWritesIt(t *testing.T) {
	for src, want := range map[string]string{
		"*::part(foo):hover":          "::part(foo):hover",
		"*|*:has(*)":                  ":has(*)",
		"*:has( > a , ~ b.c )":        ":has(> a, ~ b.c)",
		"*.a":                         ".a",
		"*":                           "*",
		"* > *":                       "* > *",
		":is(div )":                   ":is(div)",
		":IS(ul,ol,.list) > [hidden]": ":is(ul, ol, .list) > [hidden]",
		":where(:hover,:focus)":       ":where(:hover, :focus)",
		"button:not( :disabled,.x )":  "button:not(:disabled, .x)",
		".a.b ~ .c.d:is(span.e + .f, .g.h > .i.j .k)": ".a.b ~ .c.d:is(span.e + .f, .g.h > .i.j .k)",
		"[att=val]":                       `[att="val"]`,
		"a[hreflang|='en']":               `a[hreflang|="en"]`,
		"[att~=val][x^=y][z$=w][q*=r]":    `[att~="val"][x^="y"][z$="w"][q*="r"]`,
		"[|att]":                          "[att]",
		`.visible\!`:                      `.visible\!`,
		`#\30 zonk`:                       `#\30 zonk`,
		`[ns\:foo]`:                       `[ns\:foo]`,
		`[\30 zonk]`:                      `[\30 zonk]`,
		`[foo="bar" s]`:                   `[foo="bar" s]`,
		`\\`:                              `\\`,
		"p:lang( ja )":                    "p:lang(ja)",
		"::part( -foo bar )":              "::part(-foo bar)",
		`::part(\(foo)`:                   `::part(\(foo)`,
		`::highlight(\31\32\33)`:          `::highlight(\31 23)`,
		":is(:total-nonsense, #test-div)": ":is(:total-nonsense, #test-div)",
		":where(,,,)":                     ":where(, , , )",
		"[*|att=x]":                       `[*|att="x"]`,
		`[A="x" I]`:                       `[a="x" i]`,
		`[data-x="a\"b\\c"]`:              `[data-x="a\"b\\c"]`,
	} {
		sels, err := ParseSelectors(src)
		if err != nil || len(sels) != 1 {
			t.Errorf("%q: %v", src, err)
			continue
		}
		if got := selectorWritten(sels[0]); got != want {
			t.Errorf("%q is written %q, want %q", src, got, want)
		}
	}
}
