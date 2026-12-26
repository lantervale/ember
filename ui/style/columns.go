package style

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// ColumnCountNumber is what a late ColumnCount settles to: ColumnCountAuto or a whole
// number of 1 or more.
type ColumnCountNumber = values.Count

// ColumnCountAuto leaves the number of columns to ColumnWidth.
//
//nolint:gochecknoglobals // a constant of a struct type
var ColumnCountAuto = ColumnCountNumber{Auto: true}

// ColumnCountValue is what ColumnCount is given: a whole number of 1 or more,
// ColumnCountAuto, a keyword of the cascade, or a late value.
type ColumnCountValue interface {
	int | ColumnCountNumber | Keyword | *Late[ColumnCountNumber]
}

// ColumnCount is how many columns the text of an element is laid out in, as many at
// most where it has a ColumnWidth too.
//
//go:noinline
func ColumnCount[V ColumnCountValue](value V) Declaration {
	number, isNumber := any(value).(int)
	if !isNumber {
		return declare[ColumnCountNumber](computed.PropColumnCount, value)
	}

	count := ColumnCountNumber{Whole: wholeNumber(number)}

	return declare[ColumnCountNumber](computed.PropColumnCount, count)
}

// ColumnWidth is the least width of the columns the text of an element is laid out in,
// as many as its box holds. It is a length of 0 or more, never a percentage, or Auto to
// leave it to ColumnCount.
//
//go:noinline
func ColumnWidth[V SizeValue](value V) Declaration {
	return declare[Size]("column-width", value)
}

// ColumnRuleWidth is the thickness of the line between two columns, which is only drawn
// with a style (ColumnRuleStyle). It is a length of 0 or more, never a percentage.
//
//go:noinline
func ColumnRuleWidth[V BorderWidthValue](value V) Declaration {
	if word, isWord := any(value).(BorderWidthWord); isWord {
		return declare[values.RuleList[values.Width]](computed.PropColumnRuleWidth, everyRule(word))
	}

	return declareFrom(computed.PropColumnRuleWidth, value, ruleWidthOf)
}

func ruleWidthOf(size Size) values.RuleList[values.Width] {
	return everyRule(borderWidthOf(size))
}

// ColumnRuleStyle is how the line between two columns is drawn. BorderHidden draws
// nothing, as BorderNone.
//
//go:noinline
func ColumnRuleStyle[V BorderStyleValue](value V) Declaration {
	return declareFrom("column-rule-style", value, ruleStyleOf)
}

func ruleStyleOf(kind BorderStyleKind) computed.BorderStyle {
	return kind.Style
}

// ColumnRuleColor is the colour of the line between two columns, CurrentColor unless
// given.
//
//go:noinline
func ColumnRuleColor[V ColorValue](value V) Declaration {
	return declareFrom(computed.PropColumnRuleColor, value, everyRule[AnyColor])
}

// everyRule is the list of a line between columns that gives value to each of them.
func everyRule[S any](value S) values.RuleList[S] {
	entry := values.RuleEntry[S]{Values: []S{value}}

	return values.RuleList[S]{
		First:   value,
		Entries: []values.RuleEntry[S]{entry},
	}
}

// BreakInsideKind is what BreakInside takes: whether an element may be cut between two
// columns. It is made by name: BreakInsideAuto, BreakInsideAvoid.
type BreakInsideKind struct {
	avoid bool
}

// Whether an element may be cut: where its column ends, or not where that can be
// helped.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	BreakInsideAuto  = BreakInsideKind{}
	BreakInsideAvoid = BreakInsideKind{avoid: true}
)

// BreakInsideValue is what BreakInside is given: a BreakInsideKind, a keyword of the
// cascade, or a late value.
type BreakInsideValue interface {
	BreakInsideKind | Keyword | *Late[BreakInsideKind]
}

// BreakInside is whether an element may be cut between two columns.
//
//go:noinline
func BreakInside[V BreakInsideValue](value V) Declaration {
	return declareFrom("break-inside", value, breakAvoided)
}

func breakAvoided(kind BreakInsideKind) bool {
	return kind.avoid
}
