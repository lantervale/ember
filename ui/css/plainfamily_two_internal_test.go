package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/rules"
)

// The second batch of plain longhands, those named by their constants,
// read at parse, each in its own type.
func TestTheSecondBatchOfPlainLonghandsReadOnceAtParse(t *testing.T) {
	cases := map[string]any{
		"flex-wrap: wrap-reverse":            computed.WrapReverse,
		"font-palette: --warm":               "--warm",
		"text-transform: Uppercase":          computed.TextTransform{Case: computed.Uppercase},
		"dominant-baseline: Middle":          "middle",
		"font-variant-ligatures: none":       "none",
		"font-variant-numeric: tabular-nums": "tabular-nums",
		"text-justify: distribute":           "inter-character",
		"text-align-last: Right":             "right",
		"color-scheme: light dark":           computed.SchemeLight | computed.SchemeDark,
		"initial-letter: 3 2":                computed.InitialLetter{Size: 3, Sink: 2},
	}
	for text, want := range cases {
		d := declaration(t, text)
		value, read := d.Specified()
		require.True(t, read, text)
		assert.Equal(t, want, value, text)
	}
}

// Placing what a plain longhand of the second batch read computes as
// reading on the element did.
func TestPlacingTheSecondBatchComputesAsReadingDoes(t *testing.T) {
	t.Parallel()

	decls := `flex-wrap: wrap; text-transform: capitalize; font-variant-numeric: oldstyle-nums; color-scheme: dark;
font-variation-settings: "wght" 650; text-justify: distribute; alignment-baseline: middle`
	placed := computedOf(t, decls)

	fresh := sheet(t, "p { "+decls+" }")
	for i := range fresh.Rules[0].Declarations() {
		decl := &fresh.Rules[0].Declarations()[i]
		*decl = rules.NewDeclaration(rules.Parts{Name: decl.Name(), Source: decl.Source()})
	}
	p := el(dom.P, "p")
	root := page(p)
	tr := NewTransitions()
	tr.SetMedia(Media{Width: 400, Height: 300})
	tr.Compute(root, []*Sheet{fresh})
	read := styleOf(p)

	assert.Equal(t, computed.Wrap, placed.OwnFlex().Wrap)
	assert.Equal(t, computed.TextTransform{Case: computed.Capitalize}, placed.TextTransform)
	assert.Equal(t, "oldstyle-nums", placed.FontVariant.Numeric)
	assert.Equal(t, computed.SchemeDark, placed.ColorScheme)
	assert.Equal(t, []computed.FontVariation{{Tag: "wght", Value: 650}}, placed.Font.Variations)
	assert.Equal(t, "inter-character", placed.Justify)
	assert.Equal(t, "middle", placed.Baseline.Alignment)

	assert.Equal(t, read.OwnFlex().Wrap, placed.OwnFlex().Wrap)
	assert.Equal(t, read.TextTransform, placed.TextTransform)
	assert.Equal(t, read.FontVariant, placed.FontVariant)
	assert.Equal(t, read.ColorScheme, placed.ColorScheme)
	assert.Equal(t, read.Font.Variations, placed.Font.Variations)
	assert.Equal(t, read.Justify, placed.Justify)
	assert.Equal(t, read.Baseline, placed.Baseline)
}
