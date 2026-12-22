package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
)

func TestACalcSizeOfAMathFunctionOfSizeKeepsItsCalculation(t *testing.T) {
	l := calcSizeOf(t, "calc-size(auto, min(size, 100px))")

	require.True(t, l.Sized)
	assert.Equal(t, computed.Auto, l.Kind)
	require.NotEqual(t, computed.Length{}.Calc, l.Calc, "the calculation is kept")
	c := l.Calc.Value()
	for size, want := range map[float32]float32{40: 40, 100: 100, 250: 100} {
		got, ok := c.AtAnchors(0, func(fn computed.AnchorFn) (float32, bool) {
			return size, fn.Name == computed.CalcSizeName
		})
		assert.True(t, ok)
		assert.InDelta(t, want, got, 0.001, "min(%v, 100px)", size)
	}
}

func atSize(t *testing.T, l computed.Length, size float32) float32 {
	t.Helper()
	require.NotEqual(t, computed.Length{}.Calc, l.Calc)
	c := l.Calc.Value()
	v, _ := c.AtAnchors(0, func(fn computed.AnchorFn) (float32, bool) { return size, fn.Name == computed.CalcSizeName })

	return v
}

func TestAKeptCalculationInterpolatesAndAdds(t *testing.T) {
	bent := calcSizeOf(t, "calc-size(auto, min(size, 100px))")

	half, ok := lerpSizes(bent, computed.Length{Kind: computed.Auto}, 0.5, true)
	require.True(t, ok)
	assert.InDelta(t, 200, atSize(t, half, 300), 0.001, "half of 100px and half of 300px")

	sum, ok := addSizes(bent, computed.Px(20), true)
	require.True(t, ok)
	assert.InDelta(t, 120, atSize(t, sum, 300), 0.001, "100px and 20px")
}

func TestALineOverAKeptCalculationKeepsBoth(t *testing.T) {
	nested := calcSizeOf(t, "calc-size(calc-size(auto, min(size, 100px)), size * 2 + 5px)")

	assert.InDelta(t, 205, atSize(t, nested, 300), 0.001, "twice min(300px, 100px), and 5px")
	assert.InDelta(t, 85, atSize(t, nested, 40), 0.001, "twice min(40px, 100px), and 5px")
}
