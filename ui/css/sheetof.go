//ember:token-free
package css

import (
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
)

// SheetOf is the sheet named name of given, rules written in Go, in their order.
// A declaration none of its rule's selectors takes is dropped with the warning
// the parser gives of it in a text, and so is one whose property does not take
// its value.
func SheetOf(name string, given ...rules.Rule) (*rules.Sheet, []rules.Warning) {
	sheet := &rules.Sheet{Name: name}
	var warns []rules.Warning
	for _, rule := range given {
		kept, refused := properties.TakenBy(rule.Selectors(), rule.Declarations())
		for _, d := range refused {
			warns = append(warns, rules.Warning{
				File: name,
				Pos:  d.Pos(),
				Msg:  properties.NotTaken(rule.Selectors(), &d),
			})
		}

		valid, refusedValues := withoutRefused(kept)
		for _, r := range refusedValues {
			warns = append(warns, rules.Warning{
				File: name,
				Pos:  r.declaration.Pos(),
				Msg:  r.said,
			})
		}

		sheet.Rules = append(sheet.Rules, rules.SheetRule{Rule: rule.WithDeclarations(valid)})
	}

	return sheet, warns
}

// prepared is what Prepare keeps of a stylesheet.
type prepared struct {
	sheet *rules.Sheet
	warns []rules.Warning
}

// Prepare is the Sheet the cascade reads of s, with its warnings, made once for
// every Document that takes s (SheetOf).
func Prepare(s rules.Stylesheet) (*rules.Sheet, []rules.Warning) {
	made, _ := s.Prepared(func() any {
		sheet, warns := SheetOf(s.Name(), s.Rules()...)
		sheet.Hints = rules.HintsOf(s)

		return prepared{sheet: sheet, warns: warns}
	}).(prepared)

	return made.sheet, made.warns
}
