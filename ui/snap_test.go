package ui_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ease"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
)

// snapPage is a page whose scroller, 200×100 inside an outer box that
// scrolls too, holds ten 60-high items, each a focusable button.
type snapPage struct {
	doc           *ui.Document
	w             *world.World
	in            *input.State
	outer, list   *ui.Node
	items, labels []*ui.Node
}

func newSnapPage(t *testing.T, sheet string) *snapPage {
	t.Helper()
	p := &snapPage{}
	p.list = html.Div(ui.ID("list"))
	for i := range 10 {
		label := html.I()
		it := html.Button(ui.Class("it"), ui.Text(fmt.Sprint("item ", i)), label)
		p.items, p.labels = append(p.items, it), append(p.labels, label)
		p.list.Append(it)
	}
	p.outer = html.Div(ui.ID("outer"), p.list, html.Div(css.Style("height: 300px")))
	p.doc = usual.Document(css.CSS(`
#outer { overflow: auto; width: 240px; height: 150px; }
#list { overflow: auto; width: 200px; height: 100px; }
.it { display: block; width: 180px; height: 60px; border: 0; padding: 0; scroll-snap-align: start; }
i { display: block; width: 1px; height: 1px; }
` + sheet))
	p.doc.Body().Append(p.outer)
	win := platform.NewWindow(platform.Size(400, 300))
	win.Add(p.doc)
	p.w = ember.New().AddEntities(win)
	p.in = win.Input()
	p.w.RunFrames(2)
	return p
}

func (p *snapPage) at() float32 { return p.doc.Scroll(p.list).Y }

func (p *snapPage) wheel(d geom.Vec2) {
	p.in.SetMouse(p.doc.BorderBox(p.list).Center())
	p.w.RunFrames(1)
	p.in.AddWheel(d)
	p.w.RunFrames(1)
}

func (p *snapPage) trackpad(d geom.Vec2) {
	p.in.SetMouse(p.doc.BorderBox(p.list).Center())
	p.w.RunFrames(1)
	p.in.AddPreciseWheel(d)
	p.w.RunFrames(1)
}

func (p *snapPage) key(k input.Key) {
	p.in.SetKey(k, true)
	p.w.RunFrames(1)
	p.in.SetKey(k, false)
}

func TestATrackpadsGestureSnapsOnceItEnds(t *testing.T) {
	p := newSnapPage(t, "#list { scroll-snap-type: y mandatory; }")
	p.trackpad(geom.V2(0, 1))
	assert.InDelta(t, 10, p.at(), 0.01, "the trackpad scrolls freely while it moves, ten points a line")
	p.w.RunFrames(40)
	assert.InDelta(t, 60, p.at(), 0.01, "then glides on to the next item ahead")
	p.trackpad(geom.V2(0, -1))
	p.w.RunFrames(40)
	assert.InDelta(t, 0, p.at(), 0.01, "and back")
}

func TestEachNotchOfTheWheelSnapsAsItTurns(t *testing.T) {
	p := newSnapPage(t, "#list { scroll-snap-type: y mandatory; }")
	p.wheel(geom.V2(0, 1))
	assert.Less(t, p.at(), float32(60), "it glides")
	p.wheel(geom.V2(0, 1))
	p.w.RunFrames(14)
	assert.InDelta(t, 120, p.at(), 0.01, "each notch an item further, from where the glide was going")
	p.wheel(geom.V2(0, -1))
	p.w.RunFrames(14)
	assert.InDelta(t, 60, p.at(), 0.01)
}

func TestAProximityScrollerSnapsOnlyNearASnapPosition(t *testing.T) {
	p := newSnapPage(t, "#list { scroll-snap-type: y proximity; } .it { height: 200px; }")
	p.doc.SetScroll(p.list, geom.V2(0, 70))
	p.w.RunFrames(2)
	assert.InDelta(t, 70, p.at(), 0.01, "70 from 0 and 130 from 200: past a third of the view")
	p.doc.SetScroll(p.list, geom.V2(0, 170))
	p.w.RunFrames(2)
	assert.InDelta(t, 200, p.at(), 0.01, "within a third of it")
}

func TestPageKeysSnapAPageAheadAndGlide(t *testing.T) {
	p := newSnapPage(t, "#list { scroll-snap-type: y mandatory; }")
	p.doc.Focus(p.items[0])
	p.w.RunFrames(2)
	p.key(input.KeyPageDown)
	p.w.RunFrames(4)
	assert.Positive(t, p.at())
	assert.Less(t, p.at(), float32(60), "the key glides to its snap position")
	p.w.RunFrames(6)
	assert.InDelta(t, 60, p.at(), 0.01, "a page of 87 prefers the items 40 to 100 ahead: the one at 60, not 120 past it")
	p.key(input.KeyHome)
	p.w.RunFrames(10)
	assert.InDelta(t, 0, p.at(), 0.01)
}

