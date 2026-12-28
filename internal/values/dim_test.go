package values_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// sum is the Dims added, as calc() reads a sum.
func sum(t *testing.T, ds ...values.Dim) values.Dim {
	t.Helper()
	total := ds[0]
	for _, d := range ds[1:] {
		var ok bool
		total, ok = total.Add(d, 1)
		require.True(t, ok, "%v + %v", total, d)
	}

	return total
}

func TestASumOfPartsIsWorkedOutOnTheElementsUnits(t *testing.T) {
	t.Parallel()
	d := sum(t, values.Pixels(4), values.Pct(100), values.Rems(-2), values.Ems(1))

	assert.Equal(t, values.Length, d.Type(), "a percentage added to a length is a length")
	assert.True(t, d.HasPercent())
	assert.True(t, d.Deferred(), "em and rem wait for the element")
	absolute := d.Absolute(&values.Units{Em: 10, Rem: 16})
	assert.False(t, absolute.Deferred())
	assert.InDelta(t, 4+200-32+10, absolute.Resolve(200), 1e-9)
}

func TestTypesAddAndMultiplyAsCSSValuesTypesThem(t *testing.T) {
	t.Parallel()
	_, ok := values.Pixels(1).Add(values.Degrees(1), 1)
	assert.False(t, ok, "a length and an angle do not add")
	_, ok = values.Flexes(1).Add(values.Pixels(1), 1)
	assert.False(t, ok, "fr adds to nothing")
	_, ok = values.Flexes(1).Multiply(values.Num(2), false)
	assert.False(t, ok, "fr multiplies by nothing")

	scaled, ok := values.Pixels(4).Multiply(values.Num(3), false)
	require.True(t, ok)
	v, known := scaled.Constant()
	assert.True(t, known)
	assert.InDelta(t, 12, v, 1e-9)

	divided, ok := values.Pixels(4).Multiply(values.Num(2), true)
	require.True(t, ok)
	v, _ = divided.Constant()
	assert.InDelta(t, 2, v, 1e-9)

	area, ok := values.Pixels(4).Multiply(values.Pixels(2), false)
	require.True(t, ok)
	assert.Equal(t, "a product of units", area.Type().String(), "two lengths multiplied are no length")
	v, known = area.Constant()
	assert.True(t, known, "known factors are multiplied at once")
	assert.InDelta(t, 8, v, 1e-9)

	waiting, ok := values.Pixels(4).Multiply(values.Pct(50), false)
	require.True(t, ok)
	assert.True(t, waiting.HasTerms(), "a percentage of something unknown waits as a term")
	assert.InDelta(t, 4*10, waiting.Resolve(20), 1e-9)
}

func TestAFunctionOfKnownArgumentsIsWorkedOutAtOnce(t *testing.T) {
	t.Parallel()
	least := values.Node(computed.CalcMin, values.Length, values.Pixels(4), values.Pixels(2))
	assert.False(t, least.HasTerms())
	v, known := least.Constant()
	assert.True(t, known)
	assert.InDelta(t, 2, v, 1e-9)

	waiting := values.Node(computed.CalcMin, values.Length, values.Pct(50), values.Pixels(30))
	assert.True(t, waiting.HasTerms(), "a percentage of something unknown keeps the function")
	assert.InDelta(t, 30, waiting.Resolve(100), 1e-9)
	assert.InDelta(t, 10, waiting.Resolve(20), 1e-9)

	ems := values.Node(computed.CalcMax, values.Length, values.Ems(2), values.Pixels(15))
	assert.True(t, ems.Deferred())
	folded := ems.Absolute(&values.Units{Em: 10})
	assert.False(t, folded.HasTerms(), "absolute arguments fold the function")
	assert.InDelta(t, 20, folded.Resolve(0), 1e-9)
}

