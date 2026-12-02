package style_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/style"
)

func TestCalcsSumWithTheirFactors(t *testing.T) {
	ten := style.NewCalc([]style.CalcStep{{Op: style.CalcPush, Px: 10}})
	half := style.NewCalc([]style.CalcStep{{Op: style.CalcPush, Percent: 50}})

	sum := style.SumCalcs([]style.Calc{ten, half}, []float64{0.25, 2})

	assert.InDelta(t, 2.5+200, sum.At(200), 0.001, "a quarter of 10px and twice 50% of 200px")
}
