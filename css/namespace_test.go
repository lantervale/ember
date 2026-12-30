package css_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/dom"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

const (
	ofHTML = "http://www.w3.org/1999/xhtml"
	ofSVG  = "http://www.w3.org/2000/svg"
	// prefixed declares s for SVG, and byDefault HTML for a name without a prefix too.
	prefixed  = `@namespace s url(` + ofSVG + `); `
	byDefault = prefixed + `@namespace "` + ofHTML + `"; `
)

// spaces is a page with an a of SVG, of HTML, of no namespace and of one of its own, each of the
// class k and named by its ID, the first in an svg of the ID svg.
type spaces struct {
	doc   *ui.Document
	named []*ui.Node
}

func spacesPage() spaces {
	page := spaces{doc: usual.Document(ui.BrowserSheets())}
	add := func(in *ui.Node, space, name, id string) *ui.Node {
		n := dom.NewElementNS(space, name)
		n.SetAttr("id", id)
		in.Append(n)
		page.named = append(page.named, n)

		return n
	}

	svg := add(page.doc.Body(), ofSVG, "svg", "svg")
	for _, n := range []*ui.Node{
		add(svg, ofSVG, "a", "inSVG"),
		add(page.doc.Body(), ofHTML, "a", "inHTML"),
		add(page.doc.Body(), "", "a", "inNone"),
		add(page.doc.Body(), "urn:own", "a", "inOwn"),
	} {
		n.SetAttr("class", "k")
	}

	return page
}

// taken are the IDs of the elements that text gives a z-index of 7.
func (page spaces) taken(text string) string {
	sheet := css.AddSheet(page.doc, text)
	defer sheet.Remove()

	return page.styled()
}

func (page spaces) styled() string {
	page.doc.Layout(geom.V2(200, 100))
	var ids []string
	for _, n := range page.named {
		if z, _ := css.ComputedValue(page.doc, n, "z-index"); z == "7" {
			ids = append(ids, n.ID())
		}
	}

	return strings.Join(ids, " ")
}

// TestASelectorAsksForANamespace has the elements each selector is of, with SVG declared for s, and
// with HTML as the default beside it. The answers are Chrome 159's.
func TestASelectorAsksForANamespace(t *testing.T) {
	page := spacesPage()
	const every = "inSVG inHTML inNone inOwn"
	for selector, want := range map[string][2]string{
		"a":                {every, "inHTML"},
		"s|a":              {"inSVG", "inSVG"},
		"*|a":              {every, every},
		"|a":               {"inNone", "inNone"},
		"s|*":              {"svg inSVG", "svg inSVG"},
		"#inSVG":           {"inSVG", ""},
		"*|*#inSVG":        {"inSVG", "inSVG"},
		"[id=inSVG]":       {"inSVG", ""},
		".k":               {every, "inHTML"},
		"q|a":              {"", ""},
		"a, q|a":           {"", ""},
		":is(a, q|a)":      {every, "inHTML"},
		":is(#inSVG)":      {"inSVG", ""},
		"*|*:is(#inSVG)":   {"inSVG", "inSVG"},
		"*|*:is(a)":        {every, "inHTML"},
		"*|*:is(s|a)":      {"inSVG", "inSVG"},
		".k:not(s|a)":      {"inHTML inNone inOwn", "inHTML"},
		"*|*.k:not(.k)":    {"", ""},
		"s|svg > a":        {"inSVG", ""},
		"s|svg > s|a":      {"inSVG", "inSVG"},
		"svg > s|a":        {"inSVG", ""},
		"s|svg:has(.k)":    {"svg", "svg"},
		"s|svg:has(> a)":   {"svg", ""},
		"s|svg:has(> s|a)": {"svg", "svg"},
	} {
		t.Run(selector, func(t *testing.T) {
			rule := selector + " { z-index: 7 }"

			assert.Equal(t, want[0], page.taken(prefixed+rule), "without a default")
			assert.Equal(t, want[1], page.taken(byDefault+rule), "with a default")
		})
	}
}

