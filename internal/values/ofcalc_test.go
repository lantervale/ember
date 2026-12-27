package values_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

func TestACalcIsReadBackAsTheLengthItWasMadeOf(t *testing.T) {
	half := values.Pct(50)
	least := values.Node(computed.CalcMin, values.Length, half, values.Pixels(8))
	held := values.Node(computed.CalcClamp, values.Length, values.Pixels(1), least.Scale(2), values.Pixels(30))
	length, _ := held.Add(values.Pixels(4), 1)

	calc := computed.NewCalc(length.Steps(nil))
	back, ok := values.OfCalc(calc)

	assert.True(t, ok)
	assert.Equal(t, calc, computed.NewCalc(back.Steps(nil)))
	assert.InDelta(t, 20, calc.At(100), 0)
}

func TestACalcOfANumberOrAnAnchorIsNotReadBack(t *testing.T) {
	sign := values.Node(computed.CalcSign, values.Number, values.Pct(10))
	anchor := values.AnchorTerm(computed.AnchorFn{Name: "--a"}, false, nil)

	for _, d := range []values.Dim{sign, anchor} {
		calc := computed.NewCalc(d.Steps(nil))

		_, ok := values.OfCalc(calc)

		assert.False(t, ok)
	}
}
