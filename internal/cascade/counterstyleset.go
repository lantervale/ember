package cascade

import (
	"slices"

	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/counterstyles"
	"github.com/lantervale/ember/internal/rules"
)

// counterStylesOn says, rule by rule, which @counter-style rules of
// sheets stand in @media rules that hold for m; nil when none stands in
// any.
func counterStylesOn(sheets []*rules.Sheet, m conditions.Media) []bool {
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
func authorStyles(sheets []*rules.Sheet, m conditions.Media) *counterstyles.Set {
	var rules []*counterstyles.Rule
	for _, s := range sheets {
		for _, cs := range s.CounterStyles {
			if counterStyleHolds(s, cs, m) {
				rules = append(rules, cs.Rule)
			}
		}
	}
	if len(rules) == 0 {
		return counterstyles.Predefined()
	}

	return counterstyles.NewSet(counterstyles.Predefined(), rules...)
}

func counterStyleHolds(s *rules.Sheet, cs rules.SheetCounterStyle, m conditions.Media) bool {
	return !slices.ContainsFunc(cs.Media, func(i int) bool { return !conditions.MatchesMedium(s.Media[i], m) })
}
