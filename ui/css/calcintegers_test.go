package css //nolint:testpackage // reads computed styles off dom with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
)

func TestACalcWhereAnIntegerGoesIsRoundedToTheNearestOne(t *testing.T) {
	for value, want := range map[string]int{
		"10":           10,
		"calc(10)":     10,
		"calc(10.1)":   10,
		"calc(1e1)":    10,
		"calc(1.1e1)":  11,
		"calc(2 - 7)":  1,
		"max(3, 4.5)":  5,
		"calc(10 / 4)": 3,
	} {
		s := columnsOf(t, "orphans: "+value+"; widows: "+value)
		assert.Equal(t, want, s.Orphans, "orphans: %s", value)
		assert.Equal(t, want, s.Widows, "widows: %s", value)
	}
}

func TestACounterTakesACalcRoundedToTheNearestInteger(t *testing.T) {
	s := columnsOf(t, "counter-increment: foo calc(1.1e1) bar; counter-reset: foo calc(10.1); counter-set: foo -2")
	assert.Equal(t, []computed.Counter{{Name: "foo", Value: 11}, {Name: "bar", Value: 1}}, s.CounterIncrement)
	assert.Equal(t, []computed.Counter{{Name: "foo", Value: 10}}, s.CounterReset)
	assert.Equal(t, []computed.Counter{{Name: "foo", Value: -2}}, s.CounterSet)
}

func TestANumberThatIsNotAnIntegerTokenIsNotAnInteger(t *testing.T) {
	for _, src := range []string{
		"orphans: 1e1",
		"widows: 1.1e1",
		"orphans: 10.1",
		"counter-increment: foo 1e1",
		"counter-reset: foo 1.1e1",
		"counter-set: foo 10.1",
		"counter-set: foo calc(1px)",
	} {
		_, warns := Parse("t.css", "p { "+src+" }")
		assert.Len(t, warns, 1, src)
	}
}
