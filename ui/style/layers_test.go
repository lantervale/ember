package style_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
	"github.com/lantervale/ember/ui/style"
)

func specifiedOf(t *testing.T, d style.Declaration, name string) any {
	t.Helper()
	assert.Equal(t, name, d.Name())
	specified, read := d.Specified()
	require.True(t, read)

	return specified
}

func TestABackgroundRepeatIsItsTilingsByLayer(t *testing.T) {
	t.Parallel()

	assert.Equal(t, style.RepeatXY(style.TileRepeat, style.TileNoRepeat), style.RepeatX)
	assert.Equal(t, style.RepeatXY(style.TileNoRepeat, style.TileRepeat), style.RepeatY)
	assert.Equal(t, computed.NoRepeat, style.NoRepeat)

	one := specifiedOf(t, style.BackgroundRepeat(style.NoRepeat), "background-repeat")
	assert.Equal(t, []style.BackgroundRepeatKind{style.NoRepeat}, one, "one value is its one layer")
	two := specifiedOf(t, style.BackgroundRepeat(style.Layered(style.RepeatBoth, style.RepeatSpace)), "background-repeat")
	assert.Equal(t, []style.BackgroundRepeatKind{style.RepeatBoth, style.RepeatSpace}, two)
	none := specifiedOf(t, style.BackgroundRepeat(style.Layered[style.BackgroundRepeatKind]()), "background-repeat")
	assert.Equal(t, []style.BackgroundRepeatKind{style.RepeatBoth}, none, "no layer is the one layer of repeat")
	inherited := style.BackgroundRepeat(style.Inherit)
	assert.Equal(t, style.Inherit, inherited.Keyword())
}

func TestABackgroundSizeIsItsLayerSizes(t *testing.T) {
	t.Parallel()

	assert.Equal(t, style.LayerSize{Scale: computed.ScaleCover}, style.SizeCover)
	assert.Equal(t, style.LayerSize{Width: style.Px(8), Height: style.Px(4)}, style.SizeOf(style.Px(8), style.Px(4)))

	one := specifiedOf(t, style.BackgroundSize(style.SizeContain), "background-size")
	assert.Equal(t, []style.LayerSize{style.SizeContain}, one)
	given := []style.LayerSize{style.SizeCover, style.SizeOf(style.Px(8), style.Auto)}
	layers := style.Layered(given...)
	two := specifiedOf(t, style.BackgroundSize(layers), "background-size")
	assert.Equal(t, given, two)
	given[0] = style.SizeContain
	assert.Equal(t, style.SizeCover, layers[0], "Layered copies the caller's slice")
}

func TestAPlaceAlongAnAxisIsAnOffsetFromItsStartOrItsEnd(t *testing.T) {
	t.Parallel()

	assert.Equal(t, values.AxisPosition{Offset: style.Px(6)}, style.FromStart(style.Px(6)))
	assert.Equal(t, values.AxisPosition{Offset: style.Px(9), FromEnd: true}, style.FromEnd(style.Px(9)))
	assert.Equal(t, style.FromStart(style.Percent(0)), style.AtStart, "left and top are 0% from the start")
	assert.Equal(t, style.FromStart(style.Percent(100)), style.AtEnd, "right and bottom alone are 100% from it")
	assert.Equal(t, style.FromStart(style.Percent(50)), style.Centered)
}

func TestABackgroundPositionIsItsTwoLonghands(t *testing.T) {
	t.Parallel()

	group := style.BackgroundPosition(style.FromStart(style.Px(6)), style.Centered)

	settings := group.Settings()
	require.Len(t, settings, 2)
	x := specifiedOf(t, settings[0], "background-position-x")
	assert.Equal(t, []style.AxisPlace{style.FromStart(style.Px(6))}, x)
	y := specifiedOf(t, settings[1], "background-position-y")
	assert.Equal(t, []style.AxisPlace{style.Centered}, y)
}

func TestAnObjectPositionIsOnePositionOfTwoPlaces(t *testing.T) {
	t.Parallel()

	position := specifiedOf(t, style.ObjectPosition(style.FromEnd(style.Px(4)), style.AtStart), "object-position")

	assert.Equal(t, values.Position{X: style.Px(4), Right: true, Y: style.Percent(0)}, position)
}
