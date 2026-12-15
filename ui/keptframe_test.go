package ui_test

import (
	"testing"

	"github.com/lantervale/ember/ui"
	"github.com/stretchr/testify/assert"
)

func TestAStillDocumentKeepsItsWindowsFrame(t *testing.T) {
	o := newOnDemand(t, nil, ui.P(ui.Text("Still.")))

	o.frame()

	assert.True(t, o.win.FrameKept(), "the Document replayed its recording whole")

	o.doc.Body().Append(ui.P(ui.Text("New.")))
	o.frame()

	assert.False(t, o.win.FrameKept(), "a changed Document paints")

	o.frame()

	assert.True(t, o.win.FrameKept())
}

func TestAFocusedFieldPaintsItsCaretLive(t *testing.T) {
	field := ui.Input(ui.Attr("type", "text"))
	o := newOnDemand(t, nil, field)
	o.doc.Focus(field)
	o.frame()

	o.frame()

	assert.False(t, o.win.FrameKept(), "the caret is drawn live over the replay")
}
