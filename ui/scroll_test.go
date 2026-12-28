package ui_test

import (
	"fmt"
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// scroller is a page with a list 200×100 of ten 40-high buttons, inside
// an outer box 150 high followed by 300 points more, so both scroll.
type scroller struct {
	doc         *ui.Document
	w           *world.World
	in          *input.State
	outer, list *ui.Node
	items       []*ui.Node
}

func newScroller(t *testing.T, opts ...ui.DocumentOption) *scroller {
	t.Helper()
	s := &scroller{}
	s.list = html.Div(ui.ID("list"), css.Style("overflow: auto; width: 200px; height: 100px"))
	for i := range 10 {
		b := html.Button(css.Style("display: block; width: 180px; height: 40px"), ui.Text(fmt.Sprint("item ", i)))
		s.items = append(s.items, b)
		s.list.Append(b)
	}
	s.outer = html.Div(ui.ID("outer"), css.Style("overflow: auto; width: 240px; height: 150px"),
		s.list, html.Div(css.Style("height: 300px")))
	s.doc = usual.Document(opts...)
	s.doc.Body().Append(s.outer)
	win := platform.NewWindow(platform.Size(400, 300))
	win.Add(s.doc)
	s.w = ember.New().AddEntities(win)
	s.in = win.Input()
	s.w.RunFrames(2)
	return s
}

// scrolled is how far the list's content has moved up.
func (s *scroller) scrolled() float32 {
	return s.doc.BorderBox(s.list).Y - s.doc.BorderBox(s.items[0]).Y
}

func (s *scroller) outerScrolled() float32 {
	return s.doc.BorderBox(s.outer).Y - s.doc.BorderBox(s.list).Y
}

// settle is enough frames for the longest of the user's glides, a
// notch's 12, to end.
const settle = 14

func (s *scroller) wheel(at geom.Vec2, d geom.Vec2) {
	s.in.SetMouse(at)
	s.w.RunFrames(1)
	s.in.AddWheel(d)
	s.w.RunFrames(settle)
}

func (s *scroller) key(k input.Key) {
	s.in.SetKey(k, true)
	s.w.RunFrames(1)
	s.in.SetKey(k, false)
	s.w.RunFrames(settle)
}

func TestTheWheelScrollsTheScrollerUnderThePointer(t *testing.T) {
	s := newScroller(t)
	s.wheel(s.doc.BorderBox(s.list).Center(), geom.V2(0, 1))
	assert.Positive(t, s.scrolled(), "a notch down")
	assert.Zero(t, s.outerScrolled(), "the inner one took it")
	first := s.scrolled()
	s.wheel(s.doc.BorderBox(s.list).Center(), geom.V2(0, -1))
	assert.InDelta(t, 0, s.scrolled(), 1e-3, "and back")
	assert.Greater(t, first, float32(20), "three lines a notch, as the old ember/ui")
}

func TestADocumentScalesWhatTheWheelScrolls(t *testing.T) {
	plain := newScroller(t)
	assert.InDelta(t, 1, plain.doc.WheelScroll(), 1e-6, "as the wheel says unless asked")
	plain.wheel(plain.doc.BorderBox(plain.list).Center(), geom.V2(0, 1))
	notch := plain.scrolled()
	s := newScroller(t, ui.WheelScroll(2))
	s.wheel(dom.BorderBoxOf(s.list).Center(), geom.V2(0, 1))
	assert.InDelta(t, 2*notch, s.scrolled(), 1e-3, "twice as far")
	s.doc.SetWheelScroll(0.5)
	assert.InDelta(t, 0.5, s.doc.WheelScroll(), 1e-6)
	s.wheel(dom.BorderBoxOf(s.list).Center(), geom.V2(0, 1))
	assert.InDelta(t, 2.5*notch, s.scrolled(), 1e-3, "then half a notch more")
	s.doc.SetWheelScroll(0)
	s.wheel(dom.BorderBoxOf(s.list).Center(), geom.V2(0, 1))
	assert.InDelta(t, 2.5*notch, s.scrolled(), 1e-3, "and not at all")
	assert.Zero(t, s.outerScrolled())
}

func TestANegativeWheelFactorReversesTheWheel(t *testing.T) {
	s := newScroller(t, ui.WheelScroll(-1))
	s.wheel(s.doc.BorderBox(s.list).Center(), geom.V2(0, 1))
	assert.Zero(t, s.scrolled(), "a notch that scrolled down scrolls up, and the list is at its start")
	assert.Zero(t, s.outerScrolled())
	s.wheel(s.doc.BorderBox(s.list).Center(), geom.V2(0, -1))
	assert.Positive(t, s.scrolled(), "the other way scrolls down")
	for range 20 {
		s.wheel(s.doc.BorderBox(s.list).Center(), geom.V2(0, -1))
	}
	assert.InDelta(t, 300, s.scrolled(), 1e-3, "the list at its end")
	assert.Positive(t, s.outerScrolled(), "the outer box took the rest, the same way")
}

func TestAtItsEndTheWheelScrollsTheNextScrollerOut(t *testing.T) {
	s := newScroller(t)
	for range 20 {
		s.wheel(s.doc.BorderBox(s.list).Center(), geom.V2(0, 1))
	}
	assert.InDelta(t, 300, s.scrolled(), 1e-3, "the list at its end")
	assert.Positive(t, s.outerScrolled(), "the outer box took the rest")
}

func TestShiftTurnsTheWheelSideways(t *testing.T) {
	wide := html.Div(css.Style("width: 600px; height: 20px"))
	box := html.Div(css.Style("overflow: auto; width: 200px; height: 60px"), wide)
	doc := usual.Document()
	doc.Body().Append(box)
	win := platform.NewWindow(platform.Size(400, 300))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	in := win.Input()
	w.RunFrames(2)
	in.SetMouse(doc.BorderBox(box).Center())
	in.SetKey(input.KeyLeftShift, true)
	w.RunFrames(1)
	in.AddWheel(geom.V2(0, 1))
	w.RunFrames(settle)
	in.SetKey(input.KeyLeftShift, false)
	assert.Positive(t, doc.BorderBox(box).X-doc.BorderBox(wide).X)
}

func TestARightToLeftScrollerScrollsLeftFromZero(t *testing.T) {
	wide := html.Div(css.Style("width: 600px; height: 20px"))
	box := html.Div(ui.Attr("dir", "rtl"), css.Style("overflow: auto; width: 200px; height: 60px"), wide)
	doc := usual.Document()
	doc.Body().Append(box)
	win := platform.NewWindow(platform.Size(400, 300))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	in := win.Input()
	w.RunFrames(2)
	start := doc.BorderBox(wide).X
	assert.Equal(t, geom.Vec2{}, doc.Scroll(box), "at its right end")
	assert.InDelta(t, doc.BorderBox(box).X+doc.BorderBox(box).W-600, start, 1e-3, "the content's right on the box's right")

	in.SetMouse(doc.BorderBox(box).Center())
	in.SetKey(input.KeyLeftShift, true)
	w.RunFrames(1)
	in.AddWheel(geom.V2(0, 1))
	w.RunFrames(settle)
	assert.InDelta(t, 0, doc.Scroll(box).X, 1e-3, "nothing past its right end")
	in.AddWheel(geom.V2(0, -1))
	w.RunFrames(settle)
	in.SetKey(input.KeyLeftShift, false)
	assert.Negative(t, doc.Scroll(box).X, "the wheel scrolls it left")
	assert.InDelta(t, start-doc.Scroll(box).X, doc.BorderBox(wide).X, 1e-3)

	doc.SetScroll(box, geom.V2(-9999, 0))
	assert.Equal(t, geom.V2(-400, 0), doc.Scroll(box), "kept within what scrolls, as Chrome's scrollLeft")
	doc.SetScroll(box, geom.V2(50, 0))
	assert.Equal(t, geom.Vec2{}, doc.Scroll(box))
}

func TestDraggingTheThumbScrollsAndClicksNothing(t *testing.T) {
	s := newScroller(t)
	l := s.doc.BorderBox(s.list)
	grab := geom.V2(l.X+l.W-10+2+3, l.Y+4+5)
	s.in.SetMouse(grab)
	s.w.RunFrames(1)
	s.in.SetMouseButton(input.MouseLeft, true)
	s.w.RunFrames(1)
	s.in.SetMouse(grab.Add(geom.V2(0, 30)))
	s.w.RunFrames(1)
	s.in.SetMouseButton(input.MouseLeft, false)
	s.w.RunFrames(2)
	travel := float32(100 - 25)
	assert.InDelta(t, 30/travel*300, s.scrolled(), 1, "the thumb's travel is the overflow's")
	var r world.Reader[ui.Clicked]
	assert.Zero(t, r.Count(s.w), "the bar took the press")
}

func TestOverlayScrollbarsTakeNoRoomAndScrollAsClassicOnes(t *testing.T) {
	classic, s := newScroller(t), newScroller(t, ui.OverlayScrollbars())
	assert.True(t, s.doc.OverlayScrollbars())
	fill := func(s *scroller) float32 {
		row := html.Div(css.Style("height: 1px"))
		s.list.Append(row)
		s.w.RunFrames(2)
		return dom.BorderBoxOf(row).W
	}
	assert.InDelta(t, 185, fill(classic), 0.01, "a classic bar keeps 15 points of the list")
	assert.InDelta(t, 200, fill(s), 0.01, "an overlay one none")

	s.wheel(dom.BorderBoxOf(s.list).Center(), geom.V2(0, 1))
	assert.Positive(t, s.scrolled(), "the wheel scrolls it")
	s.wheel(dom.BorderBoxOf(s.list).Center(), geom.V2(0, -1))

	l := dom.BorderBoxOf(s.list)
	grab := geom.V2(l.X+l.W-10+2+3, l.Y+4+5)
	s.in.SetMouse(grab)
	s.w.RunFrames(1)
	s.in.SetMouseButton(input.MouseLeft, true)
	s.w.RunFrames(1)
	s.in.SetMouse(grab.Add(geom.V2(0, 30)))
	s.w.RunFrames(1)
	s.in.SetMouseButton(input.MouseLeft, false)
	s.w.RunFrames(2)
	assert.Greater(t, s.scrolled(), float32(100), "its thumb drags, over the content")
	var r world.Reader[ui.Clicked]
	assert.Zero(t, r.Count(s.w), "and takes the press from the button under it")
}

func TestAClickOnTheTrackPagesBySevenEighthsOfTheView(t *testing.T) {
	s := newScroller(t)
	l := s.doc.BorderBox(s.list)
	s.in.SetMouse(geom.V2(l.X+l.W-10+2+3, l.Y+l.H-8))
	s.w.RunFrames(1)
	s.in.SetMouseButton(input.MouseLeft, true)
	s.w.RunFrames(1)
	s.in.SetMouseButton(input.MouseLeft, false)
	s.w.RunFrames(settle)
	assert.InDelta(t, 87, s.scrolled(), 1e-3, "seven eighths of the view, as Chrome's")
}

func TestAClickHeldOnTheTrackPagesOnUntilTheThumbReachesThePointer(t *testing.T) {
	s := newScroller(t)
	l := s.doc.BorderBox(s.list)
	at := geom.V2(l.X+l.W-10+2+3, l.Y+l.H-30)
	s.in.SetMouse(at)
	s.w.RunFrames(1)
	s.in.SetMouseButton(input.MouseLeft, true)
	s.w.RunFrames(settle)
	assert.InDelta(t, 87, s.scrolled(), 1e-3, "a page, then nothing for a quarter of a second")
	s.w.RunFrames(3)
	on := s.scrolled()
	assert.Greater(t, on, float32(87), "then it pages on")
	s.w.RunFrames(1)
	assert.InDelta(t, on+87*20.0/60, s.scrolled(), 0.5, "at twenty pages a second, as Chromium's autoscroll")
	s.w.RunFrames(30)
	stop := s.scrolled()
	// the 25-point thumb ends past the pointer, 70 points down the track,
	// once its 75 points of travel have taken it past 45: a scroll of 180
	assert.Greater(t, stop, float32(180), "the thumb reached the pointer")
	assert.Less(t, stop, float32(180+87*20.0/60), "no more than one frame past it")
	s.w.RunFrames(10)
	assert.InDelta(t, stop, s.scrolled(), 1e-3, "the thumb under the pointer, it stops")
	s.in.SetMouseButton(input.MouseLeft, false)
	s.w.RunFrames(settle)
	assert.InDelta(t, stop, s.scrolled(), 1e-3, "let go, it stays")
}

func TestPageAndEndKeysScrollTheFocusedElementsScroller(t *testing.T) {
	s := newScroller(t)
	s.doc.Focus(s.items[0])
	s.w.RunFrames(1)
	require.Zero(t, s.scrolled())
	s.key(input.KeyPageDown)
	assert.InDelta(t, 87, s.scrolled(), 1e-3, "a page is seven eighths of the view, as Chrome's")
	s.key(input.KeyEnd)
	assert.InDelta(t, 300, s.scrolled(), 1e-3)
	s.key(input.KeyHome)
	assert.InDelta(t, 0, s.scrolled(), 1e-3)
}

func TestFocusByKeyboardScrollsTheElementIntoViewByItsNearestEdge(t *testing.T) {
	s := newScroller(t)
	s.doc.Focus(s.items[0])
	s.w.RunFrames(1)
	for range 3 {
		s.key(input.KeyTab)
	}
	l, b := s.doc.BorderBox(s.list), s.doc.BorderBox(s.items[3])
	assert.InDelta(t, l.Y+l.H, b.Y+b.H, 1e-3, "item 3 just shows at the bottom")
	for range 3 {
		s.key(input.KeyTab)
	}
	l, b = s.doc.BorderBox(s.list), s.doc.BorderBox(s.items[6])
	assert.InDelta(t, l.Y+l.H, b.Y+b.H, 1e-3)
	s.in.SetKey(input.KeyLeftShift, true)
	for range 6 {
		s.key(input.KeyTab)
	}
	s.in.SetKey(input.KeyLeftShift, false)
	l, b = s.doc.BorderBox(s.list), s.doc.BorderBox(s.items[0])
	assert.InDelta(t, l.Y, b.Y, 1e-3, "back up: item 0 at the top")
}

func TestWithNothingFocusedPageKeysScrollWhatIsUnderThePointer(t *testing.T) {
	s := newScroller(t)
	s.in.SetMouse(s.doc.BorderBox(s.list).Center())
	s.w.RunFrames(1)
	s.key(input.KeyPageDown)
	assert.InDelta(t, 87, s.scrolled(), 1e-3, "the list under the pointer")
	s.key(input.KeyEnd)
	assert.InDelta(t, 300, s.scrolled(), 1e-3)

	o := s.doc.BorderBox(s.outer)
	s.in.SetMouse(geom.V2(o.X+o.W-20, o.Y+o.H-10))
	s.w.RunFrames(1)
	s.key(input.KeyPageDown)
	assert.Positive(t, s.outerScrolled(), "beside the list: the outer box")
}

func TestAFocusedScrollContainerPagesItself(t *testing.T) {
	s := newScroller(t)
	s.list.SetAttr("tabindex", "0")
	s.w.RunFrames(1)
	s.doc.Focus(s.list)
	s.w.RunFrames(1)
	s.key(input.KeyPageDown)
	assert.InDelta(t, 87, s.scrolled(), 1e-3)
}

func TestAPagingKeyIsTheGamesOnlyWhenNothingScrolled(t *testing.T) {
	s := newScroller(t)
	s.in.SetMouse(s.doc.BorderBox(s.list).Center())
	s.w.RunFrames(1)
	s.in.SetKey(input.KeyPageDown, true)
	s.w.RunFrames(1)
	assert.False(t, s.in.Down(input.KeyPageDown), "it scrolled the list: the game doesn't see it")
	s.in.SetKey(input.KeyPageDown, false)
	s.w.RunFrames(2)

	s.in.SetMouse(geom.V2(390, 290))
	s.w.RunFrames(1)
	s.in.SetKey(input.KeyHome, true)
	s.w.RunFrames(1)
	assert.True(t, s.in.Down(input.KeyHome), "nothing there to scroll home: the game has it")
	s.in.SetKey(input.KeyHome, false)
}

func TestADocumentSaysAndSetsWhereAScrollerIsScrolled(t *testing.T) {
	s := newScroller(t)
	assert.Equal(t, geom.Vec2{}, s.doc.Scroll(s.list))
	s.wheel(s.doc.BorderBox(s.list).Center(), geom.V2(0, 1))
	assert.Equal(t, geom.V2(0, s.scrolled()), s.doc.Scroll(s.list), "what the wheel scrolled is read")
	assert.Positive(t, s.scrolled())

	s.doc.SetScroll(s.list, geom.V2(0, 120))
	assert.Equal(t, geom.V2(0, 120), s.doc.Scroll(s.list), "read at once")
	s.w.RunFrames(2)
	assert.InDelta(t, 120, s.scrolled(), 1e-3)
	assert.InDelta(t, 0, s.outerScrolled(), 1e-3, "no other scroller moves")

	s.doc.SetScroll(s.list, geom.V2(-50, 9999))
	assert.Equal(t, geom.V2(0, 300), s.doc.Scroll(s.list), "kept within what scrolls")
	s.w.RunFrames(2)
	assert.InDelta(t, 300, s.scrolled(), 1e-3)

	s.doc.SetScroll(s.items[0], geom.V2(0, 40))
	s.w.RunFrames(2)
	assert.Equal(t, geom.Vec2{}, s.doc.Scroll(s.items[0]), "an element that scrolls nothing stays at zero")
	assert.InDelta(t, 300, s.scrolled(), 1e-3)
}

func TestTheViewportsScrollIsTheRootElements(t *testing.T) {
	p := newScrollingPage(t, "")
	p.doc.SetScroll(p.doc.HTML(), geom.V2(0, 500))
	p.w.RunFrames(2)
	assert.InDelta(t, 500, p.scrolled(), 1e-3)
	assert.Equal(t, geom.V2(0, 500), p.doc.Scroll(p.doc.HTML()))

	p.key(input.KeyEnd)
	assert.Equal(t, geom.V2(0, pageHeight-300), p.doc.Scroll(p.doc.HTML()), "the keys' scroll is read too")

	p.doc.SetScroll(p.doc.HTML(), geom.V2(0, -10))
	p.w.RunFrames(2)
	assert.InDelta(t, 0, p.scrolled(), 1e-3)
}

func TestAScrollSetBeforeTheFirstLayoutIsKept(t *testing.T) {
	doc := usual.Document(ui.ScrollingViewport(), ui.OverlayScrollbars(), css.CSS("body { margin: 0; }"))
	low := html.Div(css.Style("height: 30px"))
	doc.Body().Append(html.Div(css.Style("height: 1000px")), low, html.Div(css.Style("height: 1000px")))
	doc.SetScroll(doc.HTML(), geom.V2(0, 1000))
	assert.Equal(t, geom.V2(0, 1000), doc.Scroll(doc.HTML()))
	win := platform.NewWindow(platform.Size(400, 300))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(2)
	assert.InDelta(t, 0, doc.BorderBox(low).Y, 1e-3)
	doc.SetScroll(doc.HTML(), geom.V2(0, 1e6))
	w.RunFrames(2)
	assert.Equal(t, geom.V2(0, 1730), doc.Scroll(doc.HTML()), "and one past the end ends at it once laid out")
}

func TestAScriptScrollsNoBoxOfOverflowClip(t *testing.T) {
	doc := usual.Document(css.CSS("body { margin: 0 } .parent { width: 100px; height: 100px; overflow: clip } " +
		".child { width: 100px; height: 100px; flex: none }"))
	first := html.Div(ui.Class("child"))
	row := html.Div(ui.Class("parent"), css.Style("display: flex"), first, html.Div(ui.Class("child")))
	second := html.Div(ui.Class("child"))
	column := html.Div(ui.Class("parent"), second, html.Div(ui.Class("child")))
	doc.Body().Append(row, column)
	win := platform.NewWindow(platform.Size(400, 300))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(2)

	doc.SetScroll(row, geom.V2(100, 0))
	doc.SetScroll(column, geom.V2(0, 100))
	w.RunFrames(2)

	assert.Equal(t, geom.Vec2{}, doc.Scroll(row))
	assert.Equal(t, geom.Vec2{}, doc.Scroll(column))
	assert.InDelta(t, 0, doc.BorderBox(first).X, 1e-3, "the first child stays in view")
	assert.InDelta(t, 100, doc.BorderBox(second).Y, 1e-3)
}
