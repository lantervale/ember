package ui

import (
	"fmt"
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/internal/kept"
	"github.com/lantervale/ember/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// zoomedTallPage is tallPageStyled at zoom, its glyphs on the window's
// grid of a fraction of a point each.
func zoomedTallPage(t *testing.T, zoom float32, sheet string) (*Document, *world.World) {
	t.Helper()
	page := `body { margin: 0 } p { margin: 0; height: 30px } ` + sheet
	doc := usualDocument(ScrollingViewport(), Zoom(zoom), sheetText(page))
	for i := range 100 {
		doc.Body().Append(P(Text(fmt.Sprintf("row %d of the page", i))))
	}
	win := platform.NewWindow(platform.Size(300, 200))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	win.Input().SetMouse(geom.V2(290, 190))
	w.RunFrames(3)

	return doc, w
}

func TestTheCheckHoldsAPlacedFrameWhoseGlyphsLieOffThePixelGrid(t *testing.T) {
	for _, zoom := range []float32{0.75, 1.25, 1.5} {
		t.Run(fmt.Sprintf("zoom %v", zoom), func(t *testing.T) {
			checked(t)
			doc, w := zoomedTallPage(t, zoom, ``)
			held := kept.Held()

			doc.setScroll(doc.scroller(doc.HTML()), geom.V2(0, 37))
			w.RunFrames(2)

			require.True(t, doc.replay.replayedLast, "the scroll places the chunk")
			assert.Greater(t, kept.Held(), held, "and the check held the placed frame to a whole paint")
		})
	}
}
