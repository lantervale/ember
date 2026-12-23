package css

import (
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/ui/internal/computed"
)

// specifiedRuleList is a gap rule's list as declared (CSS Gaps): its first
// value, the one a rule is drawn with, and its entries.
type specifiedRuleList[S any] struct {
	first   S
	entries []specifiedRuleEntry[S]
}

// specifiedRuleEntry is one entry of a gap rule's list: a value alone, or a
// repeat() of values, auto or a number of times.
type specifiedRuleEntry[S any] struct {
	values []S
	repeat bool
	auto   bool
	times  Dim
}

// specifiedRuleInset is a gap rule's inset as declared: overlap-join, or a
// length.
type specifiedRuleInset struct {
	overlapJoin bool
	length      specifiedLength
}

// readRuleList reads a gap rule's list, each value by each; false where a
// value does not read. An entry that is not one value, or a repeat() that
// does not split, is left out, as the grammar's check never passes one.
func readRuleList[S any](v []Component, each func(c Component) (S, bool)) (specifiedRuleList[S], bool) {
	var s specifiedRuleList[S]
	if len(v) == 0 {
		return s, false
	}
	first, ok := each(firstRuleValue(v))
	s.first = first

	for _, part := range splitOn(items(v), isComma) {
		if len(part) != 1 {
			continue
		}
		if !isRepeat(part[0]) {
			value, read := each(part[0])
			ok = ok && read
			s.entries = append(s.entries, specifiedRuleEntry[S]{values: []S{value}})

			continue
		}
		r, err := splitRepeat(part[0])
		if err != nil {
			continue
		}
		entry := specifiedRuleEntry[S]{repeat: true, auto: r.auto}
		if !r.auto {
			entry.times, _ = readNumber(r.count)
		}
		for _, e := range r.entries {
			value, read := each(e[0])
			ok = ok && read
			entry.values = append(entry.values, value)
		}
		s.entries = append(s.entries, entry)
	}

	return s, ok
}

// resolveRuleList is s on the element, each value by each: a repeat() of a
// number of times written out that many times, a repeat(auto, …) the auto
// run, the values after it trailing.
func resolveRuleList[S any, T comparable](
	x *ctx,
	s specifiedRuleList[S],
	each func(x *ctx, s S) T,
) computed.RuleList[T] {
	var l computed.RuleList[T]
	for _, entry := range s.entries {
		if !entry.repeat {
			l = appendRule(l, each(x, entry.values[0]))

			continue
		}
		values := make([]T, 0, len(entry.values))
		for _, v := range entry.values {
			values = append(values, each(x, v))
		}

		switch {
		case entry.auto:
			l.Auto = values
		default:
			times := int(x.resolveNumber(entry.times))
			for range times {
				for _, value := range values {
					l = appendRule(l, value)
				}
			}
		}
	}

	return l
}

// resolveRuleColour is a rule colour on the element, currentcolor the
// element's colour.
func (x *ctx) resolveRuleColour(s specifiedColour) color.Color {
	return x.resolveColour(s, x.c.Color).c
}

// readRuleInset reads a gap rule's inset: overlap-join, else a length.
func readRuleInset(c Component) (specifiedRuleInset, bool) {
	if isWord(c, kwOverlapJoin) {
		return specifiedRuleInset{overlapJoin: true}, true
	}
	length, ok := readLength(c)

	return specifiedRuleInset{length: length}, ok
}

// resolveRuleInset is s on the element.
func (x *ctx) resolveRuleInset(s specifiedRuleInset) computed.RuleInset {
	if s.overlapJoin {
		return computed.RuleInset{OverlapJoin: true}
	}

	return computed.RuleInset{Length: x.resolveLength(s.length)}
}

// ruleWidthList is a gap rule's width longhand: its first value described as
// a width (readWidth), the whole list read value by value.
func ruleWidthList(
	first func(*computed.Computed) *float32,
	list func(*computed.Computed) *computed.RuleList[float32],
) prop {
	head := firstRule(onElement(first, one(readWidth), (*ctx).resolveWidth, widths))

	return movingRuleList(head, list, first, readWidth, (*ctx).resolveWidth, widths)
}

// ruleColourList is a gap rule's colour longhand: its first value described
// as a colour that may be currentcolor, marked by f, the whole list read
// value by value.
func ruleColourList(
	f computed.CurrentColorFields,
	first func(*computed.Computed) *color.Color,
	list func(*computed.Computed) *computed.RuleList[color.Color],
) prop {
	head := firstRule(describedCurrentColor(f, first).prop())

	return movingRuleList(head, list, first, readColourValue(false), (*ctx).resolveRuleColour, colors)
}