func TestAClickHeldOnTheTrackSnapsOnceLetGo(t *testing.T) {
	p := newSnapPage(t, "#list { scroll-snap-type: y mandatory; }")
	l := p.doc.BorderBox(p.list)
	p.in.SetMouse(geom.V2(l.X+l.W-5, l.Y+l.H-5))
	p.w.RunFrames(1)
	p.in.SetMouseButton(input.MouseLeft, true)
	p.w.RunFrames(16)
	p.in.SetMouseButton(input.MouseLeft, false)
	p.w.RunFrames(1)
	held := p.at()
	assert.Greater(t, held, float32(60), "it paged on past the first item")
	p.w.RunFrames(60)
	assert.Zero(t, math.Mod(float64(p.at()), 60), "then snapped to an item")
	assert.GreaterOrEqual(t, p.at(), held, "ahead of where it was let go")
}

func TestAnAreaSnapsWhereItsTransformShowsIt(t *testing.T) {
	p := newSnapPage(t, "#list { scroll-snap-type: y mandatory; } .it { scroll-snap-align: none; }")
	third := p.items[2]
	third.SetAttr("style", "scroll-snap-align: start; transform: translateY(100px)")
	p.w.RunFrames(2)
	assert.InDelta(t, 220, p.at(), 0.01, "120 where it is laid out, 100 further where it shows")

	third.SetAttr("style", "scroll-snap-align: start; transform: translateY(30px)")
	p.w.RunFrames(2)
	assert.InDelta(t, 150, p.at(), 0.01, "a transform that changes takes the scroll with it")

	third.SetAttr("style", "scroll-snap-align: start")
	p.w.RunFrames(2)
	assert.InDelta(t, 120, p.at(), 0.01)
}

// Chrome 158 and 159 snap to 350, 150 and 250: they turn the area as if no
// column cut it. CSS Fragmentation has each part turn on itself, as the web
// platform test css-scroll-snap/multicol-003 asks.
func TestAnAreaColumnsCutSnapsByItsPartsEachTurnedOnItself(t *testing.T) {
	area := html.Div()
	list := html.Div(ui.ID("list"), html.Div(ui.Class("beside")), area, html.Div(ui.Class("beside")))
	d := usual.Document(css.CSS(`
#list { overflow: hidden; scroll-snap-type: x mandatory; width: 300px; height: 100px; }
#list { columns: 3; column-gap: 0; column-fill: auto; }
.beside { height: 300px; }`))
	d.Body().Append(list)

	for align, want := range map[string]float32{"start": 300, "end": 200, "center": 250} {
		area.SetAttr("style", "height: 200px; transform: rotate(90deg); scroll-snap-align: "+align)
		d.Layout(geom.V2(400, 300))
		assert.InDelta(t, want, d.Scroll(list).X, 0.01, align)
	}
}

// alikePage is a scroller, 300×200, of two areas side by side at top, each
// a button, below one at its very top.
func alikePage(sheet string) (*ui.Document, *world.World, *ui.Node, [2]*ui.Node) {
	left := html.Button(ui.Class("t", "left"))
	right := html.Button(ui.Class("t", "right"))
	list := html.Div(ui.ID("list"), html.Div(ui.Class("space")), html.Div(ui.Class("t", "first")), left, right)
	d := usual.Document(css.CSS(`
#list { overflow: hidden; position: relative; width: 300px; height: 200px; scroll-snap-type: y mandatory; }
.space { position: absolute; width: 3000px; height: 3000px; }
.t { position: absolute; width: 50px; height: 50px; top: 300px; scroll-snap-align: start; }
.first { top: 0; left: 0; }
.left { left: 0; }
.right { left: 60px; }
` + sheet))
	d.Body().Append(list)

	win := platform.NewWindow(platform.Size(400, 300))
	win.Add(d)
	w := ember.New().AddEntities(win)
	w.RunFrames(2)

	return d, w, list, [2]*ui.Node{left, right}
}

