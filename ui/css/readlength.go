package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// specifiedLength is a length-percentage or a sizing keyword as a declaration
// says it, values.Size: the language reads it here, the engine resolves it.
type specifiedLength = values.Size

type specifiedCalcSize = values.CalcSize

// readLength reads one component as a length-percentage or a sizing keyword,
// math functions, fit-content() and calc-size() included; false for a
// component that is none of them, which the grammar's check never passes.
func readLength(c Component) (specifiedLength, bool) {
	if c.Kind == Ident {
		return values.NewSize(sizingKeywordOf(c.Text), Dim{}), true
	}
	if isCalcSize(c) {
		return readCalcSize(c)
	}
	if c.Kind == Function && strings.EqualFold(c.Text, kwFitContent) {
		inner, ok := readLength(items(c.Args)[0])

		return values.FitContent(inner), ok
	}

	d, err := parseDim(c)
	size := values.NewSize(computed.Fixed, d)
	if c.Kind == Function {
		size = size.Summed()
	}

	return size, err == nil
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
	var s values.CalcSizeParts
	s.Any = isWord(basis, "any")
	if !s.Any {
		s.Basis, _ = readLength(basis)
	}
	if bentOnSize(calc) && s.Basis.Keyword() && !s.Any {
		s.Bends = true
		s.Kept, _ = readLength(Component{Token: Token{Kind: Function, Text: fnCalc}, Args: sizeAsTerm(calc)})
		return values.NewCalcSize(s), true
	}
	s.Zero, _ = readLength(withSize(calc, 0))
	s.One, _ = readLength(withSize(calc, 1))

	return values.NewCalcSize(s), true
}

// lengthLanguage is the language of a longhand of one length-percentage or sizing
// keyword: read as a specified length, written by its type.
func lengthLanguage() language[specifiedLength] {
	return reads(one(readLength))
}
