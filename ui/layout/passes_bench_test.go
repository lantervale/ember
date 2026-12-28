package layout_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// BenchmarkALongPageScrollsForTheFirstTime lays out six thousand short lines in a box they
// overflow: its scrollbar takes room, so that the lines are laid out twice.
func BenchmarkALongPageScrollsForTheFirstTime(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		b.StopTimer()
		d := usual.Document()
		box := html.Div(css.Style("height: 300px; overflow: auto"))
		for range 6000 {
			box.Append(html.Div(ui.Text("line")))
		}
		d.Body().Append(box)
		b.StartTimer()
		d.Layout(geom.V2(400, 400))
	}
}
