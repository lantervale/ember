package css

import (
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/ui/internal/computed"
)

// readRuleList reads a gap rule's list, each value by each; false where a
// value does not read. An entry that is not one value, or a repeat() that
// does not split, is left out, as the grammar's check never passes one.
func readRuleList[S any](v []Component, each func(c Component) (S, bool)) (specifiedRuleList[S], bool) {
	var s specifiedRuleList[S]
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
			s.Entries = append(s.Entries, specifiedRuleEntry[S]{Values: []S{value}})

			continue
		}
		r, err := splitRepeat(part[0])
		if err != nil {
			continue
		}
		entry := specifiedRuleEntry[S]{Repeat: true, Auto: r.auto}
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

// resolveRuleList is s on the element, each value by each: a repeat() of a
// number of times written out that many times, a repeat(auto, …) the auto
// run, the values after it trailing.
func resolveRuleList[S any, T comparable](
	x *ctx,
	s specifiedRuleList[S],
	each func(x *ctx, s S) T,
) computed.RuleList[T] {
	var l computed.RuleList[T]
	for _, entry := range s.Entries {
		if !entry.Repeat {
			l = appendRule(l, each(x, entry.Values[0]))

			continue
		}
		values := make([]T, 0, len(entry.Values))
		for _, v := range entry.Values {
			values = append(values, each(x, v))
		}

		switch {
		case entry.Auto:
			l.Auto = values
		default:
			times := int(x.resolveNumber(entry.Times))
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
		return specifiedRuleInset{OverlapJoin: true}, true
	}
	length, ok := readLength(c)

	return specifiedRuleInset{Length: length}, ok
}

// resolveRuleInset is s on the element.
func (x *ctx) resolveRuleInset(s specifiedRuleInset) computed.RuleInset {
	if s.OverlapJoin {
		return computed.RuleInset{OverlapJoin: true}
	}

	return computed.RuleInset{Length: x.resolveLength(s.Length)}
}

// ruleStyle is a gap rule's style longhand: the first of the list, the one a
// rule is drawn with.
func ruleStyle(get func(*computed.Computed) *computed.BorderStyle) prop {
	styles := keywords(borderStyles)
	readFirst := func(v []Component) (computed.BorderStyle, bool) {
		if len(v) == 0 {
			return computed.BorderNone, false
		}

		return styles.read([]Component{firstRuleValue(v)})
	}

	p := describedKeyword(get).lateProp(reads(readFirst).writtenAs(styles.write))
	p.anim.text = keywordText(get, borderStyles)

	return p
}

// ruleWidthList is a gap rule's width longhand: its first value described as
// a width (readWidth), the whole list read value by value.
func ruleWidthList(
	first func(*computed.Computed) *float32,
	list func(*computed.Computed) *computed.RuleList[float32],
) prop {
	head := onElement(first, one(readWidth), (*ctx).resolveWidth, widths)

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
	head := describedCurrentColor(f, first).prop()

	return movingRuleList(head, list, first, readColourValue(false), (*ctx).resolveRuleColour, colors)
}
