package ui_test

import (
	"fmt"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// ringed is a page of 1,000 lines given sheets, the root of its lines in outer.
func ringed(given []style.Ruleset, text string) *variablePage {
	p := newVariablePage(sheetOf(given...), css.CSS(text))
	for range 1000 {
		p.outer.Append(html.Div(ui.Class("line")))
	}
	p.lay()

	return p
}

// BenchmarkAShadowInAVariablesColour gives a page whose 1,000 lines have a shadow in a
// variable's colour another colour each frame: made of the variable in Go, and read
// by var() in a text.
func BenchmarkAShadowInAVariablesColour(b *testing.B) {
	tone := style.Custom("tone", style.Hex("#ffce76"))
	line := selector.Class("line")

	for name, page := range map[string]func() *variablePage{
		"go": func() *variablePage {
			return ringed([]style.Ruleset{style.Rule(line, style.BoxShadow(style.VarInto(tone, ringIn)))}, "")
		},
		"text": func() *variablePage {
			never := style.Rule(selector.Class("never"), style.Color(style.Var(tone)))
			return ringed([]style.Ruleset{never}, ".line { box-shadow: inset 0 0 0 3px var(--tone) }")
		},
	} {
		b.Run(name, func(b *testing.B) {
			p := page()
			b.ReportAllocs()

			i := 0
			for b.Loop() {
				i++
				ui.SetStyled(p.outer, style.Set(tone, style.RGB(uint8(i), uint8(i>>8), 0)))
				p.lay()
			}
		})
	}
}

// BenchmarkAValueMadeOfAVariableGivenEachFrame gives one element a width made of a
// variable, each frame: the declaration kept, and one made anew.
func BenchmarkAValueMadeOfAVariableGivenEachFrame(b *testing.B) {
	gap := style.Custom("gap", style.Px(12))
	kept := style.Width(style.VarInto(gap, plus8))

	for name, width := range map[string]func() style.Declaration{
		"kept": func() style.Declaration { return kept },
		"anew": func() style.Declaration { return style.Width(style.VarInto(gap, plus8)) },
	} {
		b.Run(name, func(b *testing.B) {
			p := ringed(nil, "")
			b.ReportAllocs()

			for b.Loop() {
				ui.SetStyled(p.inner, width())
				p.lay()
			}
		})
	}
}

// BenchmarkAPageLaidOutWithSums lays out, from nothing, 1,000 lines as wide as a sum.
func BenchmarkAPageLaidOutWithSums(b *testing.B) {
	sum := style.Rule(selector.Class("line"), style.Width(style.Sum(style.Percent(100), style.Px(-40))))

	for name, c := range map[string]struct {
		given []style.Ruleset
		text  string
	}{
		"go":   {given: []style.Ruleset{sum}},
		"text": {text: ".line { width: calc(100% - 40px) }"},
	} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				p := newVariablePage(sheetOf(c.given...), css.CSS(c.text))
				b.StopTimer()
				for i := range 1000 {
					p.outer.Append(html.Div(ui.Class("line"), ui.ID(fmt.Sprint("line", i))))
				}
				b.StartTimer()
				p.lay()
			}
		})
	}
}
