package conditions_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/conditions"
)

// reader gives every value a condition holds unread the one number, and
// answers every comparison alike.
type reader struct {
	number  float64
	compare bool
}

func (r reader) Number(conditions.Unread) float64 { return r.number }
func (r reader) Compare(conditions.Unread) bool   { return r.compare }

func holds(c conditions.Condition, s *conditions.Subject) bool {
	return conditions.Holds(&c, s)
}

func viewport(m conditions.Media, r conditions.Reader) *conditions.Subject {
	s := conditions.Viewport(m, r)

	return &s
}

func containerOf(st *computed.Computed, r conditions.Reader) *conditions.Subject {
	s := conditions.Container(st, r)

	return &s
}

func TestAnUnknownConditionNeitherHoldsNorFails(t *testing.T) {
	s := viewport(conditions.Media{}, reader{})
	unknown := conditions.Unknown()
	colour := conditions.On(conditions.ColorBits)

	assert.False(t, holds(unknown, s))
	assert.False(t, holds(conditions.Not(unknown), s))
	assert.False(t, holds(conditions.All(colour, unknown), s))
	assert.True(t, holds(conditions.AnyOf(unknown, colour), s))
	assert.False(t, holds(conditions.Not(conditions.AnyOf(unknown, conditions.On(conditions.Grid))), s))
}

func TestAnyOfNothingFails(t *testing.T) {
	s := viewport(conditions.Media{}, reader{})
	never := conditions.AnyOf()

	assert.False(t, holds(never, s))
	assert.True(t, holds(conditions.Not(never), s))
}

func TestBoundsAtTheirValue(t *testing.T) {
	tests := []struct {
		name                 string
		comparison           conditions.Comparison
		below, at, justAbove bool
	}{
		{name: "equal", comparison: conditions.Equal, at: true},
		{name: "less", comparison: conditions.Less, below: true},
		{name: "less or equal", comparison: conditions.LessOrEqual, below: true, at: true},
		{name: "greater", comparison: conditions.Greater, justAbove: true},
		{name: "greater or equal", comparison: conditions.GreaterOrEqual, at: true, justAbove: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			bound := conditions.NewBound(test.comparison, conditions.Number(600))
			c := conditions.Within(conditions.Width, bound)
			wide := func(width float32) *conditions.Subject {
				return viewport(conditions.Media{Width: width}, reader{})
			}

			assert.Equal(t, test.below, holds(c, wide(599)))
			assert.Equal(t, test.at, holds(c, wide(600)))
			assert.Equal(t, test.justAbove, holds(c, wide(601)))
		})
	}
}

func TestTheReaderGivesWhatAConditionCannotOpen(t *testing.T) {
	bound := conditions.NewBound(conditions.GreaterOrEqual, conditions.Measured("40em", false))
	c := conditions.Within(conditions.Width, bound)
	compared := conditions.Compared("--x > 3px")
	medium := conditions.Media{Width: 640}

	small := viewport(medium, reader{number: 640, compare: true})
	large := viewport(medium, reader{number: 641})

	assert.True(t, holds(c, small))
	assert.False(t, holds(c, large))
	assert.True(t, holds(compared, small))
	assert.False(t, holds(compared, large))
}

func TestAWordFeatureAloneAsksWhetherItIsOn(t *testing.T) {
	finger := viewport(conditions.Media{TouchOnly: true}, reader{})
	both := viewport(conditions.Media{Touch: true}, reader{})

	assert.False(t, holds(conditions.On(conditions.Hover), finger))
	assert.False(t, holds(conditions.On(conditions.AnyHover), finger))
	assert.True(t, holds(conditions.On(conditions.AnyHover), both))
	assert.True(t, holds(conditions.Is(conditions.AnyPointer, "fine"), both))
	assert.True(t, holds(conditions.Is(conditions.AnyPointer, "coarse"), both))
	assert.False(t, holds(conditions.Is(conditions.AnyPointer, "fine"), finger))
}

func TestAListHoldsWhereOneOfItsQueriesDoes(t *testing.T) {
	s := viewport(conditions.Media{Width: 800}, reader{})
	wide := conditions.Within(conditions.Width, conditions.NewBound(conditions.Greater, conditions.Number(700)))
	screen := conditions.NewQuery(&wide)
	paper := screen.Elsewhere()

	matches := func(queries ...conditions.Query) bool {
		return conditions.Matches(conditions.NewList("", queries...), s)
	}

	assert.True(t, matches(), "an empty list")
	assert.True(t, matches(screen))
	assert.False(t, matches(screen.Not()))
	assert.False(t, matches(paper))
	assert.True(t, matches(paper.Not()))
	assert.False(t, matches(conditions.Malformed()))
	assert.False(t, matches(conditions.Malformed().Not()), "a malformed query never holds")
	assert.True(t, matches(conditions.Malformed(), screen))
}
