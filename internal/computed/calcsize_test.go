package computed_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestTheRestIsTheWholeLessTheLengthsTaken(t *testing.T) {
	t.Parallel()
	whole := computed.Rest()
	assert.Equal(t, computed.Length{Kind: computed.Fixed, Percent: 100, IsPercent: true}, whole)

	left := computed.Rest(computed.Length{Kind: computed.Fixed, Px: 30}, computed.Length{Kind: computed.Fixed, Px: 20})
	assert.Equal(t, float32(100), left.Percent)
	assert.Equal(t, float32(-50), left.Px)
	assert.True(t, left.IsPercent)
}

func TestACalcSizeKeepsItsCalculationThroughASum(t *testing.T) {
	t.Parallel()
	plain := computed.Length{Kind: computed.Fixed, Px: 10, Sized: true, Scale: 1}
	assert.False(t, computed.KeepsCalc(plain), "a calc-size() of a line keeps no calculation")

	sum := computed.SummedSizes(computed.Fixed, plain, plain, 0.5, 0.5)
	assert.True(t, sum.Sized)
	assert.Equal(t, computed.Fixed, sum.Kind)
	assert.True(t, computed.KeepsCalc(sum), "their sum keeps one")
	assert.Equal(t, sum.Calc.Value(), computed.SizeCalc(sum), "and is its own size calculation")
}
