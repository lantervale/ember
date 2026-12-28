package ui

import (
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui/internal/cull"
	"github.com/lantervale/ember/ui/style"
	"github.com/lantervale/ember/world"
	"github.com/stretchr/testify/assert"
)

const pulse = `
@keyframes pulse {
	from { transform: scale(0); opacity: 0; }
	to { transform: scale(1); opacity: .6; }
}
@keyframes tint {
	from { background-color: #36c; }
	to { background-color: #c63; }
}
p { margin: 4px; }
.dot {
	position: absolute;
	left: 40px;
	top: 30px;
	width: 36px;
	height: 36px;
	border-radius: 50%;
	background-color: #36c;
	animation: pulse 1s linear infinite;
}
`

const (
	// generated pulses the dot's ::before rather than the dot.
	generated = `
.dot {
	animation: none;
}
.dot::before {
	content: '';
	position: absolute;
	width: 36px;
	height: 36px;
	background-color: #36c;
	animation: pulse 1s linear infinite;
}
`
	// over lays a box over the dot.
	over = `
.over {
	position: absolute;
	left: 50px;
	top: 40px;
	width: 20px;
	height: 20px;
	background-color: red;
}
`
)

// pulsing is a page with a dot pulsing between two paragraphs, a box
// .over after it, its style css added, run until the pulse runs.
func pulsing(t testing.TB, css string) (*Document, *platform.Window, *world.World) {
	t.Helper()
	doc := usualDocument(sheetText(pulse + css))
	doc.Body().Append(
		P(Text("before")),
		Div(Class("dot")),
		Div(Class("over")),
		P(Text("after")),
	)
	win := platform.NewWindow(platform.Size(400, 300))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	win.Input().SetMouse(geom.V2(390, 290))
	w.RunFrames(6)
	return doc, win, w
}

func TestAPageWhoseOneElementPulsesReplaysRoundIt(t *testing.T) {
	for name, css := range map[string]string{
		"an element":          "",
		"in a faded page":     "body { opacity: .7; }",
		"a generated content": generated,
	} {
		t.Run(name, func(t *testing.T) {
			_, _, w := pulsing(t, css)
			repaints := repaintsIn(w)
			round := replaysRound(w)

			w.RunFrames(10)

			assert.Equal(t, repaints, repaintsIn(w), "no frame repaints the page")
			assert.Equal(t, 10, replaysRound(w)-round, "each replays round the dot")
		})
	}
}

func TestAPulseThatCanNotBeDrawnApartIsDrawnAgainInItsContextsChunk(t *testing.T) {
	_, _, w := pulsing(t, "body { filter: blur(1px); }")
	repaints, rebuilt := repaintsIn(w), rebuiltIn(w)

	w.RunFrames(10)

	assert.Equal(t, 0, repaintsIn(w)-repaints, "no whole paint")
	assert.Equal(t, 10, rebuiltIn(w)-rebuilt, "the filtered body's chunk drawn again each frame")
}

func TestAPulseInNoContextButThePageRepaints(t *testing.T) {
	_, _, w := pulsing(t, ".dot { position: static; animation: tint 1s linear infinite; }")
	repaints := repaintsIn(w)

	w.RunFrames(10)

	assert.Equal(t, 10, repaintsIn(w)-repaints)
}

func TestAPulseReplayedShowsWhatAWholePaintWould(t *testing.T) {
	for name, css := range map[string]string{
		"an element":             "",
		"under a box":            over,
		"a generated content":    generated,
		"in a faded page":        "body { opacity: .7; }",
		"in a filtered page":     "body { filter: blur(1px); }",
		"of no stack of its own": ".dot { position: static; animation: tint 1s linear infinite; }",
	} {
		t.Run(name, func(t *testing.T) {
			_, win, w := pulsing(t, css)
			whole, wholeWin, wholeWorld := pulsing(t, css)
			for range 10 {
				w.RunFrames(1)
				whole.replay.repaint = true
				wholeWorld.RunFrames(1)

				assert.Equal(t, drawing(wholeWorld, wholeWin), drawing(w, win))
			}
		})
	}
}

// fading is a page whose square a script animates from opacity 0.8 to 0
// over a second, as element.animate() does, its animation sought to each
// frame's time for frames frames, then paused at half a second.
func fading(t testing.TB) (*platform.Window, *world.World) {
	t.Helper()
	doc := usualDocument(sheetText(`.sq { width: 50px; height: 50px; background-color: green; }`))
	sq := Div(Class("sq"))
	doc.Body().Append(P(Text("before")), sq)
	win := platform.NewWindow(platform.Size(400, 300))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	win.Input().SetMouse(geom.V2(390, 290))
	w.RunFrames(2)
	frames := []style.Keyframe{
		style.Frame(0, style.Opacity(0.8)),
		style.Frame(1, style.Opacity(0)),
	}
	anim := doc.Animate(sq, frames, style.Timing{Duration: 1, Iterations: 1})
	for i := range 4 {
		anim.Seek(float64(i)/60, true)
		w.RunFrames(1)
	}
	anim.Seek(0.5, true)
	return win, w
}

// TestAScriptAnimationPausedAndSoughtShowsWhereItWasSought pauses a
// script's animation and puts it at half its time: the frames after show
// it there, as a whole paint does, not where it was last drawn moving.
func TestAScriptAnimationPausedAndSoughtShowsWhereItWasSought(t *testing.T) {
	win, w := fading(t)
	wholeWin, wholeWorld := fading(t)
	whole, ok := wholeWin.Children()[0].(*Document)
	if !ok {
		t.Fatal("the window's first child is no Document")
	}
	for range 4 {
		w.RunFrames(1)
		whole.replay.repaint = true
		wholeWorld.RunFrames(1)

		assert.Equal(t, drawing(wholeWorld, wholeWin), drawing(w, win))
	}
}

func TestAFrameWorksOutTheInkOfWhatMovesAlone(t *testing.T) {
	defer cull.Set(cull.On, nil)() // a check would walk the box left unread
	doc, _, w := pulsing(t, "")
	unread := geom.Rect{X: -7, Y: -7, W: 7, H: 7}
	still := doc.tree.Of[doc.Body().Children()[0]]
	dot := doc.tree.Of[doc.Body().Children()[1]]
	still.Ink, dot.Ink = unread, unread

	w.Tick(1.0 / 60)

	assert.NotEqual(t, unread, dot.Ink, "the dot pulses")
	assert.Equal(t, unread, still.Ink, "the paragraph does not")
}

func TestTheInkOfWhatMovesIsTheWholeWalks(t *testing.T) {
	defer cull.Set(cull.Check, func(what string) { t.Error(what) })()
	for name, css := range map[string]string{
		"a transform and an opacity": "",
		"a ::before":                 generated,
		"a shadow, once": `
@keyframes glow {
	from { box-shadow: none; }
	to { box-shadow: 0 90px 4px 8px blue; }
}
.dot {
	animation: glow .3s linear 1;
}
`,
		"a filter in a page that mixes": `
@keyframes blur {
	from { filter: none; }
	to { filter: blur(9px); }
}
.dot {
	animation: blur .3s linear 1;
}
.dot::before {
	content: 'x';
	mix-blend-mode: multiply;
}
`,
		"a colour what it holds inherits": `
@keyframes ink {
	from { color: red; }
	to { color: blue; }
}
.dot {
	animation: ink .3s linear 1;
}
.dot::before {
	content: 'x';
}
`,
	} {
		t.Run(name, func(t *testing.T) {
			_, _, w := pulsing(t, css)
			for range 40 {
				w.Tick(1.0 / 60)
			}
		})
	}
}
