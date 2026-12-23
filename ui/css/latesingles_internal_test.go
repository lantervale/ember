package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/rules"
)

// singleLonghands are the described longhands with a type of their own,
// each with values it takes, which settle late when read through variables.
//
//nolint:gochecknoglobals // a test corpus
var singleLonghands = map[string][]string{
	"-webkit-text-fill-color": {"red", "currentcolor", "rgb(0 0 255 / 50%)", "light-dark(red, blue)"},
	"anchor-name":             {"none", "--a", "--a, --b"},
	"anchor-scope":            {"none", "all", "--a"},
	"container-type":          {"normal", "size", "inline-size", "scroll-state"},
	"content": {
		"normal", "none", `"a" attr(data-x)`, `counter(c) "/" counters(c, ".")`, `url(a.png) / "alt"`, "open-quote",
	},
	"counter-increment": {"none", "c", "c 2 d -1", "c calc(1 + 2)"},
	"counter-reset":     {"none", "c", "c 5", "reversed(c) 3"},
	"counter-set":       {"none", "c 4"},
	"display": {
		"block", "inline", "flex", "inline-grid", "none", "contents", "table-cell", "list-item", "block flow-root",
	},
	"font-style": {"normal", "italic", "oblique", "oblique 14deg"},
	"grid-template-columns": {
		"none", "1fr 2fr", "repeat(3, 100px)", "[a] 1fr [b]", "subgrid", "repeat(auto-fill, minmax(10px, 1fr))",
	},
	"grid-template-rows":     {"none", "100px auto", "repeat(2, 1fr)", "subgrid [a] repeat(2, [b])"},
	"hyphenate-character":    {"auto", `"-"`, `"\2010"`},
	"justify-content":        {"normal", "center", "space-between", "left", "safe end"},
	"line-clamp":             {"none", "3", "auto", "2 -webkit-legacy"},
	"list-style-type":        {"disc", "none", "decimal", `"-"`, "custom"},
	"position-anchor":        {"auto", "--a"},
	"position-area":          {"none", "top left", "span-all", "center", "block-start inline-end"},
	"position-try-fallbacks": {"none", "--a", "flip-block", "--a flip-inline, flip-block"},
	"position-try-order":     {"normal", "most-width", "most-height"},
	"position-visibility":    {"always", "anchors-visible", "no-overflow"},
	"quotes":                 {"auto", "none", `"«" "»"`, `"a" "b" "c" "d"`},
	"scroll-snap-align":      {"none", "start", "center end"},
	"scroll-snap-type":       {"none", "x mandatory", "both proximity", "block"},
	"scrollbar-color": {
		"auto", "red blue", "currentcolor transparent", "light-dark(red, blue) Canvas", "currentcolor light-dark(red, blue)",
	},
	"scrollbar-gutter":     {"auto", "stable", "stable both-edges"},
	"scrollbar-width":      {"auto", "thin", "none"},
	"text-indent":          {"0", "2em", "10%", "1em hanging", "5px each-line hanging"},
	"text-wrap-mode":       {"wrap", "nowrap"},
	"transform-origin":     {"50% 50%", "left top", "10px 20px 5px", "center bottom"},
	"vertical-align":       {"baseline", "sub", "super", "middle", "2px", "-10%"},
	"visibility":           {"visible", "hidden", "collapse"},
	"white-space-collapse": {"collapse", "preserve", "break-spaces"},
	"z-index":              {"auto", "0", "3", "-1", "calc(1 + 2)"},
}

// Every single longhand read through variables settles late; a plain value
// is not late.
func TestASingleLonghandReadThroughVariablesIsLateAtParse(t *testing.T) {
	t.Parallel()

	for name, values := range singleLonghands {
		require.NotNil(t, props[name].late, name)
		d := declaration(t, name+": var(--s)")
		assert.NotNil(t, d.Late(), name)
		_, read := d.Specified()
		assert.False(t, read, name)
		plain := declaration(t, name+": "+values[0])
		assert.Nil(t, plain.Late(), "%s: %s", name, values[0])
	}
}

// Settling a single longhand late computes what the token path computed:
// the same sheet, once as parsed and once with its late values taken away
// so the element substitutes the tokens, gives one style for every value
// of the longhand, the keywords of the cascade, a value it refuses and none,
// under a parent that sets the longhand's last value, on an element with an
// attribute and a counter, in both schemes.
func TestALateSingleValueComputesAsSubstitutingDid(t *testing.T) {
	t.Parallel()

	for name, values := range singleLonghands {
		values = append([]string{"inherit", "initial", "unset", "nope nope", "12px", ""}, values...)
		for _, scheme := range []string{"light", "dark"} {
			for _, value := range values {
				parent := "div { color-scheme: " + scheme + "; color: red; counter-reset: c 7; " +
					name + ": " + values[len(values)-1] + " }"
				sheet := parent + " .p { --s: " + value + "; " + name + ": var(--s) }"
				late := singleStyleUnder(t, sheet, false)
				tokens := singleStyleUnder(t, sheet, true)

				assert.Equal(t, tokens, late, "%s: %s through a variable holding %q", scheme, name, value)
			}
		}
	}
}

// singleStyleUnder is the computed style of a p of class p with a data-x
// attribute, the second of three in a div, under sheet; with tokens, each
// late value is taken away so the element substitutes the tokens itself.
func singleStyleUnder(t *testing.T, sheet string, tokens bool) *computed.Computed {
	t.Helper()
	sh, _ := Parse("single.css", sheet, Browser())
	if tokens {
		for r := range sh.Rules {
			for i := range sh.Rules[r].Declarations() {
				d := &sh.Rules[r].Declarations()[i]
				if d.Late() == nil {
					continue
				}
				*d = rules.NewDeclaration(rules.Parts{Name: d.Name(), Source: d.Source(), Origin: d.Origin()})
			}
		}
	}
	p := el(dom.P, "p", "p")
	p.SetAttr("data-x", "hi")
	div := el(dom.Div, "d")
	div.Append(el(dom.P, "a"), p, el(dom.P, "b"))
	Compute(page(div), []*Sheet{sh})

	return styleOf(p)
}
