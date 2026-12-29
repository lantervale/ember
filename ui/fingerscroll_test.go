package ui_test

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
)

// slop is how far a finger goes before it scrolls.
const slop = 10

// touched is a window touched by one finger, the pointer following it as on a phone.
type touched struct {
	in *input.State
	w  *world.World
	at geom.Vec2
}

func (f *touched) down(at geom.Vec2) {
	f.at = at
	f.in.AddTouch(1, input.Touchscreen, at)
	f.in.SetMouse(at)
	f.in.SetMouseButton(input.MouseLeft, true)
	f.w.RunFrames(1)
}

// move moves the finger by by in each of frames frames.
func (f *touched) move(by geom.Vec2, frames int) {
	for range frames {
		f.at = f.at.Add(by)
		f.in.MoveTouch(1, f.at)
		f.in.SetMouse(f.at)
		f.w.RunFrames(1)
	}
}

func (f *touched) up() {
	f.in.EndTouch(1)
	f.in.SetMouseButton(input.MouseLeft, false)
	f.w.RunFrames(1)
}

func (f *touched) tap(at geom.Vec2) {
	f.down(at)
	f.up()
	f.w.RunFrames(1)
}

func (s *scroller) finger() *touched { return &touched{in: s.in, w: s.w} }

func TestAFingerScrollsWhatIsUnderIt(t *testing.T) {
	s := newScroller(t)
	clicks := 0
	ui.OnClick(func() { clicks++ }).Apply(s.items[1])
	finger := s.finger()

	finger.down(s.doc.BorderBox(s.items[1]).Center())
	finger.move(geom.V2(0, -slop), 1)
	assert.InDelta(t, 0, s.scrolled(), 0.01, "it may still be a tap")

	finger.move(geom.V2(0, -5), 6)
	assert.InDelta(t, 30, s.scrolled(), 0.01, "the list follows the finger from where it was no tap any more")

	finger.move(geom.V2(0, 5), 3)
	assert.InDelta(t, 15, s.scrolled(), 0.01, "and back")

	finger.move(geom.Vec2{}, 10)
	finger.up()
	s.w.RunFrames(30)
	assert.InDelta(t, 15, s.scrolled(), 0.01, "a finger that rested before it lifted throws nothing")
	assert.Zero(t, clicks, "a scroll is no click")
}

func TestATapInAListClicksWhereTheFingerLifts(t *testing.T) {
	s := newScroller(t)
	clicks := 0
	ui.OnClick(func() { clicks++ }).Apply(s.items[1])

	s.finger().tap(s.doc.BorderBox(s.items[1]).Center())

	assert.Equal(t, 1, clicks)
	assert.True(t, s.doc.Focused(s.items[1]))
}

func TestAFingerThatScrollsFocusesNothing(t *testing.T) {
	s := newScroller(t)
	finger := s.finger()

	finger.down(s.doc.BorderBox(s.items[1]).Center())
	finger.move(geom.V2(0, -8), 4)
	finger.up()

	assert.False(t, s.doc.Focused(s.items[1]))
}

func TestAThrownListCoastsAndSlowsDown(t *testing.T) {
	s := newScroller(t)
	finger := s.finger()

	finger.down(s.doc.BorderBox(s.items[1]).Center())
	finger.move(geom.V2(0, -4), 8)
	lifted := s.scrolled()
	finger.up()

	var steps []float32
	for range 4 {
		before := s.scrolled()
		s.w.RunFrames(10)
		steps = append(steps, s.scrolled()-before)
	}
	assert.Greater(t, steps[0], float32(20), "it goes on at the finger's speed")
	for i := range steps[1:] {
		assert.Less(t, steps[i+1], steps[i], "slower and slower")
	}

	s.w.RunFrames(240)
	speed := float32(4 * 60)
	assert.InDelta(t, lifted+speed/2, s.scrolled(), 8, "as far as iOS throws it")
}

func TestAThrownListStopsAtItsEnd(t *testing.T) {
	s := newScroller(t)
	finger := s.finger()

	finger.down(s.doc.BorderBox(s.items[1]).Center())
	finger.move(geom.V2(0, -30), 6)
	finger.up()
	s.w.RunFrames(200)

	assert.InDelta(t, 300, s.scrolled(), 0.01)
	assert.InDelta(t, 0, s.outerScrolled(), 0.01, "the throw stays the list's")
}

func TestAFingerStopsAListThatCoastsAndClicksNothing(t *testing.T) {
	s := newScroller(t)
	clicks := 0
	for _, item := range s.items {
		ui.OnClick(func() { clicks++ }).Apply(item)
	}
	finger := s.finger()
	at := s.doc.BorderBox(s.items[1]).Center()
	finger.down(at)
	finger.move(geom.V2(0, -4), 8)
	finger.up()
	s.w.RunFrames(5)

	finger.down(at)
	stopped := s.scrolled()
	s.w.RunFrames(10)
	finger.up()
	s.w.RunFrames(10)

	assert.InDelta(t, stopped, s.scrolled(), 0.01)
	assert.Zero(t, clicks)
}

