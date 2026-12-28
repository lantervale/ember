package ui_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// TestAPopoverClosingWithAnOverlayTransitionStaysInTheTopLayer hides a
// popover whose overlay transitions out over a minute, step-end, over
// another still open: it stays in the top layer, over the other, until
// the transition ends, as Chrome.
func TestAPopoverClosingWithAnOverlayTransitionStaysInTheTopLayer(t *testing.T) {
	const page = `.p { display: block; border: none; width: 100vw; height: 100vh }
.late.fading { transition: overlay 60s step-end; transition-behavior: allow-discrete }`
	under := html.Div(ui.Class("p"), ui.Attr("popover", "manual"))
	late := html.Div(ui.Class("p", "late"), ui.Attr("popover", "manual"))
	sheet := css.Stylesheet(fstest.MapFS{"page.css": {Data: []byte(page)}}, "page.css")
	l := liveDocWith(t, []ui.DocumentOption{sheet}, under, late)
	l.doc.ShowPopover(under, nil)
	l.doc.ShowPopover(late, nil)
	l.frames(2)
	late.AddClass("fading")
	l.frames(1)

	l.doc.HidePopover(late)
	l.frames(3)

	overlay, _ := css.ComputedValue(l.doc, late, "overlay")
	assert.Equal(t, "auto", overlay, "the overlay still moving out")
	assert.Same(t, late, l.doc.ElementAt(geom.V2(320, 180)), "on top while it moves out")
}
