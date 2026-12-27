package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

func TestAPageKeepsOutOfWhatThePhoneCovers(t *testing.T) {
	win := platform.NewWindow(platform.Size(400, 800))
	win.SyncSafeArea(platform.SafeArea{Left: 1, Top: 59, Right: 2, Bottom: 34})
	doc := usual.Document(css.CSS(`
		body {
			margin: 0;
		}

		#page {
			height: 100px;
			margin: env(safe-area-inset-top, 9px) env(safe-area-inset-right, 9px)
				env(safe-area-inset-bottom, 9px) env(safe-area-inset-left, 9px);
		}
	`))
	page := html.Div(ui.ID("page"))
	doc.Body().Append(page)
	win.Add(doc)
	w := ember.New().AddEntities(win)

	w.RunFrames(2)
	assert.Equal(t, geom.Rect{X: 1, Y: 59, W: 397, H: 100}, page.Box())

	win.SyncSafeArea(platform.SafeArea{Left: 59, Right: 59, Bottom: 21})
	w.RunFrames(2)
	assert.Equal(t, geom.Rect{X: 59, W: 282, H: 100}, page.Box(), "the phone turned on its side")

	doc.SetZoom(2)
	w.RunFrames(2)
	assert.InDelta(t, 29.5, page.Box().X, 0.01, "in the page's points")
}
