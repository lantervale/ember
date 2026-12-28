package ui

import (
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/internal/kept"
)

// TestAPageWithBothBarsReachesAWholeWindowAhead scrolls a page that has a bar at its bottom
// by up to the window's height at once: the frame placed is drawn down to the window's edge,
// under the bar too, which a page may style to let it through.
func TestAPageWithBothBarsReachesAWholeWindowAhead(t *testing.T) {
	const width, height = 300, 260
	for _, by := range []geom.Vec2{{Y: 240}, {Y: 249}, {Y: height}, {X: 290}, {X: width}, {X: 290, Y: 250}} {
		t.Cleanup(kept.Set(kept.Check, func(string) { t.Errorf("after a scroll by %v the frame is not a whole one", by) }))
		d := usualDocument(ScrollingViewport(), sheetText(`
			body { margin: 0; }
			.wide { width: 2000px; height: 3000px; background: red; }
		`))
		d.Body().Append(Div(Class("wide")))
		win := platform.NewWindow(platform.Size(width, height))
		win.Add(d)
		w := ember.New().AddEntities(win)
		w.RunFrames(3)

		ScrollTo(d, d.HTML(), by)
		w.RunFrames(2)
	}
}