func TestOfAreasLinedUpAlikeTheScrollerFollowsTheFocusedThenTheTarget(t *testing.T) {
	for name, c := range map[string]struct {
		focused, target bool
		want            float32
	}{
		"neither: the first":            {want: 300},
		"the focused":                   {focused: true, want: 340},
		"the target":                    {target: true, want: 340},
		"both, on the one that follows": {focused: true, target: true, want: 340},
	} {
		t.Run(name, func(t *testing.T) {
			d, w, list, areas := alikePage("")
			if c.focused {
				d.Focus(areas[1])
			}
			if c.target {
				d.SetTarget(areas[1])
			}
			w.RunFrames(2)
			d.SetScroll(list, geom.V2(0, 300))
			w.RunFrames(2)
			d.Blur()

			areas[1].SetAttr("style", "top: 340px")
			w.RunFrames(2)
			assert.InDelta(t, c.want, d.Scroll(list).Y, 0.01, "the one it snapped to, though the focus left since")
		})
	}
}

func TestAreasNoLongerSeenTogetherKeepTheFocusedElseTheBlockAxis(t *testing.T) {
	const apart = `
#list { scroll-snap-type: both mandatory; }
.first { scroll-snap-align: none; }
.left { left: 150px; top: 0; }
.right { left: 0; top: 150px; }
`
	d, w, list, areas := alikePage(apart)
	areas[0].SetAttr("style", "left: 400px")
	w.RunFrames(2)
	assert.Equal(t, geom.V2(400, 0), d.Scroll(list), "the block axis keeps the area it is snapped down to")

	d, w, list, areas = alikePage(apart)
	d.Focus(areas[1])
	w.RunFrames(2)
	areas[0].SetAttr("style", "left: 400px")
	w.RunFrames(2)
	assert.Equal(t, geom.V2(0, 150), d.Scroll(list), "the focused one is kept")

	d, w, list, areas = alikePage(apart + "#list { writing-mode: vertical-lr; }")
	areas[0].SetAttr("style", "left: 400px")
	w.RunFrames(2)
	assert.Equal(t, geom.V2(0, 150), d.Scroll(list), "the block axis of vertical text runs across")
}

func TestALayoutHoldsAnAreaBiggerThanTheViewWhereItCoversIt(t *testing.T) {
	d, w, list, areas := alikePage(`
.first { scroll-snap-align: none; }
.left { height: 400px; scroll-snap-align: end; }
`)
	d.SetScroll(list, geom.V2(0, 300))
	w.RunFrames(2)

	areas[1].SetAttr("style", "left: 70px")
	w.RunFrames(2)
	assert.InDelta(t, 300, d.Scroll(list).Y, 0.01, "not sent to its end, which lines up at 500")

	areas[0].SetAttr("style", "top: 340px")
	w.RunFrames(2)
	assert.InDelta(t, 340, d.Scroll(list).Y, 0.01, "its top went below the view's")

	d.SetScroll(list, geom.V2(0, 450))
	w.RunFrames(2)
	areas[0].SetAttr("style", "top: 320px")
	w.RunFrames(2)
	assert.InDelta(t, 450, d.Scroll(list).Y, 0.01, "still covered")
}

func TestAnAxisWhoseAreaIsGoneSnapsBesideTheOneKeptAndRests(t *testing.T) {
	d, w, list, areas := alikePage(`
#list { scroll-snap-type: both mandatory; }
.first { left: 100px; }
.left { left: 200px; top: 600px; scroll-snap-align: end; }
.right { scroll-snap-align: none; }
`)
	d.SetScroll(list, geom.V2(0, 450))
	w.RunFrames(2)
	require.Equal(t, geom.V2(0, 450), d.Scroll(list))

	areas[0].SetAttr("style", "left: 600px; top: 700px; scroll-snap-align: start none")
	w.RunFrames(2)
	assert.Equal(t, geom.V2(0, 700), d.Scroll(list), "no area across is seen with the one kept")

	areas[1].SetAttr("style", "left: 2000px; top: 2000px; scroll-snap-align: start")
	w.RunFrames(2)
	assert.Equal(t, geom.V2(0, 700), d.Scroll(list), "the next layout has nothing left to move")
}

func TestASnapStopAlwaysHoldsTheScrollThatPassesIt(t *testing.T) {
	p := newSnapPage(t, "#list { scroll-snap-type: y mandatory; } .it:nth-child(3) { scroll-snap-stop: always; }")
	p.doc.ScrollBy(p.list, geom.V2(0, 400))
	p.w.RunFrames(2)
	assert.InDelta(t, 120, p.at(), 0.01, "ScrollBy stops at the third item")
	p.doc.SetScroll(p.list, geom.V2(0, 0))
	p.doc.SetScroll(p.list, geom.V2(0, 400))
	p.w.RunFrames(2)
	assert.InDelta(t, 420, p.at(), 0.01, "SetScroll goes straight to the nearest, as scrollTo")
}

