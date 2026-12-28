package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

// letGoAt moves the pointer to at and lets it go there, both before the next frame, as a
// slow one finds them.
func (l *live) letGoAt(at geom.Vec2) {
	in := l.win.Input()
	in.SetMouse(at)
	in.SetMouseButton(input.MouseLeft, false)
	l.frames(2)
}

func TestASliderTakesTheMoveThatCameWithTheRelease(t *testing.T) {
	r := html.Input(ui.Attr("type", "range"), ui.Value("50"))
	l := liveDoc(t, r)
	box := l.doc.BorderBox(r)
	l.press(box.Center())

	l.letGoAt(geom.V2(box.X+box.W, box.Center().Y))

	assert.Equal(t, "100", l.doc.Value(r))
}

func TestAScrollbarTakesTheMoveThatCameWithTheRelease(t *testing.T) {
	list := tall()
	l := liveDoc(t, list)
	box := l.doc.BorderBox(list)
	thumb := geom.V2(box.X+box.W-4, box.Y+6)
	l.press(thumb)

	l.letGoAt(thumb.Add(geom.V2(0, 30)))
	scrolled := l.doc.Scroll(list).Y
	assert.Positive(t, scrolled)

	l.win.Input().SetMouse(thumb)
	l.frames(2)
	assert.Equal(t, scrolled, l.doc.Scroll(list).Y, "and then the thumb is let go of")
}

func TestADragTakesTheMoveThatCameWithTheRelease(t *testing.T) {
	drops := 0
	clicks := 0
	box := style.Height(style.Px(60))
	card := html.Div(
		ui.Attr("draggable", "true"),
		ui.Styled(box),
		ui.OnClick(func() { clicks++ }),
	)
	slot := html.Div(
		ui.Styled(box),
		ui.OnDrop(func() { drops++ }),
	)
	l := liveDoc(t, card, slot)
	l.press(l.doc.BorderBox(card).Center())

	l.letGoAt(l.doc.BorderBox(slot).Center())

	assert.Equal(t, 1, drops)
	assert.Zero(t, clicks)
	assert.False(t, over(slot))
}

func TestAResizerTakesTheMoveThatCameWithTheRelease(t *testing.T) {
	box := html.Div(css.Style("width: 100px; height: 60px; overflow: hidden; resize: both"))
	l := liveDoc(t, box)
	at := l.doc.BorderBox(box)
	corner := geom.V2(at.X+at.W-4, at.Y+at.H-4)
	l.press(corner)

	l.letGoAt(corner.Add(geom.V2(40, 30)))
	assert.Equal(t, geom.V2(140, 90), geom.V2(l.doc.BorderBox(box).W, l.doc.BorderBox(box).H))

	l.win.Input().SetMouse(corner)
	l.frames(2)
	assert.InDelta(t, 140, l.doc.BorderBox(box).W, 0.01, "and then the corner is let go of")
}

func TestASelectionTakesTheMoveThatCameWithTheRelease(t *testing.T) {
	line := html.P(ui.Text("take care"))
	l := selectableDoc(t, "", line)
	l.press(l.at(t, line, 0))

	l.letGoAt(l.at(t, line, 4))

	assert.Equal(t, "take", l.doc.Selection().Text)
}

func TestAWindowTakesTheMoveThatCameWithTheRelease(t *testing.T) {
	w, bar, _ := win()
	l := windowDoc(t, w)
	from := l.doc.BorderBox(bar).Center()
	l.press(from)

	l.letGoAt(from.Add(geom.V2(50, 60)))

	assert.Equal(t, []any{ui.WindowMoved{Node: w, At: geom.V2(90, 90)}}, l.windows)
}

// lift moves the finger by by and lifts it, both before the next frame, seconds after the
// last one.
func (f *touched) lift(by geom.Vec2, seconds float32) {
	f.at = f.at.Add(by)
	f.in.MoveTouch(1, f.at)
	f.in.SetMouse(f.at)
	f.in.EndTouch(1)
	f.in.SetMouseButton(input.MouseLeft, false)
	f.w.Frame(seconds)
}

func TestAFingerThatMovedAndLiftedInOneSlowFrameScrolls(t *testing.T) {
	const moved, seconds = 70, 0.2
	s := newScroller(t)
	finger := s.finger()
	finger.down(s.doc.BorderBox(s.items[1]).Center())

	finger.lift(geom.V2(0, -moved), seconds)
	s.w.RunFrames(1)
	assert.Greater(t, s.scrolled(), float32(moved-slop-1), "as far as it went past a tap")

	s.w.RunFrames(240)
	speed := float32(moved / seconds)
	assert.InDelta(t, moved-slop+speed/2, s.scrolled(), 10, "and thrown at the speed it had")
}

func TestAFingerThatRestedWithNoFrameDrawnThrowsNothing(t *testing.T) {
	s := newScroller(t)
	finger := s.finger()
	finger.down(s.doc.BorderBox(s.items[1]).Center())
	finger.move(geom.V2(0, -10), 4)
	scrolled := s.scrolled()

	finger.lift(geom.Vec2{}, 2)
	s.w.RunFrames(60)

	assert.InDelta(t, scrolled, s.scrolled(), 0.01)
}
