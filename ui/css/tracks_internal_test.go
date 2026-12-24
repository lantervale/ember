package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func TestTheTracksAndImageWidthsAreReadThenResolved(t *testing.T) {
	_, ok := readAutoTracks(items(componentsOf("minmax(1em, 1fr) 20px")))
	require.True(t, ok)
	got := resolvedOn(t, cascade.Element{}, "font-size: 10px; grid-auto-rows: minmax(1em, 1fr) 20px").OwnGrid().AutoRows
	require.Len(t, got, 2)
	assert.InDelta(t, 10, got[0].Min.Px, 1e-6, "the em resolved on the element")
	assert.Equal(t, computed.Fr, got[0].Max.Kind)
	assert.InDelta(t, 20, got[1].Min.Px, 1e-6)
	assert.Equal(t, got[1].Min, got[1].Max, "one size is both bounds")

	grid := resolvedOn(t, cascade.Element{},
		"font-size: 10px; grid-template-columns: [a] repeat(auto-fill, [b] 2em [c]) 20px [d]")
	tracks := grid.OwnGrid().Columns
	require.Len(t, tracks, 2)
	assert.Equal(t, computed.AutoFill, tracks[0].Count)
	assert.Equal(t, []string{"a"}, tracks[0].Before)
	assert.Equal(t, [][]string{{"b"}, {"c"}}, tracks[0].Names)
	assert.InDelta(t, 20, tracks[0].Tracks[0].Min.Px, 1e-6)
	assert.Equal(t, []string{"d"}, tracks[1].After)
	none := resolvedOn(t, cascade.Element{}, "grid-auto-rows: 1px; grid-template-columns: none")
	assert.Nil(t, none.OwnGrid().Columns)

	_, ok = readImageWidths(items(componentsOf("auto 2 30% 1em")))
	require.True(t, ok)
	four := resolvedOn(t, cascade.Element{}, "font-size: 10px; border-image-width: auto 2 30% 1em")
	sides := four.OwnRare().BorderImageWidth
	assert.Equal(t, computed.ImageWidth{Kind: computed.WidthAuto}, sides.Top)
	assert.Equal(t, computed.ImageWidth{Kind: computed.WidthTimes, V: 2}, sides.Right)
	assert.Equal(t, computed.ImageWidth{Kind: computed.WidthPercent, V: 30}, sides.Bottom)
	assert.Equal(t, computed.ImageWidth{Kind: computed.WidthLength, V: 10}, sides.Left)
	two := resolvedOn(t, cascade.Element{}, "border-image-width: 1px 2px")
	sides = two.OwnRare().BorderImageWidth
	assert.Equal(t, sides.Top, sides.Bottom, "two values: top and bottom, right and left")
	assert.Equal(t, sides.Right, sides.Left)
}

func TestTheTracksAndImageWidthsReadOnceAtParse(t *testing.T) {
	for _, text := range []string{"grid-auto-columns: 1fr 2fr", "border-image-width: 1 2 3", "mask-border-outset: 1em"} {
		d := declaration(t, text)
		value, read := d.Specified()
		assert.True(t, read, text)
		assert.NotNil(t, value, text)
	}
}

// Placing what was read computes as reading on the element did, the
// template lists included, which read on the element still.
func TestPlacingTheTracksComputesAsReadingDoes(t *testing.T) {
	t.Parallel()

	decls := `font-size: 20px; grid-auto-rows: minmax(1em, auto); grid-template-columns: [x] repeat(2, 1em) 1fr;
border-image-width: 1em 10%; border-image-outset: 2`
	placed := resolvedOn(t, cascade.Element{}, decls)

	fresh := sheet(t, "p { "+decls+" }")
	for i := range fresh.Rules[0].Declarations() {
		decl := &fresh.Rules[0].Declarations()[i]
		*decl = readOnTheElement(decl)
	}
	p := el(dom.P, "p")
	root := page(p)
	tr := cascade.NewTransitions()
	tr.SetMedia(Media{Width: 400, Height: 300})
	tr.Compute(root, []*Sheet{fresh})
	read := styleOf(p)

	assert.InDelta(t, 20, placed.OwnGrid().AutoRows[0].Min.Px, 1e-6)
	assert.Equal(t, computed.Auto, placed.OwnGrid().AutoRows[0].Max.Kind)
	assert.Equal(t, []string{"x"}, placed.OwnGrid().Columns[0].Before)
	assert.InDelta(t, 20, placed.OwnGrid().Columns[0].Tracks[0].Min.Px, 1e-6)
	assert.Equal(t, computed.ImageWidth{Kind: computed.WidthLength, V: 20}, placed.OwnRare().BorderImageWidth.Top)
	assert.Equal(t, computed.ImageWidth{Kind: computed.WidthPercent, V: 10}, placed.OwnRare().BorderImageWidth.Right)
	assert.Equal(t, computed.ImageWidth{Kind: computed.WidthTimes, V: 2}, placed.OwnRare().BorderImageOutset.Left)

	assert.Equal(t, read.OwnGrid().AutoRows, placed.OwnGrid().AutoRows)
	assert.Equal(t, read.OwnGrid().Columns, placed.OwnGrid().Columns)
	assert.Equal(t, read.OwnRare().BorderImageWidth, placed.OwnRare().BorderImageWidth)
	assert.Equal(t, read.OwnRare().BorderImageOutset, placed.OwnRare().BorderImageOutset)
}
