package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
)

func calcSizeOf(t *testing.T, value string) computed.Length {
	t.Helper()
	sheet, warns := Parse("t.css", "p { height: "+value+" }")
	require.Empty(t, warns, value)
	v := sourceOf(&sheet.Rules[0].Declarations()[0]).value
	x := &ctx{c: computed.Blank()}

	return x.length(items(v)[0])
}

func TestACalcSizeOfALengthBasisInterpolatesOnlyWithLengths(t *testing.T) {
	auto := calcSizeOf(t, "calc-size(auto, size)")
	half := calcSizeOf(t, "calc-size(50%, size)")
	fifty := calcSizeOf(t, "calc-size(50px, size)")

	_, ok := lerpSizes(auto, half, 0.5, true)
	assert.False(t, ok, "auto's size and a percentage's don't interpolate")

	got, ok := lerpSizes(half, fifty, 0.5, false)
	assert.True(t, ok, "two length bases interpolate")
	assert.InDelta(t, 25, got.Px, 0.001)
	assert.InDelta(t, 25, got.Percent, 0.001)

	_, ok = lerpSizes(computed.Px(100), half, 0.5, false)
	assert.True(t, ok, "a length interpolates with a length basis")
}
