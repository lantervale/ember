package ui_test

import (
	"testing"
	"time"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// onDemand is a Document shown in a window that draws on demand, and
// what it asked of the window after each frame.
type onDemand struct {
	win *platform.Window
	doc *ui.Document
	w   *world.World
}

func newOnDemand(t *testing.T, opts []ui.DocumentOption, nodes ...*ui.Node) *onDemand {
	t.Helper()
	o := &onDemand{
		win: platform.NewWindow(platform.Size(320, 200), platform.FramesOnDemand()),
		doc: usual.Document(opts...),
	}
	o.doc.Body().Append(nodes...)
	o.win.Add(o.doc)
	o.w = ember.New().AddEntities(o.win)
	o.w.RunFrames(2)
	o.win.TakeFrameRequest()

	return o
}

// frame runs one frame and reports what the Document asked of the
// window in it.
func (o *onDemand) frame() (bool, time.Time) {
	o.w.RunFrames(1)

	return o.win.TakeFrameRequest()
}

func TestAStillPageAsksForNoFrame(t *testing.T) {
	o := newOnDemand(t, nil, html.P(ui.Text("Nothing moves here.")))

	now, at := o.frame()

	assert.False(t, now)
	assert.True(t, at.IsZero())
}

func TestARunningTransitionAsksForTheNextFrame(t *testing.T) {
	card := html.Div(ui.Class("card"))
	sheet := css.CSS(".card { width: 10px; transition: width 1s linear } .card.wide { width: 110px }")
	o := newOnDemand(t, []ui.DocumentOption{sheet}, card)

	card.AddClass("wide")
	now, _ := o.frame()

	assert.True(t, now, "the transition moves in the next frame too")

	o.doc.SeekTransition(card, "width", 1)
	o.frame()
	now, _ = o.frame()

	assert.False(t, now, "over, nothing moves")
}

func TestAFocusedFieldAsksForItsNextBlink(t *testing.T) {
	field := html.Input(ui.Attr("type", "text"))
	o := newOnDemand(t, nil, field)

	o.doc.Focus(field)
	before := time.Now()
	now, at := o.frame()

	assert.False(t, now, "the caret stands still until its next blink")
	require.False(t, at.IsZero())
	assert.Less(t, at.Sub(before), 501*time.Millisecond, "the next half second")
	assert.Positive(t, at.Sub(before))
}

func TestACanvasInvalidatedAsksForAFrame(t *testing.T) {
	canvas := html.Canvas(func(*twod.Canvas) {})
	o := newOnDemand(t, nil, canvas)

	o.doc.Invalidate(canvas)
	now, _ := o.win.TakeFrameRequest()

	assert.True(t, now, "asked as soon as it is invalidated")
}

func TestAWheelGestureAsksForFramesUntilItSettles(t *testing.T) {
	list := html.Div(css.Style("overflow: auto; width: 200px; height: 100px"), html.Div(css.Style("height: 1000px")))
	o := newOnDemand(t, nil, list)
	in := o.win.Input()
	in.SetMouse(list.Box().Center())
	o.frame()

	in.AddPreciseWheel(geom.V2(0, 10))
	now, _ := o.frame()

	assert.True(t, now, "the gesture settles over the frames after it")

	asked := false
	for range 4 {
		now, _ = o.frame()
		asked = asked || now
	}

	assert.True(t, asked)
	now, _ = o.frame()
	now2, _ := o.frame()

	assert.False(t, now || now2, "settled")
}

func TestAScrolledPageWithItsBarsAsksForNoFrame(t *testing.T) {
	o := newOnDemand(t, nil, html.Div(css.Style("height: 2000px")))
	o.doc.SetScroll(o.doc.HTML(), geom.V2(0, 300))
	o.frame()

	now, at := o.frame()

	assert.False(t, now, "the bars over a placed replay move only with the scroll")
	assert.True(t, at.IsZero())
}
