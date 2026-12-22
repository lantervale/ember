package ui

import (
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/internal/kept"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// checked runs the test with every replayed frame held to a whole paint.
func checked(t *testing.T) {
	t.Helper()
	t.Cleanup(kept.Set(kept.Check, func(what string) { t.Error(what) }))
}

func TestAReplayedFrameIsAWholePaintsDrawing(t *testing.T) {
	checked(t)
	page := []*Node{
		H1(Text("Kept")),
		P(Text("A paragraph with "), A(Attr("href", "#"), Text("a link")), Text(" in it.")),
		Div(Style("width: 80px; height: 40px; border: 2px solid #c33; border-radius: 6px; background: #eee")),
		Button(Text("Save")),
	}
	d, _, frames := quietDoc(t, geom.V2(290, 190), page...)

	frames(3)

	assert.True(t, d.replay.replayedLast)
}

func TestAReplayedFrameWithACaretIsAWholePaintsDrawing(t *testing.T) {
	checked(t)
	field := Input(Attr("value", "Heron"))
	d, _, frames := quietDoc(t, geom.V2(290, 190), P(Text("Name")), field)
	d.Focus(field)
	frames(2)
	require.True(t, d.replay.replayedLast, "a caret blinks over a replay")

	frames(3)
}

func TestAReplayedFrameIsDrawnByReference(t *testing.T) {
	d := NewDocument()
	d.Body().Append(P(Text("Kept")))
	win := platform.NewWindow(platform.Size(300, 200))
	win.Add(d)
	w := ember.New().AddEntities(win)
	w.RunFrames(4)

	front := draw.FrontFor(w, win)

	require.True(t, d.replay.replayedLast)
	assert.Len(t, front.Refs, 1, "the frame refers to the recording")
	assert.Empty(t, front.Vertices, "and copies nothing of it")
}

func TestKeptOffPaintsEveryFrameWhole(t *testing.T) {
	t.Cleanup(kept.Set(kept.Off, nil))
	d := NewDocument()
	d.Body().Append(P(Text("Whole")))
	win := platform.NewWindow(platform.Size(300, 200))
	win.Add(d)
	w := ember.New().AddEntities(win)

	w.RunFrames(4)

	assert.False(t, d.replay.replayedLast)
	counted := 0
	for _, c := range w.Stats().Counted() {
		if c.Name == repaintKeptOff {
			counted = c.N
		}
	}
	assert.Positive(t, counted)
}

// unchecked skips the test under EMBER_UI_KEPT=check: a whole paint held
// against each replay allocates and draws what the test counts.
func unchecked(t *testing.T) {
	t.Helper()
	if kept.Now() == kept.Check {
		t.Skip("a check paints every replayed frame whole")
	}
}

func TestAReplayedFrameWithAnIframeIsAWholePaintsDrawing(t *testing.T) {
	checked(t)
	outer, child, _, w := coveredFrame(t, "")
	require.True(t, outer.replay.inPlace, "the box covers the frame")

	w.RunFrames(4)

	assert.True(t, outer.replay.replayedLast)
	assert.True(t, child.replay.replayedLast, "the frame's Document replays under the check too")
}

func TestAReplayedFrameWithAPictureIsAWholePaintsDrawing(t *testing.T) {
	checked(t)
	outer, _, win, w := coveredFrame(t, "body { opacity: .7; }")
	passes := len(draw.PassesFor(w, win))

	w.RunFrames(4)

	assert.True(t, outer.replay.replayedLast)
	assert.Len(t, draw.PassesFor(w, win), passes, "the check's whole paint leaves no picture behind")
}
