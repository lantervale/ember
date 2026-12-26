package conditions_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/dom"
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

// fixedUnits stand for the same on every container, and count who asked.
type fixedUnits struct {
	units *values.Units
	asked []*dom.Node
}

func (f *fixedUnits) UnitsAt(container *dom.Node) *values.Units {
	f.asked = append(f.asked, container)

	return f.units
}

func TestAQueryReadsTheViewportsUnits(t *testing.T) {
	t.Parallel()
	medium := conditions.Media{Width: 800, Height: 600}
	query := &askedQuery{answer: true}
	condition := conditions.Compared(query)

	assert.True(t, conditions.Holds(&condition, conditions.ViewportSubject(medium)))
	assert.Equal(t, 16.0, query.units.Em, "a viewport's subject measures in the initial font")
	assert.Equal(t, 8.0, query.units.Rel[values.UnitVw])
}

func TestWhatIsNoQueryComparesAsFalse(t *testing.T) {
	t.Parallel()
	condition := conditions.Compared("--x > 3px")

	assert.False(t, conditions.Holds(&condition, conditions.ViewportSubject(conditions.Media{})))
}

func TestAQueryReadsItsContainersUnitsOnce(t *testing.T) {
	t.Parallel()
	container := dom.NewElement(dom.Div)
	measures := &fixedUnits{units: &values.Units{Em: 20}}
	query := &askedQuery{answer: true}
	condition := conditions.Compared(query)
	subject := conditions.ContainerSubject(container, computed.Initial(), measures)

	assert.True(t, conditions.Holds(&condition, subject))
	assert.True(t, conditions.Holds(&condition, subject))
	assert.Equal(t, 20.0, query.units.Em)
	assert.Equal(t, []*dom.Node{container}, measures.asked)
}

func TestAListWithoutAQueryMatchesEveryMedium(t *testing.T) {
	t.Parallel()

	assert.True(t, conditions.MatchesMedium(&conditions.List{}, conditions.Media{}))
}
