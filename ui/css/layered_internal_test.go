package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
)

// A layer language reads a list layer by layer on its commas, with nothing
// of the element; one layer that reads as nothing is the whole list read as
// nothing.
func TestALayerLanguageReadsItsListOnTheCommas(t *testing.T) {
	t.Parallel()
	l := layersOf(readTiling).language()

	tilingsRead, ok := l.read(items(componentsOf("repeat-x, space round , no-repeat")))
	require.True(t, ok)
	assert.Equal(t, []computed.BackgroundRepeat{
		{X: computed.TileRepeat, Y: computed.TileNoRepeat},
		{X: computed.TileSpace, Y: computed.TileRound},
		{X: computed.TileNoRepeat, Y: computed.TileNoRepeat},
	}, tilingsRead)

	_, ok = l.read(items(componentsOf("repeat, nope")))
	assert.False(t, ok, "a layer that is none of its words")
	_, ok = l.read(nil)
	assert.False(t, ok, "no layer at all")
	assert.Nil(t, l.write, "written by its type")
}

// The engine's half resolves each layer the language read on the element
// into the list stored, through the two halves met in the table.
func TestLayersMetAreReadThenPlaced(t *testing.T) {
	t.Parallel()
	get := func(c *computed.Computed) *[]computed.BackgroundSize { return &c.BackgroundSizes }
	p := met(sizeLayers(get).engine(), layersOf(readLayerSize).language().prop())
	tokens := items(componentsOf("cover, 2em auto, 50%"))

	placed := &ctx{c: initialStyle(), em: 10}
	value, ok := p.read(tokens)
	require.True(t, ok)
	p.place(placed, value)

	assert.Equal(t, []computed.BackgroundSize{
		{Scale: computed.ScaleCover},
		{Width: computed.Px(20), Height: computed.Length{}},
		{Width: percentLength(50), Height: computed.Length{}},
	}, placed.c.BackgroundSizes)
	require.NotNil(t, p.late)
	require.NotNil(t, p.settle)
	assert.PanicsWithValue(t,
		"css: a string placed on a longhand reading []values.LayerSize",
		func() { p.place(placed, "cover") },
	)
}

// Layers that need nothing of the element are stored as read and flip
// halfway, whatever the list's length.
func TestStillLayersAreStoredAsRead(t *testing.T) {
	t.Parallel()
	get := func(c *computed.Computed) *[]computed.MaskMode { return &c.OwnRare().MaskModes }
	p := met(stillLayers(get).engine(), layersOf(readWordOf(maskModes)).language().prop())

	x := &ctx{c: initialStyle()}
	value, ok := p.read(items(componentsOf("alpha, LUMINANCE")))
	require.True(t, ok)
	p.place(x, value)

	assert.Equal(t, []computed.MaskMode{computed.MaskAlpha, computed.MaskLuminance}, x.c.OwnRare().MaskModes)
	assert.Equal(t, discrete, p.anim.kind, "flips halfway")
}
