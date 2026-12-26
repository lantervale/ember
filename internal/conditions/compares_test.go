package conditions_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/values"
)

// A rule reads the viewport through a measured value in a viewport unit, a
// length or a side of a ratio, and not through one in pixels or numbers.
func TestAMeasuredValueSaysWhetherItReadsTheViewport(t *testing.T) {
	t.Parallel()
	reads := func(v conditions.Value) bool {
		bound := conditions.NewBound(conditions.Greater, v)
		inner := conditions.Within(conditions.Width, bound)

		return conditions.ReadsViewport(conditions.NewContainerRule("", conditions.NewContainerQuery("", &inner)))
	}

	assert.True(t, reads(conditions.MeasuredLength(values.Relative(values.UnitVw, 50))))
	assert.False(t, reads(conditions.MeasuredLength(values.Pixels(50))))
	assert.False(t, reads(conditions.MeasuredLength(values.Ems(2))), "an em is the initial font's, not the viewport's")
	tall := conditions.WrittenRatio{Over: values.Relative(values.UnitVh, 1), Under: values.Num(1)}
	assert.True(t, reads(conditions.MeasuredRatio(tall)))
	assert.False(t, reads(conditions.MeasuredRatio(conditions.WrittenRatio{Over: values.Num(16), Under: values.Num(9)})))
}
