package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/style"
	"github.com/lantervale/ember/world"
)

// told logs the pointer's presses, releases and cancels, and the clicks.
func told(log *[]string) []ui.Arg {
	return []ui.Arg{
		ui.OnPointerDown(func() { *log = append(*log, "down") }),
		ui.OnPointerUp(func() { *log = append(*log, "up") }),
		ui.OnPointerCancel(func() { *log = append(*log, "cancel") }),
		ui.OnClick(func() { *log = append(*log, "click") }),
	}
}

// over is whether a drag is over n.
func over(n *ui.Node) bool {
	_, on := n.Attr("data-drag-over")

	return on
}

func (l *live) press(at geom.Vec2) {
	in := l.win.Input()
	in.SetMouse(at)
	l.frames(1)
	in.SetMouseButton(input.MouseLeft, true)
	l.frames(1)
}

func (l *live) cancel() {
	inputfeed.Of(l.win.Input()).CancelPress()
	l.frames(1)
}

func TestACancelledPressIsHeardInPlaceOfItsRelease(t *testing.T) {
	log := []string{}
	b := html.Button(ui.Text("Save"))
	for _, arg := range told(&log) {
		arg.Apply(b)
	}
	l := liveDoc(t, b)
	var cancels world.Reader[ui.PointerCanceled]

	l.press(l.doc.BorderBox(b).Center())
	l.cancel()
	assert.Equal(t, []string{"down", "cancel"}, log)
	assert.Equal(t, 1, cancels.Count(l.w))

	l.frames(3)
	assert.Equal(t, []string{"down", "cancel"}, log)
}

func TestACancelGoesToTheElementThatHoldsThePointer(t *testing.T) {
	var doc *ui.Document
	var heard []ui.Event
	edge := html.Div(
		ui.Styled(style.Width(style.Px(20)), style.Height(style.Px(100))),
		ui.OnPointerCancel(func(e ui.Event) { heard = append(heard, e) }),
	)
	l := liveDoc(t, edge)
	doc = l.doc
	l.press(doc.BorderBox(edge).Center())
	doc.SetPointerCapture(edge)
	far := geom.V2(400, 300)
	l.win.Input().SetMouse(far)
	l.frames(1)

	l.cancel()

	if assert.Len(t, heard, 1) {
		assert.Same(t, edge, heard[0].Node)
		assert.Equal(t, ui.EventPointerCancel, heard[0].Type)
		assert.Equal(t, far, heard[0].At)
	}
	assert.Nil(t, doc.PointerCapture())
}

func TestADragCancelledDropsNothing(t *testing.T) {
	var ends []bool
	drops := 0
	box := style.Height(style.Px(60))
	card := html.Div(
		ui.Attr("draggable", "true"),
		ui.Styled(box),
		ui.OnDragEnd(func(e ui.Event) { ends = append(ends, e.Dropped) }),
	)
	slot := html.Div(
		ui.Styled(box),
		ui.OnDrop(func() { drops++ }),
	)
	l := liveDoc(t, card, slot)
	l.press(l.doc.BorderBox(card).Center())
	l.win.Input().SetMouse(l.doc.BorderBox(slot).Center())
	l.frames(2)
	assert.True(t, over(slot), "the drag is over the slot")

	l.cancel()
	l.frames(2)

	assert.Zero(t, drops)
	assert.Equal(t, []bool{false}, ends)
	assert.False(t, over(slot))
}

func TestAButtonLetsGoOfACancelledPress(t *testing.T) {
	clicks := 0
	sheet := css.CSS(".p.p.p { color: #00f } .p.p.p:hover { color: #0f0 } .p.p.p:active { color: #f00 }")
	b := kit.Button("Save", ui.Class("p"), ui.OnClick(func() { clicks++ }))
	l := liveDocWith(t, []ui.DocumentOption{kit.Theme(), sheet}, b)
	l.press(l.doc.BorderBox(b).Center())
	l.frames(1)
	assert.Equal(t, paintedRed, l.colorOf(t, b))

	l.cancel()
	l.frames(1)

	assert.Equal(t, paintedBlue, l.colorOf(t, b), "neither held nor hovered")
	assert.Zero(t, clicks)
}

func TestASliderLetsGoOfACancelledPress(t *testing.T) {
	r := html.Input(ui.Attr("type", "range"), ui.Value("50"))
	l := liveDoc(t, r)
	box := l.doc.BorderBox(r)
	l.press(box.Center())
	quarter := geom.V2(box.X+box.W/4, box.Center().Y)
	l.win.Input().SetMouse(quarter)
	l.frames(1)
	left := l.doc.Value(r)
	assert.NotEqual(t, "50", left)

	l.cancel()
	l.win.Input().SetMouse(geom.V2(box.X+box.W-2, box.Center().Y))
	l.frames(2)

	assert.Equal(t, left, l.doc.Value(r), "it stays where the finger was taken")
}

func TestAScrollbarLetsGoOfACancelledPress(t *testing.T) {
	list := tall()
	l := liveDoc(t, list)
	box := l.doc.BorderBox(list)
	thumb := geom.V2(box.X+box.W-4, box.Y+6)
	l.press(thumb)
	l.win.Input().SetMouse(thumb.Add(geom.V2(0, 30)))
	l.frames(1)
	scrolled := l.doc.Scroll(list).Y
	assert.Positive(t, scrolled, "the thumb is held")

	l.cancel()
	l.win.Input().SetMouse(thumb.Add(geom.V2(0, 60)))
	l.frames(2)

	assert.Equal(t, scrolled, l.doc.Scroll(list).Y)
	assert.False(t, l.doc.ScrollUnderWay(list))
}

func TestARightPressCancelledOpensNoMenu(t *testing.T) {
	menus := 0
	b := html.Button(ui.Text("Save"), ui.OnContextMenu(func() { menus++ }))
	l := liveDoc(t, b)
	in := l.win.Input()
	in.SetMouse(l.doc.BorderBox(b).Center())
	l.frames(1)
	in.SetMouseButton(input.MouseRight, true)
	l.frames(1)

	l.cancel()

	assert.Zero(t, menus)
}

func TestACancelledPressIsHeardInAnIframe(t *testing.T) {
	log := []string{}
	b := html.Button(ui.Text("Save"))
	for _, arg := range told(&log) {
		arg.Apply(b)
	}
	child := usual.Document()
	child.Body().Append(b)
	frame := html.Iframe(child)
	l := liveDoc(t, frame)
	l.frames(2)

	origin := geom.V2(dom.BorderBoxOf(frame).X, dom.BorderBoxOf(frame).Y)
	l.press(origin.Add(child.BorderBox(b).Center()))
	l.cancel()
	l.frames(2)

	assert.Equal(t, []string{"down", "cancel"}, log)
}

func TestASelectOpenedByACancelledPressChoosesNothing(t *testing.T) {
	list := html.Select(
		html.Option(ui.Text("Small")),
		html.Option(ui.Text("Large")),
	)
	l := liveDoc(t, list)
	box := l.doc.BorderBox(list)
	l.press(box.Center())
	before := l.doc.Value(list)
	large := geom.V2(box.Center().X, box.Y+box.H*2.5)
	l.win.Input().SetMouse(large)
	l.frames(1)

	l.cancel()
	assert.Equal(t, before, l.doc.Value(list))

	l.press(large)
	assert.NotEqual(t, before, l.doc.Value(list), "it is still open, and Large was under the finger")
}
