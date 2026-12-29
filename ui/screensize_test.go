package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

func TestThePageAndItsIframesAnswerTheDeviceAsTheScreen(t *testing.T) {
	sheet := css.CSS(`
		p { margin: 0; height: 1px }
		iframe { width: 200px; height: 80px }
		@media (device-width: 1440px) and (device-height: 900px) { p { height: 2px } }
		@media (device-aspect-ratio: 16/9) { p { height: 3px } }
	`)
	framed, line := html.P(), html.P()
	inner := usual.Document(sheet)
	inner.Body().Append(framed)
	outer := usual.Document(sheet)
	outer.Body().Append(line, html.Iframe(inner))
	win := platform.NewWindow(platform.Size(800, 500))
	win.Add(outer)
	w := ember.New().AddEntities(win)
	heights := func() [2]float32 {
		w.RunFrames(3)

		return [2]float32{dom.BorderBoxOf(line).H, dom.BorderBoxOf(framed).H}
	}
	assert.Equal(t, [2]float32{1, 1}, heights(), "no screen known: the window's 800 by 500")

	win.SyncScreenSize(geom.V2(1440, 900))
	assert.Equal(t, [2]float32{2, 2}, heights())

	win.SyncScreenSize(geom.V2(1920, 1080))
	assert.Equal(t, [2]float32{3, 3}, heights(), "moved to another screen")
}

func TestAnotherScreenRestylesOnlyWhatAsksForIt(t *testing.T) {
	restyled := func(sheet string) int {
		doc := usual.Document(css.CSS(sheet))
		doc.Body().Append(html.P(ui.Class("asking")))
		for range 50 {
			doc.Body().Append(html.P())
		}
		win := platform.NewWindow(platform.Size(800, 500))
		win.Add(doc)
		w := ember.New().AddEntities(win)
		win.SyncScreenSize(geom.V2(1440, 900))
		w.RunFrames(3)

		win.SyncScreenSize(geom.V2(1920, 1080))
		w.RunFrames(1)

		assert.Empty(t, doc.Costs().WholeRestyles)

		return doc.Costs().Restyled
	}

	assert.Zero(t, restyled(`.asking { color: red }`))
	few := restyled(`@media (device-width: 1920px) { .asking { color: red } }`)
	assert.Positive(t, few)
	assert.Less(t, few, 5, "none of the fifty others")
}
