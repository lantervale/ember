//ember:token-free
package css

import (
	"slices"
	"sync"

	"github.com/lantervale/ember/ui/internal/counterstyles"
)

//nolint:gochecknoglobals // the predefined styles, read once
var predefinedOnce = sync.OnceValue(func() *counterstyles.Set {
	s, _ := Parse(predefinedSheet, predefinedStyles)
	rules := make([]*counterstyles.Rule, len(s.CounterStyles))
	for i, cs := range s.CounterStyles {
		rules[i] = cs.rule
	}

	return counterstyles.NewSet(nil, rules...)
})

func predefined() *counterstyles.Set { return predefinedOnce() }

// counterStylesOn says, rule by rule, which @counter-style rules of
// sheets stand in @media rules that hold for m; nil when none stands in
// any.
func counterStylesOn(sheets []*Sheet, m Media) []bool {
	var on []bool
	for _, s := range sheets {
		for _, cs := range s.CounterStyles {
			if len(cs.media) > 0 {
				on = append(on, s.counterStyleHolds(cs, m))
			}
		}
	}

	return on
}

// authorStyles are the counter styles of sheets, the @counter-style rules
// whose @media rules hold for m, the last of a name winning.
func authorStyles(sheets []*Sheet, m Media) *counterstyles.Set {
	var rules []*counterstyles.Rule
	for _, s := range sheets {
		for _, cs := range s.CounterStyles {
			if s.counterStyleHolds(cs, m) {
				rules = append(rules, cs.rule)
			}
		}
	}
	if len(rules) == 0 {
		return predefined()
	}

	return counterstyles.NewSet(predefined(), rules...)
}

func (s *Sheet) counterStyleHolds(cs CounterStyle, m Media) bool {
	return !slices.ContainsFunc(cs.media, func(i int) bool { return !matches(s.media[i], m) })
}

// counterStylesWithin is keyframesWithin for @counter-style rules.
func counterStylesWithin(rules []CounterStyle, outer []int, base int) []CounterStyle {
	out := make([]CounterStyle, len(rules))
	for i, r := range rules {
		r.media = append(slices.Clone(outer), r.media...)
		for j := len(outer); j < len(r.media); j++ {
			r.media[j] += base
		}
		out[i] = r
	}
	return out
}
