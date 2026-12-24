package conditions

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// Compares is what a Compared condition holds: a style() query that compares
// values, read by whoever wrote the condition and answered on a subject, for
// its custom properties vars and what its lengths stand for, units.
type Compares interface {
	Holds(vars computed.Customs, units *values.Units) bool
}

// MeasuredLength is d, a length in units the subject measures, as a condition
// holds it.
func MeasuredLength(d values.Dim) Value {
	return Measured(&d, d.RelMask()&values.ViewportUnits != 0)
}

// WrittenRatio is a ratio as a media query writes it, one number over another.
type WrittenRatio struct {
	Over, Under values.Dim
}

// MeasuredRatio is r as a condition holds it: the subject works its numbers
// out where they are math on its units.
func MeasuredRatio(r WrittenRatio) Value {
	viewport := (r.Over.RelMask()|r.Under.RelMask())&values.ViewportUnits != 0

	return Measured(&r, viewport)
}
