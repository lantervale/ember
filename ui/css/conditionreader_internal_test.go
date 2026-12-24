package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/values"
)

// askedQuery is a style() query that records what it was asked for.
type askedQuery struct {
	units  *values.Units
	answer bool
}

func (q *askedQuery) Holds(_ computed.Customs, units *values.Units) bool {
	q.units = units

	return q.answer
}

func TestTheConditionReaderHandsAQueryItsSubjectsUnits(t *testing.T) {
	t.Parallel()
	medium := conditions.Media{Width: 800, Height: 600}
	r := &conditionReader{medium: &medium}
	q := &askedQuery{answer: true}

	assert.True(t, r.Compare(q))
	assert.Equal(t, 16.0, q.units.Em, "a viewport's subject measures in the initial font")
	assert.Equal(t, 8.0, q.units.Rel[values.UnitVw])
	assert.False(t, r.Compare("--x > 3px"), "what is no query compares as false")
}
