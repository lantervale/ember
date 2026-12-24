package css

import (
	"strings"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/values"
)

// The gap rules' lists of widths and colours as transitions and
// animations move them (CSS Gaps): each repeat() of a number of times
// written out, both lists repeated to the least common multiple of their
// lengths, then moved value by value. With a repeat(auto, …) in both,
// the values before it and after it must be as many in each, and the
// auto repeats' own go to their least common multiple; a list with one
// and a list without flip halfway.

var (
	_ = writes(propColumnRuleWidth, ruleWidthsText(columnRuleWidths, columnRuleWidth, columnRuleStyle), whileMoving)
	_ = writes(propRowRuleWidth, ruleWidthsText(rowRuleWidths, rowRuleWidth, rowRuleStyle), whileMoving)
	_ = writes("column-rule-color", ruleListText(columnRuleColors, columnRuleColor, colourText), whileMoving)
	_ = writes("row-rule-color", ruleListText(rowRuleColors, rowRuleColor, colourText), whileMoving)
)

func columnRuleWidths(c *computed.Computed) *computed.RuleList[float32] { return &c.ColumnRuleWidths }

func rowRuleWidths(c *computed.Computed) *computed.RuleList[float32] { return &c.RowRuleWidths }

func columnRuleColors(c *computed.Computed) *computed.RuleList[color.Color] {
	return &c.ColumnRuleColors
}

func rowRuleColors(c *computed.Computed) *computed.RuleList[color.Color] { return &c.RowRuleColors }

func columnRuleWidth(c *computed.Computed) *float32 { return &c.ColumnRuleWidth }

func rowRuleWidth(c *computed.Computed) *float32 { return &c.RowRuleWidth }

func columnRuleColor(c *computed.Computed) *color.Color { return &c.ColumnRuleColor }

func rowRuleColor(c *computed.Computed) *color.Color { return &c.RowRuleColor }

func columnRuleStyle(c *computed.Computed) computed.BorderStyle { return c.ColumnRuleStyle }

func rowRuleStyle(c *computed.Computed) computed.BorderStyle { return c.RowRuleStyle }

func widthText(w float32) string { return decimal(w) + "px" }

// snappedWidthText is a rule's width snapped as Chrome snaps a border's:
// towards zero to a whole point, a width under one point one, as on a
// display of a pixel a point.
func snappedWidthText(w float32) string {
	var points *measures
	snapped := points.snap(w, true)
	return widthText(snapped)
}

// ruleWidthsText writes the rules' widths list reads, snapped where the
// rules have a style, as Chrome snaps them, and as they move where they
// have none.
func ruleWidthsText(
	list func(*computed.Computed) *computed.RuleList[float32],
	firstOf func(*computed.Computed) *float32,
	styleOf func(*computed.Computed) computed.BorderStyle,
) func(s *computed.Computed) string {
	snapped := ruleListText(list, firstOf, snappedWidthText)
	moving := ruleListText(list, firstOf, widthText)
	return func(s *computed.Computed) string {
		if styleOf(s) == computed.BorderNone {
			return moving(s)
		}
		return snapped(s)
	}
}

func colourText(c color.Color) string {
	write := colourOf(func(*computed.Computed) color.Color { return c })
	return write(nil)
}

// ruleListText writes the gap rule list list reads, or the list of the
// first value alone, each value by write, a repeat(auto, …) as one.
func ruleListText[T comparable](
	list func(*computed.Computed) *computed.RuleList[T],
	firstOf func(*computed.Computed) *T,
	write func(T) string,
) func(s *computed.Computed) string {
	return func(s *computed.Computed) string {
		l := wholeList(*list(s), *firstOf(s))
		parts := writtenEach(l.Leading, write)
		if len(l.Auto) > 0 {
			auto := writtenEach(l.Auto, write)
			parts = append(parts, kwRepeat+"(auto, "+strings.Join(auto, ", ")+")")
		}
		parts = append(parts, writtenEach(l.Trailing, write)...)
		return strings.Join(parts, ", ")
	}
}

func writtenEach[T any](values []T, write func(T) string) []string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = write(v)
	}
	return out
}

// readRuleList reads a gap rule's list, each value by each; false where a
// value does not read. An entry that is not one value, or a repeat() that
// does not split, is left out, as the grammar's check never passes one.
func readRuleList[S any](v []Component, each func(c Component) (S, bool)) (values.RuleList[S], bool) {
	var s values.RuleList[S]
	if len(v) == 0 {
		return s, false
	}
	first, ok := each(firstRuleValue(v))
	s.First = first

	for _, part := range splitOn(items(v), isComma) {
		if len(part) != 1 {
			continue
		}
		if !isRepeat(part[0]) {
			value, read := each(part[0])
			ok = ok && read
			s.Entries = append(s.Entries, values.RuleEntry[S]{Values: []S{value}})

			continue
		}
		r, err := splitRepeat(part[0])
		if err != nil {
			continue
		}
		entry := values.RuleEntry[S]{Repeat: true, Auto: r.auto}
		if !r.auto {
			entry.Times, _ = readNumber(r.count)
		}
		for _, e := range r.entries {
			value, read := each(e[0])
			ok = ok && read
			entry.Values = append(entry.Values, value)
		}
		s.Entries = append(s.Entries, entry)
	}

	return s, ok
}

// readRuleInset reads a gap rule's inset: overlap-join, else a length.
func readRuleInset(c Component) (values.RuleInset, bool) {
	if isWord(c, kwOverlapJoin) {
		return values.RuleInset{OverlapJoin: true}, true
	}
	length, ok := readLength(c)

	return values.RuleInset{Length: length}, ok
}