func TestAFingerScrollsRoundAListAtItsEnd(t *testing.T) {
	s := newScroller(t)
	s.doc.SetScroll(s.list, geom.V2(0, 300))
	s.w.RunFrames(2)
	finger := s.finger()

	finger.down(s.doc.BorderBox(s.list).Center())
	finger.move(geom.V2(0, -8), 6)

	assert.InDelta(t, 300, s.scrolled(), 0.01)
	assert.Greater(t, s.outerScrolled(), float32(20))
}

func TestAMouseDragScrollsNothing(t *testing.T) {
	s := newScroller(t)
	at := s.doc.BorderBox(s.items[1]).Center()

	s.in.SetMouse(at)
	s.in.SetMouseButton(input.MouseLeft, true)
	s.w.RunFrames(1)
	for i := range 6 {
		s.in.SetMouse(at.Add(geom.V2(0, -5*float32(i))))
		s.w.RunFrames(1)
	}
	s.in.SetMouseButton(input.MouseLeft, false)
	s.w.RunFrames(20)

	assert.InDelta(t, 0, s.scrolled(), 0.01)
}

// pageWith is a page higher than its window that begins with nodes, and its finger.
func pageWith(t *testing.T, nodes ...*ui.Node) (*ui.Document, *touched) {
	t.Helper()
	doc := usual.Document(css.CSS(`
		body, select {
			margin: 0;
		}

		select:open {
			margin-left: 7px;
		}
	`))
	doc.Body().Append(nodes...)
	doc.Body().Append(html.Div(css.Style("height: 2000px")))
	win := platform.NewWindow(platform.Size(400, 300))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(2)

	return doc, &touched{in: win.Input(), w: w}
}

func TestAFingerMovesASliderInAPageThatScrolls(t *testing.T) {
	slider := html.Input(ui.Type("range"), ui.Value("0"), css.Style("display: block; width: 200px"))
	doc, finger := pageWith(t, slider)
	box := doc.BorderBox(slider)

	finger.down(geom.V2(box.X+20, box.Center().Y))
	finger.move(geom.V2(20, 3), 6)
	finger.up()

	value, err := strconv.ParseFloat(doc.Value(slider), 64)
	require.NoError(t, err)
	assert.Greater(t, value, 50.0)
	assert.Zero(t, doc.Scroll(doc.HTML()).Y)
}

func TestAnElementThatHoldsThePointerKeepsTheFinger(t *testing.T) {
	pad := html.Div(css.Style("width: 200px; height: 100px"))
	doc, finger := pageWith(t, pad)
	moves := 0
	ui.OnPointerDown(func() { doc.SetPointerCapture(pad) }).Apply(pad)
	ui.OnPointerMove(func() { moves++ }).Apply(pad)

	finger.down(doc.BorderBox(pad).Center())
	moves = 0
	finger.move(geom.V2(0, -8), 5)
	finger.up()
	finger.w.RunFrames(20)

	assert.Equal(t, 5, moves)
	assert.Zero(t, doc.Scroll(doc.HTML()).Y)
}

func TestATapOpensASelectInAPageThatScrolls(t *testing.T) {
	list := html.Select(html.Option(ui.Text("one")), html.Option(ui.Text("two")))
	doc, finger := pageWith(t, list)

	finger.down(doc.BorderBox(list).Center())
	finger.move(geom.V2(0, -8), 3)
	finger.up()
	finger.w.RunFrames(60)
	assert.Zero(t, doc.BorderBox(list).X, "a scroll begun on it leaves it closed")

	doc.SetScroll(doc.HTML(), geom.Vec2{})
	finger.w.RunFrames(2)
	finger.tap(doc.BorderBox(list).Center())
	assert.InDelta(t, 7, doc.BorderBox(list).X, 0.01, "open")
}

func TestATouchTheSystemTakesBackClicksNothing(t *testing.T) {
	for name, slides := range map[string]string{
		"in what scrolls":             "height: 40px",
		"where nothing round scrolls": "position: fixed; height: 40px",
	} {
		t.Run(name, func(t *testing.T) {
			button := html.Button(ui.Text("Buy"), css.Style(slides))
			clicks := 0
			ui.OnClick(func() { clicks++ }).Apply(button)
			_, finger := pageWith(t, button)

			finger.down(dom.BorderBoxOf(button).Center())
			finger.w.RunFrames(2)
			finger.in.EndTouch(1)
			inputfeed.Of(finger.in).CancelPress()
			finger.w.RunFrames(2)

			assert.Zero(t, clicks)
		})
	}
}

func TestATouchTheSystemTakesBackFocusesNothingInWhatScrolls(t *testing.T) {
	s := newScroller(t)
	finger := s.finger()

	finger.down(s.doc.BorderBox(s.items[1]).Center())
	finger.in.EndTouch(1)
	inputfeed.Of(finger.in).CancelPress()
	finger.w.RunFrames(2)

	assert.False(t, s.doc.Focused(s.items[1]))
}
