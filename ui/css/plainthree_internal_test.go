package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/rules"
)

func TestTheThirdBatchReadsOnceAtParse(t *testing.T) {
	cases := map[string]any{
		"font-feature-settings: \"liga\" 0, \"kern\"":    `"kern", "liga" 0`,
		"white-space-trim: discard-after discard-before": "discard-before discard-after",
		"text-emphasis-position: under left":             "under left",
	}
	for text, want := range cases {
		d := declaration(t, text)
		value, read := d.Specified()
		require.True(t, read, text)
		assert.Equal(t, want, value, text)
	}
	texts := []string{"flex-line-count: 2", "hyphenate-limit-chars: 6 auto 3", "perspective-origin: right 10px top 20%"}
	for _, text := range texts {
		d := declaration(t, text)
		value, read := d.Specified()
		assert.True(t, read, text)
		assert.NotNil(t, value, text)
	}
}

func TestTheThirdBatchOfTheElementIsReadThenResolved(t *testing.T) {
	x := &ctx{c: computed.Blank(), parent: computed.Blank(), em: 10, rem: 16}

	count, _ := readWhole(component(t, "flex-line-count: calc(0.2 * 2)"))
	assert.Equal(t, 1, x.resolveLineCount(count), "below 1 is 1")
	count, _ = readWhole(items(componentsOf("2.5"))[0])
	assert.Equal(t, 3, x.resolveLineCount(count), "halves up")

	chars, ok := readHyphenChars(items(componentsOf("6 auto")))
	require.True(t, ok)
	got := x.resolveHyphenChars(chars)
	assert.Equal(t, computed.HyphenLimit{N: 6}, got.Limits[0])
	assert.True(t, got.Limits[1].Auto)
	assert.Equal(t, got.Limits[1], got.Limits[2], "the third copies the second")
	assert.Equal(t, 1, got.Count, "auto after the first is unsaid")

	at, ok := readPosition(items(componentsOf("right 1em bottom")))
	require.True(t, ok)
	origin := x.resolvePerspectiveOrigin(at)
	assert.InDelta(t, -10, origin.Width.Px, 1e-6, "from the right: the rest of 100%")
	assert.InDelta(t, 100, origin.Width.Percent, 1e-6)
	assert.InDelta(t, 100, origin.Height.Percent, 1e-6)
}

// Placing what was read computes as reading on the element did.
func TestPlacingTheThirdBatchComputesAsReadingDoes(t *testing.T) {
	t.Parallel()

	decls := `font-size: 20px; font-feature-settings: "smcp"; white-space-trim: discard-inner;
text-emphasis-position: under; flex-line-count: calc(1.5 + 1); hyphenate-limit-chars: 5 2 3;
perspective-origin: left 1em top 25%`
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

	assert.Equal(t, `"smcp"`, placed.FeatureSettings)
	assert.Equal(t, "discard-inner", placed.WhiteSpaceTrim)
	assert.Equal(t, "under", placed.EmphasisPosition)
	assert.Equal(t, 3, placed.OwnFlex().LineCount)
	assert.Equal(t, computed.HyphenChars{Limits: [3]computed.HyphenLimit{{N: 5}, {N: 2}, {N: 3}}, Count: 3},
		placed.Hyphenation.Chars)
	assert.InDelta(t, 20, placed.PerspectiveOrigin.Width.Px, 1e-6)
	assert.InDelta(t, 25, placed.PerspectiveOrigin.Height.Percent, 1e-6)

	assert.Equal(t, read.FeatureSettings, placed.FeatureSettings)
	assert.Equal(t, read.WhiteSpaceTrim, placed.WhiteSpaceTrim)
	assert.Equal(t, read.EmphasisPosition, placed.EmphasisPosition)
	assert.Equal(t, read.OwnFlex().LineCount, placed.OwnFlex().LineCount)
	assert.Equal(t, read.Hyphenation, placed.Hyphenation)
	assert.Equal(t, read.PerspectiveOrigin, placed.PerspectiveOrigin)
}
