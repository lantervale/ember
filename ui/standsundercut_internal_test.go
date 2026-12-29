package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/internal/kept"
)

// standing is a page with a box of the class cut round one that stands while the page scrolls,
// and how many of six scrolls of it were painted.
func standing(t *testing.T, cut, stands string) int {
	t.Helper()
	t.Cleanup(kept.Set(kept.Check, func(what string) { t.Error("a kept frame is not a whole one: " + what) }))
	d := usualDocument(ScrollingViewport(), sheetText(`
		body { margin: 0; }
		p { margin: 0; height: 30px; }
		.end { height: 900px; }
		.cut { `+cut+` }
		.stands { `+stands+` }
	`))
	link := func() *Node { return A(Text("a link")) }
	d.Body().Append(
		P(Text("above")),
		Div(Class("cut"), Div(Class("stands"), link()), P(link()), P(link()), P(link()), P(link())),
		Div(Class("end")),
	)
	win := platform.NewWindow(platform.Size(300, 260))
	win.Add(d)
	w := ember.New().AddEntities(win)
	win.Input().SetMouse(geom.V2(290, 250))
	w.RunFrames(3)

	before := repaintsIn(w)
	for _, y := range []float32{12, 36, 48, 80, 114, 20} {
		ScrollTo(d, d.HTML(), geom.V2(0, y))
		w.RunFrames(2)
	}

	return repaintsIn(w) - before
}

// TestAClipThatScrollsAwayCutsWhatStandsUnderIt scrolls the clip round a fixed or a sticky box
// over it: each frame is cut where the clip is now, not where it was.
func TestAClipThatScrollsAwayCutsWhatStandsUnderIt(t *testing.T) {
	cuts := map[string]string{
		"a round clip-path": "clip-path: inset(3px round 9px);",
		"a clip-path":       "clip-path: inset(3px);",
		"overflow: clip":    "overflow: clip; height: 90px;",
	}
	for name, cut := range cuts {
		t.Run(name+", fixed", func(t *testing.T) {
			standing(t, cut, "position: fixed; top: 80px; left: 20px; width: 200px;")
		})
		t.Run(name+", sticky", func(t *testing.T) {
			standing(t, cut, "position: sticky; top: 10px;")
		})
	}
}

// TestAStickyBoxUnderAClipAcrossIsStillMoved has the clip most pages put round a sticky header:
// it cuts across alone, so a scroll down moves nothing over the box, and paints nothing.
func TestAStickyBoxUnderAClipAcrossIsStillMoved(t *testing.T) {
	assert.Zero(t, standing(t, "overflow-x: clip;", "position: sticky; top: 0;"))
}