func TestAChannelsNameIsBoundWhenTheColourIsWorkedOut(t *testing.T) {
	t.Parallel()
	twice, ok := values.ChannelName("r").Multiply(values.Num(2), false)
	require.True(t, ok)
	d := sum(t, twice, values.Num(1))
	assert.True(t, d.HasTerms())
	assert.InDelta(t, 1, d.Resolve(0), 1e-9, "a name not bound stands for 0")

	bound := d.Bind(map[string]float64{"r": 0.5})
	assert.False(t, bound.HasTerms())
	v, known := bound.Constant()
	assert.True(t, known)
	assert.InDelta(t, 2, v, 1e-9)

	deep := values.Node(computed.CalcAbs, values.Number, values.ChannelName("g"))
	v, known = deep.Bind(map[string]float64{"g": -3}).Constant()
	assert.True(t, known, "a name inside a function is bound too")
	assert.InDelta(t, 3, v, 1e-9)
}

func TestSimplifiedWorksOutWhatChromeWritesAsAValue(t *testing.T) {
	t.Parallel()
	three := sum(t, values.Pixels(3), values.Pct(0))
	four := sum(t, values.Pixels(4), values.Pct(0))
	hypot := values.Node(computed.CalcHypot, values.Length, three, four)
	assert.True(t, hypot.HasTerms(), "a percentage of nothing keeps the function at parse")

	simple := hypot.Simplified()
	assert.False(t, simple.HasTerms(), "hypot(0% + 3px, 0% + 4px) is calc(5px)")
	assert.InDelta(t, 5, simple.Px, 1e-9)
	assert.True(t, simple.HasPercent())

	kept := values.Node(computed.CalcMin, values.Length, values.Pct(10), values.Pixels(20))
	least := values.Node(computed.CalcMin, values.Length, kept)
	terms := least.Scale(2).Simplified().Terms()
	require.Len(t, terms, 1, "the least of one value is that value")
	assert.InDelta(t, 2, terms[0].Factor, 1e-9, "times what the function was")
}

func TestAPercentageAloneIsWorkedOut(t *testing.T) {
	t.Parallel()
	least := values.Node(computed.CalcMin, values.Length, values.Pct(10), values.Pct(20))

	percent, whole := sum(t, least.Scale(2), values.Pct(1)).Percentage()
	assert.True(t, whole, "the least of percentages of one thing is known")
	assert.InDelta(t, 21, percent, 1e-9)

	_, whole = sum(t, least, values.Pixels(1)).Percentage()
	assert.False(t, whole, "beside a length it is left")

	sign := values.Node(computed.CalcSign, values.Number, values.Pct(10))
	_, whole = sign.Percentage()
	assert.False(t, whole, "sign(10%) waits for the thing")
}

func TestTheStepsOfACalculationEvaluateAsResolveDoes(t *testing.T) {
	t.Parallel()
	most := values.Node(computed.CalcMax, values.Length, values.Pct(10), values.Pixels(3)).Scale(2)
	d := sum(t, values.Pixels(10), values.Pct(50), most)
	calc := computed.NewCalc(d.Steps(nil))
	for _, ref := range []float64{0, 20, 100} {
		assert.InDelta(t, d.Resolve(ref), float64(calc.At(float32(ref))), 1e-4, "at %v", ref)
	}
}

func TestTheTermsAreReadAsTheLanguageWritesThem(t *testing.T) {
	t.Parallel()
	fn := computed.AnchorFn{Name: "--a"}
	fallback := sum(t, values.Pixels(5), values.Pct(10))
	anchor := values.AnchorTerm(fn, false, &fallback)
	terms := anchor.Terms()
	require.Len(t, terms, 1)
	assert.Equal(t, computed.CalcAnchor, terms[0].Op)
	assert.Equal(t, fn, terms[0].Anchor)
	assert.InDelta(t, 1, terms[0].Factor, 1e-9)
	require.Len(t, terms[0].Args, 1)
	assert.InDelta(t, 5, terms[0].Args[0].Px, 1e-9)
	hasAnchor, hasSize := anchor.Anchors()
	assert.True(t, hasAnchor)
	assert.False(t, hasSize)
	assert.True(t, anchor.HasPercent(), "an anchor is a length-percentage")

	_, hasSize = values.SizeTerm().Anchors()
	assert.True(t, hasSize)
	assert.Nil(t, values.Pixels(1).Terms(), "a plain value has no term")
	assert.Equal(t, "r", values.ChannelName("r").Terms()[0].Name)
}