// TestTheDefaultNamespaceInRulesThatHoldRules has an & that is written under the default, as any
// element without a type is, and one that is not written under none. The answers are Chrome 159's.
func TestTheDefaultNamespaceInRulesThatHoldRules(t *testing.T) {
	page := spacesPage()
	for rule, want := range map[string][2]string{
		"s|svg { & s|a { z-index: 7 } }":                    {"inSVG", ""},
		"s|svg { s|a { z-index: 7 } }":                      {"inSVG", "inSVG"},
		"s|svg { > s|a { z-index: 7 } }":                    {"inSVG", "inSVG"},
		"*|*.k { &.k { z-index: 7 } }":                      {"inSVG inHTML inNone inOwn", "inHTML"},
		"*|*.k { *|*& { z-index: 7 } }":                     {"inSVG inHTML inNone inOwn", "inSVG inHTML inNone inOwn"},
		".k { *|*& { z-index: 7 } }":                        {"inSVG inHTML inNone inOwn", "inHTML"},
		"s|a { @media all { z-index: 7 } }":                 {"inSVG", "inSVG"},
		"@scope (s|svg) { s|a { z-index: 7 } }":             {"inSVG", "inSVG"},
		"@scope (s|svg) { :scope { z-index: 7 } }":          {"svg", ""},
		"@scope (s|svg) { & > s|a { z-index: 7 } }":         {"inSVG", ""},
		"@scope (s|svg) { z-index: 7 }":                     {"svg", "svg"},
		"@supports selector(s|a) { *|*#inOwn {z-index: 7}}": {"inOwn", "inOwn"},
		"@supports selector(q|a) { *|*#inOwn {z-index: 7}}": {"", ""},
	} {
		t.Run(rule, func(t *testing.T) {
			assert.Equal(t, want[0], page.taken(prefixed+rule), "without a default")
			assert.Equal(t, want[1], page.taken(byDefault+rule), "with a default")
		})
	}
}

// TestWhereANamespaceIsDeclared has the places where the rule counts, and those where it is dropped.
// The answers are Chrome 159's.
func TestWhereANamespaceIsDeclared(t *testing.T) {
	page := spacesPage()
	for sheet, want := range map[string]string{
		prefixed + "s|a {z-index: 7}":                                              "inSVG",
		"@layer x; " + prefixed + "s|a {z-index: 7}":                               "inSVG",
		"@import 'data:text/css,'; " + prefixed + "s|a {z-index: 7}":               "inSVG",
		"@namespace s 'urn:x'; " + prefixed + "s|a {z-index: 7}":                   "inSVG",
		"@NAMESPACE s '" + ofSVG + "'; s|a {z-index: 7}":                           "inSVG",
		prefixed + "@namespace s nothing; s|a {z-index: 7}":                        "inSVG",
		prefixed + "@namespace; s|a {z-index: 7}":                                  "inSVG",
		"q|b {} " + prefixed + "s|a {z-index: 7}":                                  "inSVG",
		"b {} " + prefixed + "s|a {z-index: 7}":                                    "",
		"@media all {} " + prefixed + "s|a {z-index: 7}":                           "",
		"@media all { " + prefixed + "} s|a {z-index: 7}":                          "",
		"@namespace S '" + ofSVG + "'; s|a {z-index: 7}":                           "",
		"@namespace s '" + ofSVG + "' {} s|a {z-index: 7}":                         "",
		"@namespace s '" + ofSVG + "' more; s|a {z-index: 7}":                      "",
		"@namespace 'urn:own'; a {z-index: 7}":                                     "inOwn",
		"@namespace ''; a {z-index: 7}":                                            "inNone",
		"@namespace e ''; e|a {z-index: 7}":                                        "inNone",
		prefixed + "a[s|class] {z-index: 7}":                                       "",
		"@namespace 'urn:own'; @supports selector(q|a) or (top: 0) {a{z-index:7}}": "inOwn",
	} {
		t.Run(sheet, func(t *testing.T) {
			assert.Equal(t, want, page.taken(sheet))
		})
	}
}

func TestAnAttributeIsAskedForInANamespace(t *testing.T) {
	page := spacesPage()
	of := map[string]*ui.Node{}
	for _, n := range page.named {
		of[n.ID()] = n
	}
	dom.SetAttrNS(of["inSVG"], "urn:t", "x:t", "1")
	dom.SetAttrNS(of["inHTML"], "urn:other", "x:t", "1")
	dom.SetAttrNS(of["inOwn"], "urn:t", "t", "2")
	of["inNone"].SetAttr("t", "1")

	const declared = `@namespace n "urn:t"; @namespace "urn:default"; `
	for selector, want := range map[string]string{
		"*|*[n|t]":           "inSVG inOwn",
		"*|*[n|t='1']":       "inSVG",
		"*|*[t]":             "inNone",
		"*|*[|t]":            "inNone",
		"*|*[*|t]":           "inSVG inHTML inNone inOwn",
		"*|*[q|t]":           "",
		"*|a:not([n|t])":     "inHTML inNone",
		"*|a:is([q|t], [t])": "inNone",
	} {
		assert.Equal(t, want, page.taken(declared+selector+" { z-index: 7 }"), selector)
	}

	// The rule is found again as the attribute comes and goes.
	sheet := css.AddSheet(page.doc, declared+"*|*[n|t] { z-index: 7 }")
	defer sheet.Remove()
	require.Equal(t, "inSVG inOwn", page.styled())
	dom.RemoveAttrNS(of["inSVG"], "urn:t", "t")
	dom.SetAttrNS(of["inHTML"], "urn:t", "t", "")
	assert.Equal(t, "inHTML inOwn", page.styled())
}

