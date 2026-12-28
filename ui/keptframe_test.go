package ui_test

import (
	"fmt"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui"
	"github.com/stretchr/testify/assert"
)

func TestAStillDocumentKeepsItsWindowsFrame(t *testing.T) {
	o := newOnDemand(t, nil, html.P(ui.Text("Still.")))

	o.frame()

	assert.True(t, o.win.FrameKept(), "the Document replayed its recording whole")

	o.doc.Body().Append(html.P(ui.Text("New.")))
	o.frame()

	assert.False(t, o.win.FrameKept(), "a changed Document paints")

	o.frame()

	assert.True(t, o.win.FrameKept())
}

func TestAFocusedFieldPaintsItsCaretLive(t *testing.T) {
	field := html.Input(ui.Attr("type", "text"))
	o := newOnDemand(t, nil, field)
	o.doc.Focus(field)
	o.frame()

	o.frame()

	assert.False(t, o.win.FrameKept(), "the caret is drawn live over the replay")
}

func TestAStillPageInAnIframeKeepsTheWindowsFrame(t *testing.T) {
	page := usual.Document()
	page.Body().Append(html.P(ui.Text("A still page.")))
	o := newOnDemand(t, nil, html.Iframe(page, ui.Attr("width", "300"), ui.Attr("height", "100")))

	now, _ := o.frame()

	assert.True(t, o.win.FrameKept(), "the iframe's Document replayed whole, and so did the one round it")
	assert.False(t, now, "nothing asks for a frame")

	page.Body().Append(html.P(ui.Text("News.")))
	o.frame()

	assert.False(t, o.win.FrameKept(), "the page painted")
}

func TestAnAnimationInAnIframeAsksForTheFrames(t *testing.T) {
	page := usual.Document(css.CSS(".card { width: 10px; transition: width 1s linear } .card.wide { width: 110px }"))
	card := html.Div(ui.Class("card"))
	page.Body().Append(card)
	o := newOnDemand(t, nil, html.Iframe(page, ui.Attr("width", "300"), ui.Attr("height", "100")))
	o.frame()

	card.AddClass("wide")
	now, _ := o.frame()

	assert.True(t, now, "the Document in the iframe asks for its transition's frames")
	assert.False(t, o.win.FrameKept())
}

func TestAScrollingPageAtRestKeepsItsWindowsFrame(t *testing.T) {
	rows := make([]*ui.Node, 0, 40)
	for i := range 40 {
		rows = append(rows, html.P(ui.Text(fmt.Sprintf("Row %d", i))))
	}
	o := newOnDemand(t, []ui.DocumentOption{ui.ScrollingViewport()}, rows...)

	o.frame()

	assert.True(t, o.win.FrameKept(), "its scrollbars are a gap of the frame, drawn again unchanged")

	o.doc.SetScroll(o.doc.HTML(), geom.V2(0, 30))
	o.frame()

	assert.False(t, o.win.FrameKept(), "a scroll moves the page")

	o.frame()

	assert.True(t, o.win.FrameKept())
}

func TestAnInvalidatedCanvasShowsItsNewPicture(t *testing.T) {
	canvas := html.Canvas(func(*twod.Canvas) {})
	o := newOnDemand(t, nil, canvas)
	o.frame()
	assert.True(t, o.win.FrameKept(), "a canvas at rest changes nothing")

	o.doc.Invalidate(canvas)
	o.frame()

	assert.False(t, o.win.FrameKept(), "drawn anew in its gap, the window presents it")

	o.frame()

	assert.True(t, o.win.FrameKept())
}
