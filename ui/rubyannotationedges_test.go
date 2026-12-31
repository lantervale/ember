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

// rubyLine is the height of a line holding a ruby whose annotation has the
// declarations edges, and how far the annotation's box stands from the line's top.
func rubyLine(position, edges string) (float32, float32) {
	annotation := html.Rt(ui.Text("ab"))
	line := html.Div(html.Ruby(ui.Text("base"), annotation))
	d := usual.Document(css.CSS(`
div { width: 300px; font-size: 20px; line-height: 24px; }
ruby { ruby-position: ` + position + `; }
rt { ` + edges + ` }`))
	d.Body().Append(line)
	d.Layout(geom.V2(400, 300))

	held, _ := d.BoxOf(line)
	at, _ := d.BoxOf(annotation)

	return held.H, at.Y - held.Y
}

// The growths are Chrome 158's: a pixel more than the edges, as the annotation then takes its
// whole line of 11px, and not its em box of 10px.
func TestALineGrowsByTheEdgesOfARubyAnnotation(t *testing.T) {
	t.Parallel()

	for _, position := range []string{"over", "under"} {
		plain, plainTop := rubyLine(position, "")

		for edges, grows := range map[string]float32{
			"padding-bottom: 5px":                  6,
			"padding-top: 5px":                     6,
			"border-bottom: 7px solid transparent": 8,
			"border-top: 7px solid transparent":    8,
			"margin-bottom: 11px":                  12,
			"margin-top: 11px":                     12,
			"padding: 0 6px":                       0,
			"padding-bottom: 5px; border-bottom: 7px solid; margin-bottom: 11px": 24,
			"padding-top: 5px; margin-top: -5px":                                 1,
			"margin-bottom: -5px":                                                -1,
		} {
			height, _ := rubyLine(position, edges)
			assert.InDelta(t, plain+grows, height, 0.01, "%s: %s", position, edges)
		}

		_, below := rubyLine(position, "margin-bottom: 11px")
		assert.InDelta(t, plainTop+1, below, 0.01, "%s: a margin below leaves the annotation but for its line", position)

		_, above := rubyLine(position, "margin-top: 11px")
		assert.InDelta(t, plainTop+12, above, 0.01, "%s: a margin above moves it down", position)
	}
}
