package properties

import (
	"slices"

	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/selectors"
)

// TakenBy parts decls into those one of sels at least takes and those none
// does, which only a rule of pseudo-elements alone can have. It leaves decls as
// it was.
func TakenBy(sels []selectors.Selector, decls []rules.Declaration) ([]rules.Declaration, []rules.Declaration) {
	if len(sels) == 0 || pseudoCount(sels) != len(sels) {
		return decls, nil
	}

	var kept, refused []rules.Declaration
	for _, d := range decls {
		takes := func(s selectors.Selector) bool { return TakesDeclared(s.PseudoElement(), d.Name()) }
		if slices.ContainsFunc(sels, takes) {
			kept = append(kept, d)
		} else {
			refused = append(refused, d)
		}
	}

	return kept, refused
}

// NotTaken says that sels, all pseudo-elements, do not take d.
func NotTaken(sels []selectors.Selector, d *rules.Declaration) string {
	return "::" + sels[0].PseudoElement() + " does not take " + d.Name()
}

// pseudoCount counts the pseudo-element selectors in sels.
func pseudoCount(sels []selectors.Selector) int {
	n := 0
	for _, s := range sels {
		if s.PseudoElement() != "" {
			n++
		}
	}
	return n
}
