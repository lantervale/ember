package ui_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
)

// costedPage is a Document of a few hundred styled lines in a window.
func costedPage() (*world.World, *ui.Document) {
	win := platform.NewWindow(platform.Size(400, 300))
	doc := ui.NewDocument()
	for i := range 300 {
		line := ui.P(ui.Style("color: rgb(10, 20, 30); padding: 2px"), ui.Text(fmt.Sprint("line ", i)))
		doc.Body().Append(line)
	}
	win.Add(doc)
	w := ember.New().AddEntities(win)
	return w, doc
}

func TestAFirstFrameCostsStyleLayoutAndPaint(t *testing.T) {
	w, doc := costedPage()
	w.RunFrames(1)
	costs := doc.Costs()
	assert.Positive(t, costs.Style)
	assert.Positive(t, costs.Layout)
	assert.Positive(t, costs.Paint)
}

func TestTheCostsAreThoseOfTheLastFrameAlone(t *testing.T) {
	w, doc := costedPage()
	w.RunFrames(1)
	first := doc.Costs()
	w.RunFrames(3)
	still := doc.Costs()
	assert.Less(t, still.Style, first.Style, "a frame where nothing changed styles nothing again")
	assert.Less(t, still.Layout, first.Layout, "and lays nothing out again")
}
