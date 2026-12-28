package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
)

// crossed is a button and what the pointer did to it.
func crossed() (*ui.Node, *[]string) {
	log := &[]string{}
	b := html.Button(
		ui.Text("Save"),
		ui.OnPointerEnter(func() { *log = append(*log, "enter") }),
		ui.OnPointerLeave(func() { *log = append(*log, "leave") }),
	)

	return b, log
}

func TestAPointerThatLeavesTheWindowHoversNothing(t *testing.T) {
	b, log := crossed()
	l := liveDoc(t, b)
	in := l.win.Input()
	in.SetMouse(l.doc.BorderBox(b).Center())
	l.frames(3)
	assert.Equal(t, []string{"enter"}, *log)

	in.SetPointerInside(false)
	l.frames(1)
	assert.Equal(t, []string{"enter", "leave"}, *log)

	in.SetMouse(l.doc.BorderBox(b).Center())
	l.frames(1)
	assert.Equal(t, []string{"enter", "leave", "enter"}, *log, "back at the same place, with no move")
}

func TestADragOutOfTheWindowGoesOnUntilItLetsGo(t *testing.T) {
	r := html.Input(
		ui.Attr("type", "range"),
		ui.Value("50"),
	)
	l := liveDoc(t, r)
	in := l.win.Input()
	in.SetMouse(l.doc.BorderBox(r).Center())
	in.SetMouseButton(input.MouseLeft, true)
	l.frames(2)

	in.SetMouse(geom.V2(-40, l.doc.BorderBox(r).Center().Y))
	in.SetPointerInside(false)
	l.frames(1)
	assert.Equal(t, "0", l.doc.Value(r), "the thumb follows it past the window's edge")

	in.SetMouse(geom.V2(l.doc.BorderBox(r).Center().X, -40))
	in.SetPointerInside(false)
	l.frames(1)
	in.SetMouseButton(input.MouseLeft, false)
	l.frames(2)
	assert.Equal(t, "50", l.doc.Value(r), "and stays where the pointer let go of it")
}

func TestAPointerThatLeavesTheWindowLeavesAFrameInIt(t *testing.T) {
	b, log := crossed()
	child := usual.Document()
	child.Body().Append(b)
	frame := html.Iframe(child)
	l := liveDoc(t, frame)
	l.frames(2)
	in := l.win.Input()
	origin := geom.V2(dom.BorderBoxOf(frame).X, dom.BorderBoxOf(frame).Y)
	in.SetMouse(origin.Add(child.BorderBox(b).Center()))
	l.frames(3)
	assert.Equal(t, []string{"enter"}, *log)

	in.SetPointerInside(false)
	l.frames(2)
	assert.Equal(t, []string{"enter", "leave"}, *log)
}

// tall is a box of 100 points that scrolls what it holds.
func tall(nodes ...*ui.Node) *ui.Node {
	content := html.Div(ui.Styled(style.Height(style.Px(900))))
	content.Append(nodes...)

	return html.Div(
		ui.Styled(
			style.Height(style.Px(100)),
			style.Overflow(style.OverflowAuto),
		),
		content,
	)
}

func TestTheWheelScrollsAWindowBehindAndHoversNothing(t *testing.T) {
	b, log := crossed()
	box := tall(b)
	l := liveDoc(t, box)
	l.doc.SetInstantScrolls(true)
	in := l.win.Input()
	in.SetMouse(l.doc.BorderBox(b).Center())
	in.SetPointerInside(false)
	l.frames(2)

	for range 3 {
		in.AddWheel(geom.V2(0, 1))
		l.frames(1)
		assert.Nil(t, ui.HoveredElement(l.doc))
		assert.True(t, in.PointerCaptured(), "the wheel is not the game's")
		l.frames(2)
	}

	assert.Positive(t, l.doc.Scroll(box).Y)
	assert.Empty(t, *log)
}

func TestTheWheelInAWindowBehindScrollsAnIframeThenThePage(t *testing.T) {
	inner := tall()
	child := usual.Document()
	child.Body().Append(inner)
	frame := html.Iframe(child)
	outer := tall(frame)
	l := liveDoc(t, outer)
	l.doc.SetInstantScrolls(true)
	child.SetInstantScrolls(true)
	l.frames(2)
	in := l.win.Input()
	origin := geom.V2(dom.BorderBoxOf(frame).X, dom.BorderBoxOf(frame).Y)
	in.SetMouse(origin.Add(geom.V2(20, 40)))
	in.SetPointerInside(false)
	l.frames(2)

	in.AddWheel(geom.V2(0, 1))
	l.frames(2)
	assert.Positive(t, child.Scroll(inner).Y)
	assert.Zero(t, l.doc.Scroll(outer).Y, "the frame took it")

	in.AddWheel(geom.V2(0, 200))
	l.frames(2)
	in.AddWheel(geom.V2(0, 200))
	l.frames(2)
	in.AddWheel(geom.V2(0, 1))
	l.frames(2)
	assert.Positive(t, l.doc.Scroll(outer).Y, "at its end, the page does")
}

func TestTheWheelInAWindowBehindStepsNoNumber(t *testing.T) {
	number := html.Input(
		ui.Attr("type", "number"),
		ui.Value("5"),
	)
	l := liveDoc(t, number)
	l.doc.Focus(number)
	in := l.win.Input()
	in.SetMouse(l.doc.BorderBox(number).Center())
	in.SetPointerInside(false)
	l.frames(2)

	in.AddWheel(geom.V2(0, 1))
	l.frames(2)

	assert.Equal(t, "5", l.doc.Value(number))
}

func TestTheWheelInAWindowBehindFollowsTheZoom(t *testing.T) {
	first, second := tall(), tall()
	l := liveDoc(t, first, second)
	l.doc.SetInstantScrolls(true)
	l.doc.SetZoom(1.5)
	l.frames(2)
	in := l.win.Input()
	at, _ := l.doc.BoxOf(first)
	nearItsEnd := geom.V2(at.X+20, at.Y+at.H-10)
	in.SetMouse(nearItsEnd)
	in.SetPointerInside(false)
	l.frames(2)

	in.AddWheel(geom.V2(0, 1))
	l.frames(2)

	assert.Positive(t, l.doc.Scroll(first).Y)
	assert.Zero(t, l.doc.Scroll(second).Y)
}
