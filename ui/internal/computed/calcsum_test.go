package computed_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
)

func TestCalcsSumWithTheirFactors(t *testing.T) {
	ten := computed.NewCalc([]computed.CalcStep{{Op: computed.CalcPush, Px: 10}})
	half := computed.NewCalc([]computed.CalcStep{{Op: computed.CalcPush, Percent: 50}})

	sum := computed.SumCalcs([]computed.Calc{ten, half}, []float64{0.25, 2})

	assert.InDelta(t, 2.5+200, sum.At(200), 0.001, "a quarter of 10px and twice 50% of 200px")
}
