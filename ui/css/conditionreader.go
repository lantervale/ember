//ember:token-free
package css

import (
	"math"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/values"
)

// conditionReader works out the lengths, ratios and comparisons conditions
// hold, for the viewport of medium, or for the container of when it has one.
type conditionReader struct {
	medium *conditions.Media
	of     *dom.Node
	env    *measures
	vars   computed.Customs
	// units are what lengths stand for there, worked out the first time a
	// length is read.
	units *values.Units
}

// asked is a subject and its reader, in one allocation: a restyle makes one
// for each rule and element under a container.
type asked struct {
	subject conditions.Subject
	reader  conditionReader
}

func viewportSubject(m conditions.Media) *conditions.Subject {
	a := &asked{reader: conditionReader{medium: &m}}
	a.subject = conditions.Viewport(m, &a.reader)

	return &a.subject
}

func (m *measures) containerSubject(container *dom.Node, st *computed.Computed) *conditions.Subject {
	a := &asked{reader: conditionReader{of: container, env: m, vars: st.Customs}}
	a.subject = conditions.Container(st, &a.reader)

	return &a.subject
}

// matches reports whether one of l's queries holds for m.
func matches(l *conditions.List, m conditions.Media) bool {
	return conditions.Matches(l, viewportSubject(m))
}

func (r *conditionReader) lengthUnits() *values.Units {
	switch {
	case r.units != nil:
	case r.of == nil:
		r.units = conditions.InitialUnits(*r.medium)
	default:
		r.units = r.env.unitsAt(r.of)
	}

	return r.units
}

// Number is v, a length or a ratio.
func (r *conditionReader) Number(v conditions.Unread) float64 {
	switch v := v.(type) {
	case *values.Dim:
		return v.Absolute(r.lengthUnits()).Resolve(0)
	case *writtenRatio:
		return v.at(r)
	}

	return math.NaN()
}

// Compare answers v, a style() query that compares values.
func (r *conditionReader) Compare(v conditions.Unread) bool {
	q, ok := v.(*rangeQuery)

	return ok && q.holds(r.rangeSide)
}

// measuredLength is d as a condition holds it.
func measuredLength(d values.Dim) conditions.Value {
	return conditions.Measured(&d, d.RelMask()&values.ViewportUnits != 0)
}

// writtenRatio is a ratio, one number over another.
type writtenRatio struct{ over, under values.Dim }

func (w writtenRatio) value() conditions.Value {
	return conditions.Measured(&w, (w.over.RelMask()|w.under.RelMask())&values.ViewportUnits != 0)
}

// at is w for r's subject. One over 0 is infinite, 0 over 0 too, as Chrome
// has it.
func (w *writtenRatio) at(r *conditionReader) float64 {
	over := r.ratioNumber(w.over)
	under := r.ratioNumber(w.under)
	if under == 0 {
		return math.Inf(1)
	}

	return over / under
}

// ratioNumber is d, a number of a ratio: a calc() below 0, or that is no
// number, is 0.
func (r *conditionReader) ratioNumber(d values.Dim) float64 {
	n := d.Num
	if d.HasTerms() {
		n = d.Absolute(r.lengthUnits()).Resolve(0)
	}
	if n > 0 {
		return n
	}

	return 0
}
