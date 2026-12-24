//ember:token-free
package css

import (
	"slices"

	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/rules"
)

// mediaOff is, for each of sheets with @media rules, the rules whose
// queries don't all hold for m; nil when no sheet has any.
func mediaOff(sheets []*rules.Sheet, m conditions.Media) [][]bool {
	return rulesOff(sheets, m, false)
}

// rulesOff is mediaOff with the rules of @starting-style on when
// starting is set, else off.
func rulesOff(sheets []*rules.Sheet, m conditions.Media, starting bool) [][]bool {
	var off [][]bool
	for si, s := range sheets {
		if len(s.Media) == 0 && (starting || !hasStarting(s)) {
			continue
		}
		if off == nil {
			off = make([][]bool, len(sheets))
		}
		holds := make([]bool, len(s.Media))
		for i, l := range s.Media {
			holds[i] = conditions.MatchesMedium(l, m)
		}
		off[si] = make([]bool, len(s.Rules))
		for ri := range s.Rules {
			off[si][ri] = s.Rules[ri].Starting() && !starting
			for _, i := range s.Rules[ri].Media {
				if !holds[i] {
					off[si][ri] = true
				}
			}
		}
	}
	return off
}

// hasStarting reports whether some rule of s is in @starting-style.
func hasStarting(s *rules.Sheet) bool {
	return slices.ContainsFunc(s.Rules, func(r rules.SheetRule) bool { return r.Starting() })
}

// startingRules reports whether some rule of sheets is in @starting-style.
func startingRules(sheets []*rules.Sheet) bool {
	return slices.ContainsFunc(sheets, hasStarting)
}

func sameOff(a, b [][]bool) bool {
	return slices.EqualFunc(a, b, slices.Equal[[]bool])
}
