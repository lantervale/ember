package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/rules"
	"github.com/lantervale/ember/ui/internal/values"
)

func TestFontSizeIsReadThenResolvedWithItsFlags(t *testing.T) {
	cases := map[string]values.FontSize{
		"font-size: Large":   {Kind: values.FontSizeKeyword, Keyword: 5},
		"font-size: smaller": {Kind: values.FontSizeSmaller},
		"font-size: larger":  {Kind: values.FontSizeLarger},
	}
	for text, want := range cases {
		got, ok := readFontSize(component(t, text))
		require.True(t, ok, text)
		assert.Equal(t, want, got, text)
	}
	px, _ := readFontSize(component(t, "font-size: 12px"))
	assert.True(t, px.AbsoluteUnit, "a pixel size is absolute")
	em, _ := readFontSize(component(t, "font-size: 1.5em"))
	assert.False(t, em.AbsoluteUnit, "an em follows the font")
	_, ok := readFontSize(component(t, "font-size: 50%"))
	assert.True(t, ok)

	parent := computed.Blank()
	parent.Font.Size = 20
	x := &ctx{c: computed.Blank(), parent: parent, em: 20, rem: 16}
	assert.InDelta(t, 30, x.resolveFontSize(em), 1e-6)
	assert.Equal(t, int8(0), x.c.Font.Keyword)
	assert.False(t, x.c.Font.Absolute, "the parent's is not absolute, nor the em")
	assert.InDelta(t, 12, x.resolveFontSize(px), 1e-6)
	assert.True(t, x.c.Font.Absolute)
	smaller, _ := readFontSize(component(t, "font-size: smaller"))
	assert.InDelta(t, 20/1.2, x.resolveFontSize(smaller), 1e-5)
}

func TestFontSizeReadsOnceAtParse(t *testing.T) {
	for _, text := range []string{"font-size: 12px", "font-size: x-large", "font-size: calc(1em + 2px)"} {
		d := declaration(t, text)
		value, read := d.Specified()
		assert.True(t, read, text)
		assert.NotNil(t, value, text)
	}
}

// Placing what font-size read computes as reading on the element did, the
// flags included: the keyword kept for the font shorthand's text, and
// whether the size is absolute.
func TestPlacingFontSizeComputesAsReadingDoes(t *testing.T) {
	t.Parallel()

	for _, decls := range []string{"font-size: 150%", "font-size: x-large", "font-size: 1.5em", "font-size: 13px"} {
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

		assert.Equal(t, read.Font.Size, placed.Font.Size, decls)
		assert.Equal(t, read.Font.Keyword, placed.Font.Keyword, decls)
		assert.Equal(t, read.Font.Absolute, placed.Font.Absolute, decls)
	}
	large := computedOf(t, "font-size: x-large")
	assert.InDelta(t, 24, large.Font.Size, 1e-6)
	assert.Equal(t, int8(6), large.Font.Keyword)
	fixed := computedOf(t, "font-size: 13px")
	assert.True(t, fixed.Font.Absolute)
}
