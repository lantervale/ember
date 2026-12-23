//ember:token-free
package css

import (
	"slices"

	"github.com/lantervale/ember/ui/internal/rules"
)

// SheetOf is the sheet named name of given, rules written in Go, in their order.
// A declaration none of its rule's selectors takes is dropped with the warning
// the parser gives of it in a text, and so is one whose property does not take
// its value.
func SheetOf(name string, given ...rules.Rule) (*Sheet, []Warning) {
	sheet := &Sheet{Name: name}
	var warns []Warning
	for _, rule := range given {
		kept, refused := takenBy(rule.Selectors(), rule.Declarations())
		for _, d := range refused {
			warns = append(warns, Warning{
				File: name,
				Pos:  d.Pos(),
				Msg:  notTaken(rule.Selectors(), &d),
			})
		}

		valid, refusedValues := withoutRefused(kept)
		for _, r := range refusedValues {
			warns = append(warns, Warning{
				File: name,
				Pos:  r.declaration.Pos(),
				Msg:  r.said,
			})
		}

		sheet.Rules = append(sheet.Rules, sheetRule{Rule: rule.WithDeclarations(valid)})
	}

	return sheet, warns
}

// takenBy parts decls into those one of sels at least takes and those none
// does, which only a rule of pseudo-elements alone can have. It leaves decls as
// it was.
func takenBy(sels []Selector, decls []Declaration) ([]Declaration, []Declaration) {
	if len(sels) == 0 || pseudoCount(sels) != len(sels) {
		return decls, nil
	}

	var kept, refused []Declaration
	for _, d := range decls {
		takes := func(s Selector) bool { return takesDeclared(s.PseudoElement(), d.Name()) }
		if slices.ContainsFunc(sels, takes) {
			kept = append(kept, d)
		} else {
			refused = append(refused, d)
		}
	}

	return kept, refused
}

// notTaken says that sels, all pseudo-elements, do not take d.
func notTaken(sels []Selector, d *Declaration) string {
	return "::" + sels[0].PseudoElement() + " does not take " + d.Name()
}
