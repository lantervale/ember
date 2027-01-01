package layout_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestPhysicalAnchorInsetsIgnoreTheBoxsWritingMode checks that left, top,
// right and bottom set by anchor() place a box the same whatever its own
// writing mode and direction, as Chrome does.
func TestPhysicalAnchorInsetsIgnoreTheBoxsWritingMode(t *testing.T) {
	const page = `body { margin: 0 }
.c { position: relative; width: 600px; height: 400px }
.a1 { anchor-name: --a1; margin: 100px 0 0 100px; width: 100px; height: 100px }
.a2 { anchor-name: --a2; margin: 100px 0 0 500px; width: 100px; height: 100px }
.t { position: absolute; left: anchor(--a1 right); top: anchor(--a1 bottom);
  right: anchor(--a2 left); bottom: anchor(--a2 top) }`
	for _, mode := range []string{
		"horizontal-tb; direction: ltr",
		"horizontal-tb; direction: rtl",
		"vertical-lr; direction: ltr",
		"vertical-lr; direction: rtl",
		"vertical-rl; direction: ltr",
		"vertical-rl; direction: rtl",
	} {
		target := html.Div(ui.Class("t"), css.Style("writing-mode: "+mode))
		container := html.Div(ui.Class("c"),
			html.Div(ui.Class("a1")),
			html.Div(ui.Class("a2")),
			target)
		d := usual.Document(css.Stylesheet(fstest.MapFS{"page.css": {Data: []byte(page)}}, "page.css"))
		d.Body().Append(container)

		d.Layout(geom.V2(800, 600))

		assert.Equal(t, geom.Rect{X: 200, Y: 200, W: 300, H: 100}, d.BorderBox(target), mode)
	}
}
