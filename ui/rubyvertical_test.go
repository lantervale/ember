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

// In vertical text an annotation over its base is on its right, and one under it on its left,
// whichever way the lines follow each other.
func TestAnAnnotationInVerticalTextIsOnTheRightOfItsBase(t *testing.T) {
	t.Parallel()

	for _, mode := range []string{"vertical-rl", "vertical-lr"} {
		over, base := vertically(mode, "over")
		assert.InDelta(t, base+30, over, 1, "%s, over", mode)

		under, base := vertically(mode, "under")
		assert.InDelta(t, base-30, under, 1, "%s, under", mode)
	}
}

// vertically is the middle of an annotation of 20px on a base of 40px, and of that base.
func vertically(mode, position string) (float32, float32) {
	doc := usual.Document(css.CSS(`body { font: 40px Go; } rt { font-size: 20px; }`))
	base := html.Span(ui.Text("X"))
	annotation := html.Rt(ui.Text("abc"))
	doc.Body().Append(html.Div(
		css.Style("writing-mode: "+mode+"; ruby-position: "+position),
		html.Ruby(base, annotation),
	))
	doc.Layout(geom.V2(500, 400))
	middle := func(n *ui.Node) float32 {
		box := doc.BorderBox(n)

		return box.X + box.W/2
	}

	return middle(annotation), middle(base)
}
