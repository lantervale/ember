package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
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

func TestASizeOfEachLayerIsReadWithNothingOfTheElement(t *testing.T) {
	t.Parallel()
	p := layersOf(readLayerSize).language().prop()

	sizes, ok := p.read(items(componentsOf("cover, 2em auto, 50%")))

	require.True(t, ok)
	assert.Equal(t, []values.LayerSize{
		{Scale: computed.ScaleCover},
		{Width: values.NewSize(computed.Fixed, values.Ems(2))},
		{Width: values.NewSize(computed.Fixed, values.Pct(50))},
	}, sizes)
	assert.NotNil(t, p.late)
}

func TestAWordOfEachLayerIsReadInAnyCase(t *testing.T) {
	t.Parallel()

	modes, ok := layersOf(readWordOf(maskModes)).language().prop().read(items(componentsOf("alpha, LUMINANCE")))

	require.True(t, ok)
	assert.Equal(t, []computed.MaskMode{computed.MaskAlpha, computed.MaskLuminance}, modes)
}
