package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
)

// TestTheTreeIsMarkedWithNoTopLayerWhileNothingIsInIt has paint walk the
// tree for the top layer only while a modal dialog or a popover is open.
func TestTheTreeIsMarkedWithNoTopLayerWhileNothingIsInIt(t *testing.T) {
	d := NewDocument()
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