func TestASmoothScrollGlidesOnChromesCurve(t *testing.T) {
	p := newSnapPage(t, "#list { scroll-behavior: smooth; }")
	p.doc.SetScroll(p.list, geom.V2(0, 400))
	assert.Zero(t, p.at(), "it glides from where it was")
	// 400 points take √400 frames of 1/60s: a third of a second, twenty
	// frames of the World's step; the first frame starts it.
	p.w.RunFrames(11)
	curve := ease.CubicBezier(0.4, 0, 0, 1)
	assert.InDelta(t, 400*curve(0.5), p.at(), 0.5, "half way through its time")
	p.w.RunFrames(9)
	assert.Less(t, p.at(), float32(400))
	p.w.RunFrames(1)
	assert.InDelta(t, 400, p.at(), 0.01, "there in a third of a second")

	p.doc.ScrollIntoView(p.items[0])
	p.w.RunFrames(3)
	assert.Positive(t, p.at(), "ScrollIntoView glides too")
	p.w.RunFrames(30)
	assert.InDelta(t, 0, p.at(), 0.01)
}

func TestASmoothScrollGlidesToItsSnapPosition(t *testing.T) {
	p := newSnapPage(t, "#list { scroll-behavior: smooth; scroll-snap-type: y mandatory; }")
	p.doc.SetScroll(p.list, geom.V2(0, 200))
	p.w.RunFrames(40)
	assert.InDelta(t, 180, p.at(), 0.01)
}

func TestOfAreasLinedUpAlikeATwoAxisContainerSnapsToOneAlignedOnBoth(t *testing.T) {
	doc := usual.Document(css.CSS(`
#g { width: 100px; height: 100px; overflow: auto; scrollbar-width: none; scroll-snap-type: both mandatory; }
.room { position: relative; width: 600px; height: 600px; }
.a { position: absolute; width: 100px; height: 100px; container-type: scroll-state; }
#row { left: 0; top: 200px; width: 600px; scroll-snap-align: start none; }
#cell { left: 300px; top: 200px; scroll-snap-align: start; }
i { display: block; width: 1px; height: 1px; }
@container scroll-state(snapped: y) { i { width: 2px; } }
@container scroll-state(snapped: x) { i { height: 2px; } }
`))
	row, cell := html.Div(ui.ID("row"), ui.Class("a"), html.I()), html.Div(ui.ID("cell"), ui.Class("a"), html.I())
	g := html.Div(ui.ID("g"), html.Div(ui.Class("room"), row, cell))
	doc.Body().Append(g)
	win := platform.NewWindow(platform.Size(300, 300))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(2)
	doc.SetScroll(g, geom.V2(280, 210))
	w.RunFrames(2)
	assert.Equal(t, geom.V2(300, 200), doc.Scroll(g))
	mark := func(n *ui.Node) geom.Vec2 { b := doc.BorderBox(n.Children()[0]); return geom.V2(b.W, b.H) }
	assert.Equal(t, geom.V2(1, 1), mark(row), "the row, first at 200 on y, is aligned on y alone")
	assert.Equal(t, geom.V2(2, 2), mark(cell), "the cell at 200 too is snapped on both")
}

// newScatteredSnap is a 100×100 container snapping on both axes over a
// 600×600 room holding 50×50 areas at places, aligned by align.
func newScatteredSnap(t *testing.T, kind, align string, places ...geom.Vec2) (*ui.Document, *world.World, *ui.Node) {
	t.Helper()
	doc := usual.Document(css.CSS(`
#g { width: 100px; height: 100px; overflow: auto; scrollbar-width: none; scroll-snap-type: ` + kind + ` mandatory; }
.room { position: relative; width: 600px; height: 600px; }
.a { position: absolute; width: 50px; height: 50px; scroll-snap-align: ` + align + `; }
`))
	room := html.Div(ui.Class("room"))
	for _, at := range places {
		room.Append(html.Div(ui.Class("a"), css.Style(fmt.Sprintf("left: %gpx; top: %gpx", at.X, at.Y))))
	}
	g := html.Div(ui.ID("g"), room)
	doc.Body().Append(g)
	win := platform.NewWindow(platform.Size(300, 300))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(2)
	return doc, w, g
}

