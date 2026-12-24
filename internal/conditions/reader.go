package conditions

import (
	"math"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/values"
)

// Measures knows what the units of a length stand for on a styled element.
type Measures interface {
	UnitsAt(container *dom.Node) *values.Units
}

// subjectReader works out the lengths, ratios and comparisons conditions
// hold, for the viewport of medium, or for the container of when it has one.
type subjectReader struct {
	medium   *Media
	of       *dom.Node
	measures Measures
	vars     computed.Customs
	// units are what lengths stand for there, worked out the first time a
	// length is read.
	units *values.Units
}

// asked is a subject and its reader, in one allocation: a restyle makes one
// for each rule and element under a container.
type asked struct {
	subject Subject
	reader  subjectReader
}

// ViewportSubject is what a condition asks of the viewport of m, its lengths
// in the initial font's units.
func ViewportSubject(m Media) *Subject {
	a := &asked{reader: subjectReader{medium: &m}}
	a.subject = Viewport(m, &a.reader)

	return &a.subject
}

// ContainerSubject is what a query asks of container, of the style st, its
// lengths in the units m gives it.
func ContainerSubject(container *dom.Node, st *computed.Computed, m Measures) *Subject {
	a := &asked{
		reader: subjectReader{
			of:       container,
			measures: m,
			vars:     st.Customs,
		},
	}
	a.subject = Container(st, &a.reader)

	return &a.subject
}

// MatchesMedium reports whether one of l's queries holds for m, always with
// none.
func MatchesMedium(l *List, m Media) bool {
	return Matches(l, ViewportSubject(m))
}

func (r *subjectReader) lengthUnits() *values.Units {
	switch {
	case r.units != nil:
	case r.of == nil:
		r.units = InitialUnits(*r.medium)
	default:
		r.units = r.measures.UnitsAt(r.of)
	}

	return r.units
}

// Number is v, a length or a ratio.
func (r *subjectReader) Number(v Unread) float64 {
	switch v := v.(type) {
	case *values.Dim:
		return v.Absolute(r.lengthUnits()).Resolve(0)
	case *WrittenRatio:
		return r.ratioAt(v)
	}

	return math.NaN()
}

// Compare answers v, a style() query that compares values, for the custom
// properties of r's subject and what its lengths stand for.
func (r *subjectReader) Compare(v Unread) bool {
	q, ok := v.(Compares)

	return ok && q.Holds(r.vars, r.lengthUnits())
}

// ratioAt is w for r's subject. One over 0 is infinite, 0 over 0 too, as
// Chrome has it.
func (r *subjectReader) ratioAt(w *WrittenRatio) float64 {
	over := r.ratioNumber(w.Over)
	under := r.ratioNumber(w.Under)
	if under == 0 {
		return math.Inf(1)
	}

	return over / under
}

// ratioNumber is d, a number of a ratio: a calc() below 0, or that is no
// number, is 0.
func (r *subjectReader) ratioNumber(d values.Dim) float64 {
	n := d.Num
	if d.HasTerms() {
		n = d.Absolute(r.lengthUnits()).Resolve(0)
	}
	if n > 0 {
		return n
	}

	return 0
}
