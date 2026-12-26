package ui_test

import (
	"fmt"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// panelsRead is a page of 1,000 lines in 100 panels, each line reading gap, or the
// text var() of it.
func panelsRead(gap *style.Variable[style.Size], text bool) *variablePage {
	given := []style.Ruleset{style.Rule(selector.Class("panel"), style.FontSize(style.Px(20)))}
	sheet := ""
	if text {
		sheet = ".line { width: var(--gap) }"
	} else {
		given = append(given, style.Rule(selector.Class("line"), style.Width(style.Var(gap))))
	}

	p := newVariablePage(sheetOf(given...), css.CSS(sheet))
	for range 100 {
		panel := html.Div(ui.Class("panel"))
		for range 10 {
			panel.Append(html.Div(ui.Class("line")))
		}
		p.outer.Append(panel)
	}

	return p
}

// BenchmarkAVariableGivenANewValueEachFrame lays out a page whose 1,000 lines read a
// variable its root element is given anew, in Go and in text.
func BenchmarkAVariableGivenANewValueEachFrame(b *testing.B) {
	for name, set := range map[string]func(p *variablePage, gap *style.Variable[style.Size], i int){
		"go, px": func(p *variablePage, gap *style.Variable[style.Size], i int) {
			ui.SetStyled(p.outer, style.Set(gap, style.Px(float64(10+i%500))))
		},
		"go, em": func(p *variablePage, gap *style.Variable[style.Size], i int) {
			ui.SetStyled(p.outer, style.Set(gap, style.Em(float64(1+i%50))))
		},
		"go, the same value": func(p *variablePage, gap *style.Variable[style.Size], _ int) {
			ui.SetStyled(p.outer, style.Set(gap, style.Px(10)))
		},
		"text": func(p *variablePage, _ *style.Variable[style.Size], i int) {
			css.SetStyle(p.outer, fmt.Sprintf("--gap: %dpx", 10+i%500))
		},
	} {
		b.Run(name, func(b *testing.B) {
			gap := style.Custom("gap", style.Px(12))
			p := panelsRead(gap, name == "text")
			p.lay()
			b.ReportAllocs()

			i := 0
			for b.Loop() {
				i++
				set(p, gap, i)
				p.lay()
			}
		})
	}
}

// BenchmarkAPageWhosePanelsSetAVariable lays out, from nothing, a page whose 100
// panels set the variable their lines read, by a rule in Go or by a sheet.
func BenchmarkAPageWhosePanelsSetAVariable(b *testing.B) {
	for name, opts := range map[string]func(gap *style.Variable[style.Size]) []ui.DocumentOption{
		"no variable": func(*style.Variable[style.Size]) []ui.DocumentOption {
			return []ui.DocumentOption{sheetOf(style.Rule(selector.Class("line"), style.Width(style.Px(10))))}
		},
		"go, px": func(gap *style.Variable[style.Size]) []ui.DocumentOption {
			return []ui.DocumentOption{sheetOf(
				style.Rule(selector.Class("panel"), style.Set(gap, style.Px(10))),
				style.Rule(selector.Class("line"), style.Width(style.Var(gap))),
			)}
		},
		"go, em": func(gap *style.Variable[style.Size]) []ui.DocumentOption {
			return []ui.DocumentOption{sheetOf(
				style.Rule(selector.Class("panel"), style.Set(gap, style.Em(1))),
				style.Rule(selector.Class("line"), style.Width(style.Var(gap))),
			)}
		},
		"go read, a sheet sets": func(gap *style.Variable[style.Size]) []ui.DocumentOption {
			return []ui.DocumentOption{
				sheetOf(style.Rule(selector.Class("line"), style.Width(style.Var(gap)))),
				css.CSS(".panel { --gap: 10px }"),
			}
		},
		"text": func(*style.Variable[style.Size]) []ui.DocumentOption {
			return []ui.DocumentOption{sheetOf(), css.CSS(".panel { --gap: 10px } .line { width: var(--gap) }")}
		},
		"text, @property": func(*style.Variable[style.Size]) []ui.DocumentOption {
			return []ui.DocumentOption{sheetOf(), css.CSS(`
@property --gap { syntax: "<length>"; inherits: true; initial-value: 1px }
.panel { --gap: 10px } .line { width: var(--gap) }`)}
		},
	} {
		b.Run(name, func(b *testing.B) {
			gap := style.Custom("gap", style.Px(12))
			b.ReportAllocs()
			for b.Loop() {
				b.StopTimer()
				p := &variablePage{doc: usual.Document(opts(gap)...)}
				for i := range 100 {
					panel := html.Div(ui.Class("panel"), ui.ID(fmt.Sprint("panel", i)))
					for range 10 {
						panel.Append(html.Div(ui.Class("line")))
					}
					p.doc.Body().Append(panel)
				}
				b.StartTimer()
				p.lay()
			}
		})
	}
}

// BenchmarkALaidPageLearnsAVariableFromAnElement gives one element of a page already
// laid out a variable no rule names, a new one each round: the page is styled again
// whole, once for each variable.
func BenchmarkALaidPageLearnsAVariableFromAnElement(b *testing.B) {
	p := panelsRead(style.Custom("gap", style.Px(12)), false)
	p.lay()
	b.ReportAllocs()

	i := 0
	for b.Loop() {
		i++
		learned := style.Custom(fmt.Sprint("learned", i), style.Px(12))
		ui.SetStyled(p.inner, style.Height(style.Var(learned)))
		p.lay()
	}
}