func TestARelativeScrollSnappedOnOneAxisStaysWhereItBeganOnTheOther(t *testing.T) {
	doc, w, g := newScatteredSnap(t, "x", "start", geom.V2(350, 100))
	doc.SetScroll(g, geom.V2(350, 0))
	w.RunFrames(2)
	doc.ScrollBy(g, geom.V2(60, 60))
	w.RunFrames(2)
	assert.Equal(t, geom.V2(350, 0), doc.Scroll(g), "x snaps back to its area, so y doesn't move")
	doc.ScrollBy(g, geom.V2(0, 120))
	w.RunFrames(2)
	assert.Equal(t, geom.V2(350, 120), doc.Scroll(g), "a scroll on y alone isn't snapped")
}

func TestARelativeScrollFindingNoAreaLandsWhereItWasSent(t *testing.T) {
	doc, w, g := newScatteredSnap(t, "both", "start", geom.V2(200, 300), geom.V2(350, 100))
	doc.SetScroll(g, geom.V2(350, 100))
	w.RunFrames(2)
	doc.ScrollBy(g, geom.V2(60, 60))
	w.RunFrames(2)
	assert.Equal(t, geom.V2(410, 160), doc.Scroll(g), "no area meets the snapport there on either axis")
	doc.ScrollBy(g, geom.V2(120, -40))
	w.RunFrames(2)
	assert.Equal(t, geom.V2(350, 100), doc.Scroll(g), "back where both axes find an area")
}

func TestTheFirstLayoutSnapsFollowingTheBlockAxis(t *testing.T) {
	doc, w, g := newScatteredSnap(t, "both", "start", geom.V2(150, 0), geom.V2(0, 200), geom.V2(30, 230))
	assert.Equal(t, geom.V2(0, 200), doc.Scroll(g), "laid out, the area found on y is kept")
	doc.SetScroll(g, geom.V2(0, 0))
	w.RunFrames(2)
	assert.Equal(t, geom.V2(150, 0), doc.Scroll(g), "a scrollTo keeps the axis whose area is the nearer")
}

func TestOverscrollBehaviorKeepsTheWheelFromTheScrollerRoundIt(t *testing.T) {
	for _, c := range []struct {
		sheet string
		outer bool
	}{{"", true}, {"#list { overscroll-behavior: contain; }", false}, {"#list { overscroll-behavior-y: none; }", false},
		{"#list { overscroll-behavior-x: contain; }", true}} {
		p := newSnapPage(t, c.sheet)
		p.doc.SetScroll(p.list, geom.V2(0, 1000))
		p.w.RunFrames(2)
		p.wheel(geom.V2(0, 1))
		p.w.RunFrames(14)
		assert.Equal(t, c.outer, p.doc.Scroll(p.outer).Y > 0, "%q: the outer box scrolled", c.sheet)
	}
}

func TestScrollStateAnswersSnappedAndScrolled(t *testing.T) {
	p := newSnapPage(t, `#list { scroll-snap-type: y mandatory; container-type: scroll-state; }
		.it { container-type: scroll-state; }
		@container scroll-state(snapped: y) { i { width: 2px; } }
		@container scroll-state(snapped: none) { i { height: 2px; } }
		.mk { width: 1px; height: 1px; }
		@container scroll-state(scrolled: bottom) { #mark { width: 3px; } }
		@container scroll-state(scrolled: top) { #mark { width: 4px; } }
		@container scroll-state(scrolled: none) { #mark { width: 5px; } }`)
	mark := html.Div(ui.ID("mark"), ui.Class("mk"))
	p.list.Append(mark)
	p.w.RunFrames(2)
	snapped := func() []float32 {
		var out []float32
		for _, l := range p.labels[:4] {
			out = append(out, p.doc.BorderBox(l).W+p.doc.BorderBox(l).H*10)
		}
		return out
	}
	assert.Equal(t, []float32{12, 21, 21, 21}, snapped(), "the first item is snapped at the first layout")
	assert.InDelta(t, 5, p.doc.BorderBox(mark).W, 0.01, "nothing scrolled by the user yet")
	p.doc.SetScroll(p.list, geom.V2(0, 70))
	p.w.RunFrames(2)
	assert.Equal(t, []float32{21, 12, 21, 21}, snapped(), "the second, once scrolled to it")
	assert.InDelta(t, 5, p.doc.BorderBox(mark).W, 0.01, "SetScroll is no relative scroll")
	p.doc.ScrollBy(p.list, geom.V2(0, 10))
	p.w.RunFrames(2)
	assert.InDelta(t, 3, p.doc.BorderBox(mark).W, 0.01, "ScrollBy down")
	p.wheel(geom.V2(0, -1))
	p.w.RunFrames(40)
	assert.InDelta(t, 4, p.doc.BorderBox(mark).W, 0.01, "the wheel up")
	require.Empty(t, p.doc.Warnings())
}
