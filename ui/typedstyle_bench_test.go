package ui_test

import (
	"testing"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

// BenchmarkAHundredElementsStyledInGoEachFrame gives 100 elements five properties anew
// each frame, as a game's HUD that follows its world does: the style alone, then the
// frame's layout with it.
func BenchmarkAHundredElementsStyledInGoEachFrame(b *testing.B) {
	for name, lays := range map[string]bool{"set": false, "set and laid out": true} {
		b.Run(name, func(b *testing.B) {
			p := newVariablePage(sheetOf())
			var bars []*ui.Node
			for range 100 {
				bar := html.Div()
				bars = append(bars, bar)
				p.outer.Append(bar)
			}
			p.lay()
			b.ReportAllocs()

			frame := 0
			for b.Loop() {
				frame++
				for i, bar := range bars {
					ui.SetStyled(bar,
						style.Width(style.Px(float64(10+(frame+i)%200))),
						style.Height(style.Px(4)),
						style.Left(style.Percent(float64(i))),
						style.Opacity(0.5),
						style.BackgroundColor(style.RGB(uint8(i), uint8(frame), 0)),
					)
				}
				if lays {
					p.lay()
				}
			}
		})
	}
}
