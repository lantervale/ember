package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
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
	in.SetMouse(b.Box().Center())
	l.frames(3)
	assert.Equal(t, []string{"enter"}, *log)

	in.SetPointerInside(false)
	l.frames(1)
	assert.Equal(t, []string{"enter", "leave"}, *log)

	in.SetMouse(b.Box().Center())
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
	in.SetMouse(r.Box().Center())
	in.SetMouseButton(input.MouseLeft, true)
	l.frames(2)

	in.SetMouse(geom.V2(-40, r.Box().Center().Y))
	in.SetPointerInside(false)
	l.frames(1)
	assert.Equal(t, "0", l.doc.Value(r), "the thumb follows it past the window's edge")

	in.SetMouse(geom.V2(r.Box().Center().X, -40))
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
	origin := geom.V2(frame.Box().X, frame.Box().Y)
	in.SetMouse(origin.Add(b.Box().Center()))
	l.frames(3)
	assert.Equal(t, []string{"enter"}, *log)

	in.SetPointerInside(false)
	l.frames(2)
	assert.Equal(t, []string{"enter", "leave"}, *log)
}

func TestTheWheelScrollsUnderAPointerAwayAndHoversNothingAfter(t *testing.T) {
	b, log := crossed()
	content := html.Div(ui.Styled(style.Height(style.Px(900))), b)
	box := html.Div(
		ui.Styled(
			style.Height(style.Px(100)),
			style.Overflow(style.OverflowAuto),
		),
		content,
	)
	l := liveDoc(t, box)
	l.doc.SetInstantScrolls(true)
	in := l.win.Input()
	in.SetMouse(b.Box().Center())
	in.SetPointerInside(false)
	l.frames(2)
	assert.Empty(t, *log)

	in.AddWheel(geom.V2(0, 2))
	l.frames(3)

	assert.Positive(t, l.doc.Scroll(box).Y)
	assert.Equal(t, []string{"enter", "leave"}, *log, "lit while the wheel turns, no longer")
}
