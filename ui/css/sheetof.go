//ember:token-free
package css

import (
	"slices"

	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/selectors"
)

// SheetOf is the sheet named name of given, rules written in Go, in their order.
// A declaration none of its rule's selectors takes is dropped with the warning
// the parser gives of it in a text, and so is one whose property does not take
// its value.
func SheetOf(name string, given ...rules.Rule) (*rules.Sheet, []Warning) {
	sheet := &rules.Sheet{Name: name}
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

		sheet.Rules = append(sheet.Rules, rules.SheetRule{Rule: rule.WithDeclarations(valid)})
	}

	return sheet, warns
}

// takenBy parts decls into those one of sels at least takes and those none
// does, which only a rule of pseudo-elements alone can have. It leaves decls as
// it was.
func takenBy(sels []selectors.Selector, decls []rules.Declaration) ([]rules.Declaration, []rules.Declaration) {
	if len(sels) == 0 || pseudoCount(sels) != len(sels) {
		return decls, nil
	}

	var kept, refused []rules.Declaration
	for _, d := range decls {
		takes := func(s selectors.Selector) bool { return properties.TakesDeclared(s.PseudoElement(), d.Name()) }
		if slices.ContainsFunc(sels, takes) {
			kept = append(kept, d)
		} else {
			refused = append(refused, d)
		}
	}

	return kept, refused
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

// notTaken says that sels, all pseudo-elements, do not take d.
func notTaken(sels []selectors.Selector, d *rules.Declaration) string {
	return "::" + sels[0].PseudoElement() + " does not take " + d.Name()
}

// prepared is what Prepare keeps of a stylesheet.
type prepared struct {
	sheet *rules.Sheet
	warns []Warning
}

// Prepare is the Sheet the cascade reads of s, with its warnings, made once for
// every Document that takes s (SheetOf).
func Prepare(s rules.Stylesheet) (*rules.Sheet, []Warning) {
	made, _ := s.Prepared(func() any {
		sheet, warns := SheetOf(s.Name(), s.Rules()...)
		sheet.Hints = rules.HintsOf(s)

		return prepared{sheet: sheet, warns: warns}
	}).(prepared)

	return made.sheet, made.warns
}