// TestANamespaceIsWrittenBackWhereItSaysSomething has selectors as CSSOM writes them, without a
// default namespace and with one that n stands for too (WPT serialize-namespaced-type-selectors).
func TestANamespaceIsWrittenBackWhereItSaysSomething(t *testing.T) {
	page := spacesPage()
	const other = `@namespace o "urn:o"; `
	const both = other + `@namespace "urn:n"; @namespace n "urn:n"; `
	written := func(sheet string) string {
		added := css.AddSheet(page.doc, sheet+" { top: 0 }")
		defer added.Remove()
		rules := added.Rules()

		return strings.TrimSuffix(rules[len(rules)-1], " { top: 0 }")
	}

	for selector, want := range map[string][2]string{
		"e":            {"e", "e"},
		"*":            {"*", "*"},
		"*.c":          {".c", ".c"},
		"|e":           {"|e", "|e"},
		"|*.c":         {"|*.c", "|*.c"},
		"*|e":          {"e", "*|e"},
		"*|*":          {"*", "*|*"},
		"*|*.c":        {".c", "*|*.c"},
		"*|*::before":  {"::before", "*|*::before"},
		"o|e.c":        {"o|e.c", "o|e.c"},
		"o|*.c":        {"o|*.c", "o|*.c"},
		":is(*|*.c)":   {":is(.c)", ":is(*|*.c)"},
		"[o|a='1']":    {`[o|a="1"]`, `[o|a="1"]`},
		"[*|a], [|a]":  {"[*|a], [a]", "[*|a], [a]"},
		"o|e > o|*, e": {"o|e > o|*, e", "o|e > o|*, e"},
	} {
		assert.Equal(t, want[0], written(other+selector), selector)
		assert.Equal(t, want[1], written(both+selector), "%s, with a default", selector)
	}
	assert.Equal(t, "e", written(both+"n|e"), "a prefix of the default")
	assert.Equal(t, ".c", written(both+"n|*.c"))
}

func TestARuleInsertedIsReadByTheNamespacesOfItsSheet(t *testing.T) {
	page := spacesPage()
	sheet := css.AddSheet(page.doc, byDefault+"b { top: 0 }")
	defer sheet.Remove()

	require.NoError(t, css.InsertRule(sheet, 3, "s|a, a { z-index: 7 }"))
	assert.Equal(t, "inSVG inHTML", page.styled())
	assert.Equal(t, "s|a, a { z-index: 7 }", sheet.Rule(3))

	require.Error(t, css.InsertRule(sheet, 3, "q|a { z-index: 7 }"), "a prefix the sheet does not declare")
	require.Error(t, css.InsertRule(sheet, 0, "@namespace s nothing;"))
	require.NoError(t, css.InsertRule(sheet, 2, `@namespace q "urn:own";`))
	require.NoError(t, css.InsertRule(sheet, 4, "q|a { z-index: 7 }"))
	assert.Equal(t, "inSVG inHTML inOwn", page.styled())
}

func TestASheetWritesItsNamespacesBack(t *testing.T) {
	sheet, warns := css.Parse("", `@namespace "urn:n"; @namespace o url(urn:o); o|p { top: 1px }`)
	require.Empty(t, warns)

	assert.Equal(t, `@namespace url("urn:n");
@namespace o url("urn:o");
o|p { top: 1px; }
`, css.SheetText(sheet))
}

func TestANamespaceThatDeclaresNothingIsToldOf(t *testing.T) {
	for text, want := range map[string]string{
		"@namespace s nothing;":     "takes a prefix",
		"b {} @namespace s 'urn:';": "after other rules",
		"s|a { top: 0 }":            `no @namespace declares the prefix "s"`,
	} {
		_, warns := css.Parse("", text, css.Browser())
		if assert.Len(t, warns, 1, text) {
			assert.Contains(t, warns[0].Msg, want)
		}
	}
}
