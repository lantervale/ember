//ember:token-free
package css

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/selectors"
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

		sheet.Rules = append(sheet.Rules, rules.SheetRule{Rule: rule.WithDeclarations(valid)})
	}

	return sheet, warns
}

// RuleText is rule, one written in Go, as CSS text; an error names a property
// whose value has no text. The look it holds in is written as the class the
// default sheet names it by, which a browser does not know.
func RuleText(rule rules.Rule) (string, error) {
	names := make([]string, len(rule.Selectors()))
	for i, sel := range rule.Selectors() {
		names[i] = selectorWritten(sel) + lookWritten(rule.Look())
	}

	declarations := rule.Declarations()
	written := make([]string, len(declarations))
	for i := range declarations {
		text, err := declarationWritten(&declarations[i])
		if err != nil {
			return "", err
		}
		written[i] = text + "; "
	}

	return strings.Join(names, ", ") + " { " + strings.Join(written, "") + "}", nil
}

// lookWritten is the class of a look, after a selector; "" for any look.
func lookWritten(look rules.Look) string {
	switch look {
	case rules.NativeLook:
		return ":" + selectors.NativeClass
	case rules.BaseSelectLook:
		return ":" + selectors.BaseSelectClass
	case rules.AnyLook:
	}

	return ""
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

// prepared is what Prepare keeps of a stylesheet.
type prepared struct {
	sheet *Sheet
	warns []Warning
}

// Prepare is the Sheet the cascade reads of s, with its warnings, made once for
// every Document that takes s (SheetOf).
func Prepare(s rules.Stylesheet) (*Sheet, []Warning) {
	made, _ := s.Prepared(func() any {
		sheet, warns := SheetOf(s.Name(), s.Rules()...)
		sheet.Hints = rules.HintsOf(s)

		return prepared{sheet: sheet, warns: warns}
	}).(prepared)

	return made.sheet, made.warns
}
