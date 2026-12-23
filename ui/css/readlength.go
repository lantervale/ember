package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// specifiedLength is a length-percentage or a sizing keyword as a declaration
// says it, read with nothing of the element, and small, since every element
// that places the declaration copies it, out of the any it is kept in and into
// resolve (ember#952). The common value, a sum of pixels, ems, rems and a
// percentage, is its parts, resolved straight; a value that is more, a math
// function left on it, a flex value or a unit of the viewport, a container or
// the font beyond em and rem, waits for the element behind a pointer (dim), as
// do the sizes a calc-size() works on (sized). The zero value is auto.
type specifiedLength struct {
	// kind is Fixed for a length-percentage, else the keyword; FitContent
	// with a value for fit-content(<length-percentage>).
	kind computed.LengthKind
	// percent is set when a percentage is in the value, 0% included.
	percent bool
	// px, em, rem and pct are the common value's parts.
	px, em, rem, pct float64
	// dim is the value when it is more than those parts; nil for the common
	// value.
	dim *Dim
	// sized is a calc-size(), kind and the value then unused.
	sized *specifiedCalcSize
}

// specifiedCalcSize is calc-size() as read: its basis and its calculation, the
// calculation already worked at size 0 and size 1 when it is a line through
// size, kept whole with size as a term when it bends.
type specifiedCalcSize struct {
	// any is a basis of any: the calculation's rest alone.
	any   bool
	basis specifiedLength
	// zero and one are the calculation with size 0 and size 1px.
	zero, one specifiedLength
	// bends is a calculation that is no line through size, kept whole in
	// kept, size the anchor-size() layout answers with the basis's size.
	bends bool
	kept  specifiedLength
}

// keyword reports a basis written as a sizing keyword.
func (s specifiedLength) keyword() bool {
	return s.sized == nil && s.kind != computed.Fixed
}

// readLength reads one component as a length-percentage or a sizing keyword,
// math functions, fit-content() and calc-size() included; false for a
// component that is none of them, which the grammar's check never passes.
func readLength(c Component) (specifiedLength, bool) {
	if c.Kind == Ident {
		return specifiedLength{kind: sizingKeywordOf(c.Text)}, true
	}
	if isCalcSize(c) {
		return readCalcSize(c)
	}
	if c.Kind == Function && strings.EqualFold(c.Text, kwFitContent) {
		inner, ok := readLength(items(c.Args)[0])
		inner.kind = computed.FitContent
		return inner, ok
	}

	d, err := parseDim(c)

	return fixedLength(d), err == nil
}

// fixedLength is d as a specified length: its parts when it is a sum of
// pixels, ems, rems and a percentage, else d itself, behind a pointer. The
// pointer is to a copy made in its branch alone, so the common value puts
// nothing on the heap: taking d's own address would, on every call.
func fixedLength(d Dim) specifiedLength {
	s := specifiedLength{kind: computed.Fixed}
	if d.HasTerms() || d.RelMask() != 0 || d.IsFlex() {
		kept := new(Dim)
		*kept = d
		s.dim = kept

		return s
	}
	s.px = d.Value()
	s.em, s.rem = d.Em, d.Rem
	s.pct, s.percent = d.Pct, d.HasPercent()

	return s
}

// sizingKeywordOf is the kind a sizing keyword names, Auto for any other word.
func sizingKeywordOf(word string) computed.LengthKind {
	switch strings.ToLower(word) {
	case kwMinContent:
		return computed.MinContent
	case kwMaxContent, kwContent:
		return computed.MaxContent
	case kwFitContent:
		return computed.FitContent
	case kwStretch:
		return computed.Stretch
	case kwNone:
		return computed.None
	}

	return computed.Auto
}

// readCalcSize reads calc-size(): its basis, then its calculation at size 0 and
// size 1 when it is a line through size, else kept whole with size as a term.
// A calc-size() with no basis and calculation reads as auto.
func readCalcSize(c Component) (specifiedLength, bool) {
	basis, calc, ok := calcSizeArgs(c)
	if !ok {
		return specifiedLength{}, true
	}
	s := &specifiedCalcSize{any: isWord(basis, "any")}
	if !s.any {
		s.basis, _ = readLength(basis)
	}
	if bentOnSize(calc) && s.basis.keyword() && !s.any {
		s.bends = true
		s.kept, _ = readLength(Component{Token: Token{Kind: Function, Text: fnCalc}, Args: sizeAsTerm(calc)})
		return specifiedLength{sized: s}, true
	}
	s.zero, _ = readLength(withSize(calc, 0))
	s.one, _ = readLength(withSize(calc, 1))

	return specifiedLength{sized: s}, true
}
