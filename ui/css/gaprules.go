package css

import (
	"errors"
	"fmt"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// The gap rules (CSS Gaps) are the lines drawn in the gaps between a
// container's columns (column-rule-*) and between its rows (row-rule-*).
// Each of their widths, styles and colours is a comma list: values, and
// repeat()s of values a number of times or as often as the gaps take
// (auto), in one repeat() at most.

func isComma(c Component) bool { return c.Kind == Comma }

// isRepeat reports whether c is a repeat() function.
func isRepeat(c Component) bool { return c.Kind == Function && strings.EqualFold(c.Text, kwRepeat) }

// ruleRepeat is a repeat() of a gap rule's list, its count and its
// entries split.
type ruleRepeat struct {
	auto    bool
	count   Component
	entries [][]Component
}

// splitRepeat reads repeat()'s arguments: auto or a number of times of 1
// or more, then one entry at least.
func splitRepeat(c Component) (ruleRepeat, error) {
	parts := splitOn(items(c.Args), isComma)
	if len(parts) < 2 {
		return ruleRepeat{}, errors.New("repeat() takes a count and one value at least")
	}
	head := parts[0]
	if len(head) != 1 {
		return ruleRepeat{}, errors.New("repeat() takes auto or a number of times first")
	}
	count := head[0]
	auto := isWord(count, kwAuto)
	counted := positiveInteger(count) == nil
	computed := count.Kind == Function && wholeNumber(count) == nil
	if !auto && !counted && !computed {
		return ruleRepeat{}, fmt.Errorf("repeat() takes auto or an integer of 1 or more, found %q", count.String())
	}
	return ruleRepeat{auto: auto, count: count, entries: parts[1:]}, nil
}

// ruleEntries checks a gap rule list: each entry, alone or in a
// repeat(), with each, and auto in one repeat() at most.
func ruleEntries(v []Component, each check) error {
	autos := 0
	for _, part := range splitOn(v, isComma) {
		if len(part) == 1 && isRepeat(part[0]) {
			r, err := splitRepeat(part[0])
			if err != nil {
				return err
			}
			if r.auto {
				autos++
			}
			for _, entry := range r.entries {
				if entryErr := each(entry); entryErr != nil {
					return entryErr
				}
			}
			continue
		}
		if len(part) == 0 {
			return errors.New("empty item in a list")
		}
		if err := each(part); err != nil {
			return err
		}
	}
	if autos > 1 {
		return errors.New("a gap rule list takes one repeat(auto, …) at most")
	}
	return nil
}

// ruleList checks the widths, styles or colours of a gap rule, each value
// matching t.
func ruleList(t term) check {
	return func(v []Component) error {
		return ruleEntries(v, single(t))
	}
}

// The sides of the gap rules: between columns, between rows.
const (
	columnSide = kwColumn
	rowSide    = kwRow
)

// ruleBreakWords and ruleItemsWords are where a gap rule is cut and
// beside which items it shows.
//
//nolint:gochecknoglobals // the keywords of the gap rules
var (
	ruleBreakWords = []string{kwNormal, kwNone, "intersection"}
	ruleItemsWords = []string{kwNormal, kwAll, "around", "between"}
	ruleBreaks     = map[string]computed.RuleBreak{kwNormal: computed.RuleBreakNormal, kwNone: computed.RuleBreakNone,
		"intersection": computed.RuleBreakIntersection}
	ruleItems = map[string]computed.RuleItems{kwNormal: computed.RuleItemsNormal, kwAll: computed.RuleItemsAll,
		"around": computed.RuleItemsAround, "between": computed.RuleItemsBetween}
)

// The gap rule shorthands: the column rules', the row rules' and both.
const (
	shortColumnRule = "column-rule"
	shortRowRule    = "row-rule"
	shortRule       = "rule"
)

// ruleLonghands are the width, style and colour of the gap rules a
// column-rule, row-rule or rule sets.
//
//nolint:gochecknoglobals,goconst // the longhands of a gap rule, by side
var ruleLonghands = map[string][3]string{
	columnSide: {propColumnRuleWidth, "column-rule-style", "column-rule-color"},
	rowSide:    {propRowRuleWidth, "row-rule-style", "row-rule-color"},
}

// checkGapRule takes one gap rule: a width, a style and a colour, each
// at most once, in any order.
func checkGapRule(v []Component) error {
	_, err := gapRuleParts(v)
	return err
}

// gapRuleParts is one gap rule split into its width, style and colour,
// each nil where the rule leaves it out.
func gapRuleParts(v []Component) ([3][]Component, error) {
	var parts [3][]Component
	long := ruleLonghands[columnSide]
	if len(v) == 0 || len(v) > len(long) {
		return parts, fmt.Errorf("a gap rule takes a width, a style and a colour, found %d values", len(v))
	}
next:
	for _, c := range v {
		for i, l := range long {
			if parts[i] == nil && checks[l]([]Component{c}) == nil && !isRepeat(c) {
				parts[i] = []Component{c}
				continue next
			}
		}
		return parts, fmt.Errorf("%q is no width, style or colour left to a gap rule", c.String())
	}
	return parts, nil
}

// expandGapRule splits column-rule, row-rule or rule into the lists of
// widths, styles and colours of the sides it sets, a rule leaving out
// its width, style or colour giving it its initial value there.
func expandGapRule(sides []string, v []Component, out map[string][]Component) error {
	if err := ruleEntries(v, checkGapRule); err != nil {
		return err
	}
	var lists [3][]Component
	for i, part := range splitOn(v, isComma) {
		var entry [3][]Component
		if len(part) == 1 && isRepeat(part[0]) {
			entry = repeatedRuleParts(part[0])
		} else {
			entry = ruleParts(part)
		}
		for k := range lists {
			if i > 0 {
				lists[k] = append(lists[k], Component{Token: Token{Kind: Comma, Text: ","}})
			}
			lists[k] = append(lists[k], entry[k]...)
		}
	}
	for _, side := range sides {
		for k, name := range ruleLonghands[side] {
			out[name] = lists[k]
		}
	}
	return nil
}

// ruleParts is one gap rule's width, style and colour, those it leaves
// out at their initial values.
func ruleParts(rule []Component) [3][]Component {
	parts, _ := gapRuleParts(rule)
	for k, name := range ruleLonghands[columnSide] {
		if parts[k] == nil {
			parts[k] = initialValue(name)
		}
	}
	return parts
}

// repeatedRuleParts is a repeat() of gap rules as one repeat() of widths,
// one of styles and one of colours, with its count.
func repeatedRuleParts(c Component) [3][]Component {
	r, _ := splitRepeat(c)
	var args [3][]Component
	for k := range args {
		args[k] = []Component{r.count}
	}
	for _, rule := range r.entries {
		parts := ruleParts(rule)
		for k := range args {
			args[k] = append(args[k], Component{Token: Token{Kind: Comma, Text: ","}}, blank())
			args[k] = append(args[k], parts[k]...)
		}
	}
	var out [3][]Component
	for k := range out {
		repeat := Component{Token: Token{Kind: Function, Text: kwRepeat}, Args: args[k]}
		out[k] = []Component{repeat}
	}
	return out
}

// expandRuleSides gives one value to the column and the row longhand of
// rule-width, rule-style, rule-color, rule-break or rule-visibility-items.
func expandRuleSides(long []string, v []Component, out map[string][]Component) error {
	if err := checks[long[0]](v); err != nil {
		return err
	}
	for _, l := range long {
		out[l] = v
	}
	return nil
}

// firstRuleValue is the first value of a gap rule list: the one a
// column rule is drawn with.
func firstRuleValue(v []Component) Component {
	first := v[0]
	if !isRepeat(first) {
		return first
	}
	r, _ := splitRepeat(first)
	return r.entries[0][0]
}
