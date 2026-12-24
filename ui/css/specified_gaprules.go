package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
)

// The specified forms of the gap rule shorthands, as Chrome serializes
// them: each rule its width, style and colour in that order, but for
// those at their initial value, and each rule inset shorthand from the
// insets it sets, the four of a side once where they are the same.

var _ = func() bool {
	for _, name := range []string{computed.ShortColumnRule, computed.ShortRowRule, computed.ShortRule} {
		specifiedForm(name, gapRuleSpecified)
	}
	for name := range properties.Shorthands {
		if strings.Contains(name, "rule-inset") {
			specifiedForm(name, ruleInsetSpecified(name))
		}
	}
	return true
}()

// initialRule is the width, style and colour a gap rule leaves out.
//
//nolint:gochecknoglobals // a table
var initialRule = [3]string{kwMedium, kwNone, kwCurrentColor}

// gapRuleSpecified is a gap rule list: each rule alone or in its repeat().
func gapRuleSpecified(v []Component) string {
	if globalKeyword(v) != "" {
		return strings.ToLower(spelled(items(v)))
	}
	if ruleEntries(items(v), checkGapRule) != nil {
		return spelled(items(v))
	}

	var entries []string
	for _, part := range splitOn(items(v), isComma) {
		if len(part) == 1 && isRepeat(part[0]) {
			entries = append(entries, repeatedRuleSpecified(part[0]))
			continue
		}
		entries = append(entries, ruleSpecified(part))
	}
	return strings.Join(entries, ", ")
}

// repeatedRuleSpecified is a repeat() of gap rules: its count, then each
// rule.
func repeatedRuleSpecified(c Component) string {
	r, _ := splitRepeat(c)
	words := []string{specified("", []Component{r.count})}
	for _, rule := range r.entries {
		words = append(words, ruleSpecified(rule))
	}
	return kwRepeat + "(" + strings.Join(words, ", ") + ")"
}

// ruleSpecified is one gap rule: its width, style and colour but for
// those at their initial value, the width alone when all three are.
func ruleSpecified(rule []Component) string {
	parts, _ := gapRuleParts(rule)
	long := ruleLonghands[columnSide]

	var words []string
	for k, part := range parts {
		if part == nil {
			continue
		}
		word := specified(long[k], part)
		if word != initialRule[k] {
			words = append(words, word)
		}
	}
	if len(words) == 0 {
		return initialRule[0]
	}
	return strings.Join(words, " ")
}

// ruleInsetSpecified is a rule inset shorthand from the insets it sets,
// as its computed value is written.
func ruleInsetSpecified(name string) func(v []Component) string {
	write := insetText(name, strings.HasPrefix(name, "rule-"))
	return func(v []Component) string {
		if globalKeyword(v) != "" {
			return strings.ToLower(spelled(items(v)))
		}
		parts, ok := longhandsSpecified(name, v)
		if !ok {
			return spelled(items(v))
		}
		return write(parts)
	}
}
