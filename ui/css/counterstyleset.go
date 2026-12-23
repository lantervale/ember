//ember:token-free
package css

import (
	"slices"
	"sync"

	"github.com/lantervale/ember/ui/internal/counterstyles"
	"github.com/lantervale/ember/ui/internal/rules"
)

//nolint:gochecknoglobals // the predefined styles, read once
var predefinedOnce = sync.OnceValue(func() *counterstyles.Set {
	s, _ := Parse(predefinedSheet, predefinedStyles)
	rules := make([]*counterstyles.Rule, len(s.CounterStyles))
	for i, cs := range s.CounterStyles {
		rules[i] = cs.Rule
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
			if len(cs.Media) > 0 {
				on = append(on, counterStyleHolds(s, cs, m))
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
			if counterStyleHolds(s, cs, m) {
				rules = append(rules, cs.Rule)
			}
		}
	}
	if len(rules) == 0 {
		return predefined()
	}

	return counterstyles.NewSet(predefined(), rules...)
}

func counterStyleHolds(s *Sheet, cs rules.SheetCounterStyle, m Media) bool {
	return !slices.ContainsFunc(cs.Media, func(i int) bool { return !matches(s.Media[i], m) })
}

// counterStylesWithin is keyframesWithin for @counter-style rules.
func counterStylesWithin(styles []rules.SheetCounterStyle, outer []int, base int) []rules.SheetCounterStyle {
	out := make([]rules.SheetCounterStyle, len(styles))
	for i, r := range styles {
		r.Media = append(slices.Clone(outer), r.Media...)
		for j := len(outer); j < len(r.Media); j++ {
			r.Media[j] += base
		}
		out[i] = r
	}
	return out
}
