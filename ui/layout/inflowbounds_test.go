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

// TestAScrollerHoldsOpenWhereTheFlowPutItsChildren checks that a child,
// of no width and moved out of reach by position: relative, still holds
// the scroller's scrollable overflow open where the flow put it, with its
// end margin and the scroller's end padding past it, as Chrome does: 10
// wide for the paddings round no width.
func TestAScrollerHoldsOpenWhereTheFlowPutItsChildren(t *testing.T) {
	const page = `body { margin: 0 }
.sc { display: block; width: 100px; height: 100px; overflow: scroll; padding: 10px 5px; line-height: 0 }
.sc > div { position: relative }`
	for _, c := range []struct {
		style string
		want  geom.Vec2
	}{
		{"width: 0; height: 200px; margin-bottom: 50px; top: -1000px", geom.V2(10, 270)},
		{"width: 0; height: 200px; margin-bottom: 50px", geom.V2(10, 270)},
		{"width: 0; height: 50px", geom.V2(10, 70)},
	} {
		sc := html.Div(ui.Class("sc"), html.Div(css.Style(c.style)))
		d := usual.Document(ui.BrowserSheets(), ui.OverlayScrollbars(),
			css.Stylesheet(fstest.MapFS{"page.css": {Data: []byte(page)}}, "page.css"))
		d.Body().Append(sc)

		d.Layout(geom.V2(800, 600))

		boxes, _ := d.BoxesOf(sc)
		assert.Equal(t, c.want, boxes.Scrollable, c.style)
	}
}
