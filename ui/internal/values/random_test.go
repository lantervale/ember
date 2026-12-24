package values_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/values"
)

func fixed(n float64) values.Random { return values.Random{N: n} }

// numberFor answers every key with n and keeps the key asked.
type numberFor struct {
	n     float64
	asked string
}

func (s *numberFor) RandomNumber(key string) float64 {
	s.asked = key

	return s.n
}

func keyed(key string) values.Random { return values.Random{Key: key} }

func TestARandomOfKnownBoundsAndANumberIsWorkedOutAtOnce(t *testing.T) {
	t.Parallel()

	d := values.RandomTerm(fixed(0.25), values.Pixels(10), values.Pixels(50), nil)
	assert.False(t, d.HasTerms())
	assert.Equal(t, values.Length, d.Type())
	assert.InDelta(t, 20, d.Resolve(0), 1e-9, "a quarter of the way")

	step := values.Pixels(15)
	d = values.RandomTerm(fixed(0.5), values.Pixels(10), values.Pixels(50), &step)
	assert.InDelta(t, 25, d.Resolve(0), 1e-9, "by steps of 15: 10, 25, 40; half of the way is the second")

	assert.InDelta(t, 50, values.RandomTerm(fixed(0.5), values.Pixels(50), values.Pixels(10), nil).Resolve(0), 1e-9,
		"a maximum below the minimum is the minimum")
	infinite := values.Of(values.Length, math.Inf(1))
	assert.True(t, math.IsNaN(values.RandomTerm(fixed(0.5), values.Pixels(0), infinite, nil).Resolve(0)),
		"an infinite range is NaN")
	assert.InDelta(t, 10, values.RandomTerm(fixed(0.5), values.Pixels(10), values.Pixels(50), &infinite).Resolve(0), 1e-9,
		"an infinite step is the minimum")
	zero := values.Pixels(0)
	assert.InDelta(t, 30, values.RandomTerm(fixed(0.5), values.Pixels(10), values.Pixels(50), &zero).Resolve(0), 1e-9,
		"a step of zero is no step")
}

func TestARandomOfRelativeBoundsWaitsForTheElementsUnits(t *testing.T) {
	t.Parallel()

	d := values.RandomTerm(fixed(0.5), values.Ems(2), values.Ems(1), nil)
	require.True(t, d.HasTerms(), "the bounds' order waits for the font")
	assert.True(t, d.Deferred())

	absolute := d.Absolute(&values.Units{Em: 16, Rem: 16})
	assert.False(t, absolute.HasTerms())
	assert.InDelta(t, 32, absolute.Resolve(0), 1e-9, "32px is below 16px once known, so the minimum, 32px")
}

func TestARandomOfAKeyWaitsForTheElementsNumber(t *testing.T) {
	t.Parallel()

	d := values.RandomTerm(keyed("--k"), values.Pixels(10), values.Pixels(50), nil)
	require.True(t, d.HasTerms(), "the number waits for the element")

	left := d.Absolute(&values.Units{})
	assert.True(t, left.HasTerms(), "no element, no number: the term waits")
	assert.InDelta(t, 0, left.Resolve(0), 1e-9, "and counts for nothing meanwhile")

	source := &numberFor{n: 0.75}
	answered := d.Absolute(&values.Units{Random: source})
	assert.Equal(t, "--k", source.asked)
	assert.False(t, answered.HasTerms())
	assert.InDelta(t, 40, answered.Resolve(0), 1e-9)
}

func TestARandomOfPercentagesResolvesAgainstWhatTheyStandFor(t *testing.T) {
	t.Parallel()

	d := values.RandomTerm(fixed(0.5), values.Pct(10), values.Pct(50), nil)
	assert.True(t, d.HasPercent())
	assert.False(t, d.HasTerms(), "percentages alone fold to a percentage, 30%")
	assert.InDelta(t, 60, d.Resolve(200), 1e-9, "30% of 200")

	mixed := values.RandomTerm(fixed(0.5), values.Pixels(10), values.Pct(50), nil)
	assert.False(t, mixed.HasTerms(), "a length and a percentage fold to their sum, layout finishing it")
	assert.InDelta(t, 5+50, mixed.Resolve(200), 1e-9, "half of 10px plus half of 50% of 200")

	stepped := values.RandomTerm(fixed(0.5), values.Pixels(10), values.Pct(50), &values.Dim{Px: 5})
	assert.True(t, stepped.HasTerms(), "a step over a range only layout knows keeps the term")
	assert.InDelta(t, 55, stepped.Resolve(200), 1e-9, "resolved against 200: from 10 to 100 in fives, 55")

	keyedPct := values.RandomTerm(keyed("--k"), values.Pct(10), values.Pct(50), nil)
	drawn := keyedPct.Absolute(&values.Units{Random: &numberFor{}})
	assert.InDelta(t, 20, drawn.Resolve(200), 1e-9, "the key answered, the percentages still wait: 10% of 200")
}

func TestARandomInsideAFunctionFoldsWithIt(t *testing.T) {
	t.Parallel()

	inner := values.RandomTerm(fixed(0.5), values.Ems(1), values.Ems(3), nil)
	d, ok := values.Pixels(4).Add(inner, 1)
	require.True(t, ok)
	assert.True(t, d.HasTerms())
	assert.InDelta(t, 4+20, d.Absolute(&values.Units{Em: 10}).Resolve(0), 1e-9)
}

func TestARandomOfAChannelWaitsForItsNumber(t *testing.T) {
	t.Parallel()

	channel := values.ChannelName("g")
	above, ok := channel.Add(values.Num(51), 1)
	require.True(t, ok)

	falling := values.RandomTerm(fixed(0.5), above, channel, nil)
	require.True(t, falling.HasTerms(), "the bounds' order waits for the channel")

	bound := falling.Bind(map[string]float64{"g": 10})
	assert.False(t, bound.HasTerms())
	assert.InDelta(t, 61, bound.Resolve(0), 1e-9, "10 is below 61 once known, so the minimum, 61")

	rising := values.RandomTerm(fixed(0.5), channel, above, nil)
	bound = rising.Bind(map[string]float64{"g": 10})
	assert.InDelta(t, 35.5, bound.Resolve(0), 1e-9, "half of the way from 10 to 61")
}
