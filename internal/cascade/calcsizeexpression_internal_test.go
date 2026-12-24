package cascade

import (
	"testing"
	"unique"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
)

// atMost is the size of auto, or limit pixels where that is less.
func atMost(limit float64) computed.Length {
	size := computed.AnchorFn{Size: true, Name: computed.CalcSizeName}
	least := computed.NewCalc([]computed.CalcStep{
		{Op: computed.CalcAnchorSize, Anchor: size},
		{Op: computed.CalcPush, Px: limit},
		{Op: computed.CalcMin, N: 2},
	})

	return computed.Length{Kind: computed.Auto, Sized: true, Calc: unique.Make(least)}
}

// whereSizeIs is l worked out where the size of its basis is size.
func whereSizeIs(size float32, l computed.Length) float32 {
	worked, _ := l.AtAnchors(0, func(fn computed.AnchorFn) (float32, bool) {
		return size, fn.Name == computed.CalcSizeName
	})

	return worked
}

func TestAKeptCalculationInterpolatesAndAdds(t *testing.T) {
	bent := atMost(100)

	half, ok := lerpSizes(bent, computed.Length{Kind: computed.Auto}, 0.5, true)
	require.True(t, ok)
	assert.InDelta(t, 200, whereSizeIs(300, half), 0.001, "half of 100px and half of 300px")

	sum, ok := addSizes(bent, computed.Px(20), true)
	require.True(t, ok)
	assert.InDelta(t, 120, whereSizeIs(300, sum), 0.001, "100px and 20px")
}
