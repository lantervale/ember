package values_test

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

func TestASizeIsAutoUntilItIsGivenAValue(t *testing.T) {
	t.Parallel()

	var auto values.Size

	assert.Equal(t, computed.Auto, auto.Kind())
	assert.Nil(t, auto.Sized())
	assert.True(t, auto.Keyword())
}

func TestACommonSizeIsItsParts(t *testing.T) {
	t.Parallel()

	fixed := values.NewSize(computed.Fixed, values.Pixels(12))
	half := values.NewSize(computed.Fixed, values.Pct(50))
	ems := values.NewSize(computed.Fixed, values.Ems(2))
	rems := values.NewSize(computed.Fixed, values.Rems(3))

	assert.Equal(t, computed.Fixed, fixed.Kind())
	assert.False(t, fixed.Keyword())
	assert.Nil(t, fixed.Maths())
	assert.Equal(t, 12.0, fixed.Px())
	assert.Equal(t, 2.0, ems.Em())
	assert.Equal(t, 3.0, rems.Rem())
	percent, has := half.Percent()
	assert.Equal(t, 50.0, percent)
	assert.True(t, has)
	_, has = fixed.Percent()
	assert.False(t, has)
}

func TestASizeThatIsMoreThanASumKeepsItsMaths(t *testing.T) {
	t.Parallel()

	wide := values.NewSize(computed.Fixed, values.Relative(values.UnitVw, 10))
	flex := values.NewSize(computed.Fixed, values.Flexes(1))

	require.NotNil(t, wide.Maths())
	assert.Equal(t, values.Relative(values.UnitVw, 10), *wide.Maths())
	require.NotNil(t, flex.Maths())
}

func TestFitContentKeepsTheSizeItHolds(t *testing.T) {
	t.Parallel()

	fit := values.FitContent(values.NewSize(computed.Fixed, values.Pixels(8)))

	assert.Equal(t, computed.FitContent, fit.Kind())
	assert.Equal(t, 8.0, fit.Px())
}

// Every element that places a declaration copies its size (ember#952).
func TestASizeIsCompact(t *testing.T) {
	t.Parallel()
	assert.LessOrEqual(t, unsafe.Sizeof(values.Size{}), uintptr(56))
}

func TestACalcSizeIsASize(t *testing.T) {
	t.Parallel()
	zero := values.NewSize(computed.Fixed, values.Pixels(4))
	one := values.NewSize(computed.Fixed, values.Pixels(6))

	line := values.NewCalcSize(values.CalcSizeParts{Zero: zero, One: one})

	require.NotNil(t, line.Sized())
	assert.False(t, line.Keyword(), "a calc-size() is no keyword")
	assert.False(t, line.Sized().Any())
	assert.Equal(t, values.Size{}, line.Sized().Basis())
	atZero, atOne := line.Sized().Line()
	assert.Equal(t, zero, atZero)
	assert.Equal(t, one, atOne)
	_, bends := line.Sized().Bent()
	assert.False(t, bends)
}

func TestACalcSizeThatBendsKeepsItsCalculation(t *testing.T) {
	t.Parallel()
	kept := values.NewSize(computed.Fixed, values.SizeTerm())

	bent := values.NewCalcSize(values.CalcSizeParts{Bends: true, Kept: kept})

	calculation, bends := bent.Sized().Bent()
	assert.True(t, bends)
	assert.Equal(t, kept, calculation)
}

func TestASumKeepsTheMathsOfEitherSize(t *testing.T) {
	t.Parallel()
	least := values.Node(computed.CalcMin, values.Length, values.Pct(50), values.Pixels(30))
	waiting := values.NewSize(computed.Fixed, least)
	plain := values.NewSize(computed.Fixed, values.Pixels(8))

	for name, sizes := range map[string][2]values.Size{
		"first": {waiting, plain},
		"last":  {plain, waiting},
	} {
		sum, adds := sizes[0].Plus(sizes[1])

		require.True(t, adds, name)
		require.NotNil(t, sum.Maths(), name)
		assert.InDelta(t, 28, sum.Maths().Resolve(40), 0, name)
		assert.InDelta(t, 38, sum.Maths().Resolve(400), 0, name)
	}
}

func TestASizeIsOneDimension(t *testing.T) {
	t.Parallel()
	parts, _ := values.NewSize(computed.Fixed, values.Pct(0)).Plus(values.NewSize(computed.Fixed, values.Ems(2)))

	assert.Equal(t, parts, values.NewSize(computed.Fixed, parts.Dim()), "0% included")
}
