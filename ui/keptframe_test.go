package ui_test

import (
	"testing"

	"github.com/lantervale/ember/twod"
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

func TestAStillPageInAnIframeKeepsTheWindowsFrame(t *testing.T) {
	page := ui.NewDocument()
	page.Body().Append(ui.P(ui.Text("A still page.")))
	o := newOnDemand(t, nil, ui.Iframe(page, ui.Attr("width", "300"), ui.Attr("height", "100")))

	now, _ := o.frame()

	assert.True(t, o.win.FrameKept(), "the iframe's Document replayed whole, and so did the one round it")
	assert.False(t, now, "nothing asks for a frame")

	page.Body().Append(ui.P(ui.Text("News.")))
	o.frame()

	assert.False(t, o.win.FrameKept(), "the page painted")
}

func TestAnAnimationInAnIframeAsksForTheFrames(t *testing.T) {
	page := ui.NewDocument(ui.CSS(".card { width: 10px; transition: width 1s linear } .card.wide { width: 110px }"))
	card := ui.Div(ui.Class("card"))
	page.Body().Append(card)
	o := newOnDemand(t, nil, ui.Iframe(page, ui.Attr("width", "300"), ui.Attr("height", "100")))
	o.frame()

	card.AddClass("wide")
	now, _ := o.frame()

	assert.True(t, now, "the Document in the iframe asks for its transition's frames")
	assert.False(t, o.win.FrameKept())
}

func TestAnInvalidatedCanvasShowsItsNewPicture(t *testing.T) {
	canvas := ui.Canvas(func(*twod.Canvas) {})
	o := newOnDemand(t, nil, canvas)
	o.frame()
	assert.True(t, o.win.FrameKept(), "a canvas at rest changes nothing")

	o.doc.Invalidate(canvas)
	o.frame()

	assert.False(t, o.win.FrameKept(), "drawn anew, the window presents it")

	o.frame()

	assert.True(t, o.win.FrameKept())
}
