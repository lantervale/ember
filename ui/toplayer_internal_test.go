package ui

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
)

// TestTheTreeIsMarkedWithNoTopLayerWhileNothingIsInIt has paint walk the
// tree for the top layer only while a modal dialog or a popover is open.
func TestTheTreeIsMarkedWithNoTopLayerWhileNothingIsInIt(t *testing.T) {
	d := usualDocument()
	dialog := Dialog(Text("dialog"))
	pop := Div(Attr("popover", ""), Text("popover"))
	d.Body().Append(dialog, pop)
	size := geom.V2(400, 300)
	d.Layout(size)
	assert.True(t, d.inked().NoTopLayer, "nothing open")

	d.ShowModal(dialog)
	d.Layout(size)
	assert.False(t, d.inked().NoTopLayer, "a modal dialog")

	d.Close(dialog, "")
	d.Layout(size)
	assert.True(t, d.inked().NoTopLayer, "closed")

	d.ShowPopover(pop, nil)
	d.Layout(size)
	assert.False(t, d.inked().NoTopLayer, "a popover")
}

// TestAPopoverRemovedAsItLeavesTheTopLayerLetsTheTreeGo removes a popover
// while its overlay transition holds it in the top layer: the tree is
// marked with no top layer again, the popover out of the Document.
func TestAPopoverRemovedAsItLeavesTheTopLayerLetsTheTreeGo(t *testing.T) {
	const page = `.p { display: block; width: 100px; height: 100px }
.p.fading { transition: overlay 60s step-end; transition-behavior: allow-discrete }`
	pop := Div(Class("p", "fading"), Attr("popover", "manual"))
	d := usualDocument(sheetFile(fstest.MapFS{"page.css": {Data: []byte(page)}}, "page.css"))
	d.Body().Append(pop)
	size := geom.V2(400, 300)
	d.Layout(size)
	d.ShowPopover(pop, nil)
	d.Layout(size)
	d.HidePopover(pop)
	d.Layout(size)
	assert.False(t, d.inked().NoTopLayer, "held in the top layer by its transition")

	d.Body().Remove(pop)
	d.Layout(size)

	assert.True(t, d.inked().NoTopLayer, "removed, it holds nothing")
}
