package cascade

import (
	"slices"

	"github.com/lantervale/ember/internal/conditions"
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
		for _, selector := range rule.Selectors() {
			if doubt := selector.Doubt(); doubt != "" {
				warns = append(warns, rules.Warning{File: name, Msg: doubt})
			}
		}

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

		placed := rules.SheetRule{Rule: rule.WithDeclarations(valid)}
		if condition := rule.Condition(); condition != nil {
			sheet.Media = append(sheet.Media, conditions.Asking(*condition))
			placed.Media = []int{len(sheet.Media) - 1}
		}
		sheet.Rules = append(sheet.Rules, placed)
	}

	return sheet, warns
}

// prepared is what the cascade reads of a stylesheet, made once for every Document
// that takes it.
type prepared struct {
	sheet *rules.Sheet
	// family and browsers are its rules of a Document with no family of its own and of
	// one read as a browser's (rules.Set), nil for none.
	family, browsers *rules.Sheet
	warns            []rules.Warning
}

// Prepare is the Sheet the cascade reads of s, with its warnings, made once for
// every Document that takes s (SheetOf).
func Prepare(s rules.Stylesheet) (*rules.Sheet, []rules.Warning) {
	made := preparedOf(s)

	return made.sheet, made.warns
}

func preparedOf(s rules.Stylesheet) prepared {
	made, _ := s.Prepared(func() any { return prepare(rules.SetOf(s)) }).(prepared)

	return made
}

func prepare(set rules.Set) prepared {
	sheet, warns := SheetOfRuns(set.Name, set.Runs)
	sheet.Hints = set.Hints

	var said []rules.Warning
	sheet.Keyframes, said = keyframesOf(set.Name, set.Keyframes)
	warns = append(warns, said...)
	made := prepared{sheet: sheet, warns: warns}

	if len(set.Family) > 0 {
		made.family, warns = SheetOfRuns(set.Name, set.Family)
		made.warns = append(made.warns, warns...)
	}
	if len(set.Browsers) > 0 {
		made.browsers, warns = SheetOfRuns(set.Name, set.Browsers)
		made.warns = append(made.warns, warns...)
	}

	return made
}

// SheetOfRuns is the sheet named name of runs, in their order, each in its @media.
func SheetOfRuns(name string, runs []rules.Run) (*rules.Sheet, []rules.Warning) {
	sheet := &rules.Sheet{Name: name}
	var warns []rules.Warning
	for _, run := range runs {
		read, said := SheetOf(name, run.Rules...)
		warns = append(warns, said...)

		var around []int
		if run.Media != nil {
			sheet.Media = append(sheet.Media, run.Media)
			around = []int{len(sheet.Media) - 1}
		}

		base := len(sheet.Media)
		sheet.Media = append(sheet.Media, read.Media...)
		for _, rule := range read.Rules {
			media := slices.Clone(around)
			for _, at := range rule.Media {
				media = append(media, base+at)
			}
			rule.Media = media
			sheet.Rules = append(sheet.Rules, rule)
		}
	}

	return sheet, warns
}
