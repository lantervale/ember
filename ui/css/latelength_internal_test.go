package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/rules"
)

// lengthLonghands are the length longhands of the table beside width, the
// sides, the gaps and the sizes among them (lengthField).
//
//nolint:gochecknoglobals // a test corpus
var lengthLonghands = []string{
	"margin-top", "margin-right", "margin-bottom", "margin-left",
	"padding-top", "padding-right", "padding-bottom", "padding-left",
	"top", "right", "bottom", "left",
	"row-gap", "column-gap", "column-width", "column-height",
	"shape-margin", "offset-distance", "text-underline-offset", "perspective",
	"height", "min-width", "min-height", "max-width", "max-height", "flex-basis",
}

// Every length longhand read through variables settles late, as width does;
// a logical side keeps the token path, which turns it to the physical one.
func TestALengthLonghandReadThroughVariablesIsLateAtParse(t *testing.T) {
	t.Parallel()

	for _, name := range lengthLonghands {
		d := declaration(t, name+": var(--l)")
		assert.NotNil(t, d.Late(), name)
		_, read := d.Specified()
		assert.False(t, read, name)

		plain := declaration(t, name+": 2px")
		assert.Nil(t, plain.Late(), name)
	}
	for _, text := range []string{
		"padding-inline-start: var(--l)",
		"margin-block-end: calc(var(--l) * 2)",
		"inset-inline-start: var(--l)",
		"padding-top: if(style(--x): 1px; else: var(--l))",
		"height: --twice(var(--l))",
	} {
		d := declaration(t, text)
		assert.Nil(t, d.Late(), text)
	}
}

// Settling a length late computes what the token path computed: the same
// sheet, once as parsed and once with its late values taken away so the
// element substitutes the tokens, gives one style, on every length
// longhand and the values a length takes through a variable.
func TestALateLengthComputesAsSubstitutingDid(t *testing.T) {
	t.Parallel()

	values := []string{
		"2em", "0", "-5px", "10%", "calc(1px + 10%)", "auto", "none", "min-content", "fit-content(20px)",
		"calc(sibling-index() * 10px)", "random(--k, 1px, 100px)", "inherit", "initial", "nope", "", "12",
		"calc(infinity * 1px)", "round(7px, 5px)", "anchor-size(width)", "env(nope, 7px)",
	}
	for _, name := range lengthLonghands {
		for _, value := range values {
			sheet := ".p { --l: " + value + "; " + name + ": var(--l); margin-inline: var(--l) }"
			late := lengthStyleUnder(t, sheet, false)
			tokens := lengthStyleUnder(t, sheet, true)

			assert.Equal(t, tokens, late, "%s through a variable holding %q", name, value)
		}
	}
}

// lengthStyleUnder is the computed style of a div of class p, the second
// of three in a parent with a font size and a size, under sheet; with
// tokens, each late value is taken away so the element substitutes the
// tokens itself.
func lengthStyleUnder(t *testing.T, sheet string, tokens bool) *computed.Computed {
	t.Helper()
	sh, warns := Parse("length.css", "html { font-size: 20px } .d { font-size: 16px } "+sheet, Browser())
	require.Empty(t, warns)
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
	p := el(dom.Div, "p", "p")
	p.SetAttr("data-w", "11px")
	div := el(dom.Div, "d", "d")
	div.Append(el(dom.Div, "a"), p, el(dom.Div, "b"))
	Compute(page(div), []*Sheet{sh})

	return styleOf(p)
}
