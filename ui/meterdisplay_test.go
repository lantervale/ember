package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

func TestAMeterAndAProgressHaveTheSizeOfTheirBarInAnyDisplay(t *testing.T) {
	for _, control := range []func(...ui.Arg) *ui.Node{html.Meter, html.Progress} {
		for _, display := range []string{"inline", "table", "inline-table", "table-caption"} {
			bar := control(ui.Value("0.5"), css.Style("display: "+display), ui.Text("words"))
			t.Run(bar.TagName()+" "+display, func(t *testing.T) {
				doc := usual.Document(css.CSS(`
					body { margin: 0; font: 20px/30px Go }
					meter, progress { width: 80px; height: 16px }
				`))
				doc.Body().Append(html.P(ui.Text("a "), bar, ui.Text(" b")))
				doc.Layout(geom.V2(400, 200))

				box := doc.BorderBox(bar)

				assert.InDelta(t, 80, box.W, 0.01)
				assert.InDelta(t, 16, box.H, 0.01)
			})
		}
	}
}