func TestARelativeUnitIsMarkedAndResolvedByItsPlace(t *testing.T) {
	t.Parallel()
	d := values.Relative(values.UnitVw, 10)
	assert.Equal(t, values.Length, d.Type())
	assert.NotZero(t, d.RelMask()&values.ViewportUnits)
	assert.Zero(t, d.RelMask()&values.FontUnits)
	assert.True(t, d.Deferred())

	var units values.Units
	units.Rel[values.UnitVw] = 8
	absolute := d.Absolute(&units)
	assert.Zero(t, absolute.RelMask())
	assert.InDelta(t, 80, absolute.Px, 1e-9)
	assert.Equal(t, values.UnitVw, values.RelativeUnits["svw"], "the small viewport is the one viewport")
	assert.Equal(t, values.UnitCqw, values.RelativeUnits["cqi"], "the inline axis is the horizontal")
}

func TestAValueIsReadInTheUnitOfItsType(t *testing.T) {
	t.Parallel()
	assert.InDelta(t, 90, values.Degrees(90).Value(), 1e-9)
	assert.InDelta(t, 2, values.Seconds(2).Value(), 1e-9)
	assert.Equal(t, values.Time, values.Seconds(2).Type())
	assert.InDelta(t, 7, values.Of(values.Length, 7).Px, 1e-9)
	assert.InDelta(t, 7, values.Of(values.Angle, 7).Deg, 1e-9)
	assert.True(t, values.Num(0).IsNumber())
	assert.Equal(t, values.Length, values.Num(0).As(values.Length).Type(), "the number 0 taken as a length")
	assert.True(t, values.Flexes(1).IsFlex())
	assert.True(t, values.Degrees(1).IsAngle())
	pct, ok := values.Pct(30).ConstantPct()
	assert.True(t, ok)
	assert.InDelta(t, 30, pct, 1e-9)
	_, ok = sum(t, values.Pct(30), values.Pixels(1)).ConstantPct()
	assert.False(t, ok)
}

func TestASumHoldingAChannelIsWorkedOutBeforeAnInfiniteFactor(t *testing.T) {
	t.Parallel()

	infinite := values.Num(math.Inf(1))
	toTheChannel, ok := values.Num(50).Add(values.ChannelName("l"), -1)
	require.True(t, ok)
	product := func(a, b values.Dim, divide bool) values.Dim {
		d, multiplied := a.Multiply(b, divide)
		require.True(t, multiplied)

		return d
	}
	nested := values.Node(computed.CalcMin, values.Number, toTheChannel, values.Num(40))
	fromNested, ok := nested.Add(values.Num(5), -1)
	require.True(t, ok)

	for name, d := range map[string]values.Dim{
		"times infinity":             product(toTheChannel, infinite, false),
		"infinity times":             product(infinite, toTheChannel, false),
		"divided by 0":               product(toTheChannel, values.Num(0), true),
		"a function of it, infinite": product(fromNested, infinite, false),
	} {
		above := d.Bind(map[string]float64{"l": 30}).Resolve(0)
		assert.True(t, math.IsInf(above, 1), "%s, the sum above 0: %v", name, above)

		below := d.Bind(map[string]float64{"l": 60}).Resolve(0)
		assert.True(t, math.IsInf(below, -1), "%s, the sum below 0: %v", name, below)
	}
}
