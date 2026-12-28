package layout_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/box"
)

// TestBoxesFollowTheirScrolledAnchor checks the places Chrome gives boxes
// whose anchor a scroller holds once it scrolled; headless Chrome's
// capture runs no frame after the scroll, which is when Chrome moves
// them, so the numbers are Chrome's as a page shows them.
func TestBoxesFollowTheirScrolledAnchor(t *testing.T) {
	const page = `body { margin: 0; position: relative; height: 560px }
.sc { margin: 30px; width: 300px; height: 150px; overflow: auto; border: 2px solid }
.tall { height: 600px; width: 600px; padding-top: 120px }
.a { width: 80px; height: 40px; margin-left: 90px; anchor-name: --a }
.p { position: absolute; position-anchor: --a; width: 50px; height: 30px }`
	el := func(class, style string, kids ...ui.Arg) *ui.Node {
		return html.Div(append([]ui.Arg{ui.Class(strings.Fields(class)...), css.Style(style)}, kids...)...)
	}
	size := geom.V2(800, 600)
	scrolled := func(by geom.Vec2, positioned ...*ui.Node) {
		sc := el("sc", "", el("tall", "", el("a", "")))
		d := usual.Document(css.Stylesheet(fstest.MapFS{"page.css": {Data: []byte(page)}}, "page.css"))
		d.Body().Append(append([]*ui.Node{sc}, positioned...)...)
		d.Layout(size)
		d.SetScroll(sc, by)
		d.Layout(size)
	}
	below := el("p", "top: anchor(bottom); left: anchor(right)")
	above := el("p", "position-area: top")
	fixed := el("p", "position: fixed; bottom: anchor(top); right: anchor(left)")
	scrolled(geom.V2(40, 70), below, above, fixed)
	assert.Equal(t, geom.Rect{X: 162, Y: 122, W: 50, H: 30}, dom.BorderBoxOf(below))
	assert.Equal(t, geom.Rect{X: 97, Y: 52, W: 50, H: 30}, dom.BorderBoxOf(above))
	assert.Equal(t, geom.Rect{X: 32, Y: 52, W: 50, H: 30}, dom.BorderBoxOf(fixed))

	flips := el("p", "bottom: anchor(top); left: anchor(left); position-try-fallbacks: flip-block")
	scrolled(geom.V2(0, 100), flips)
	assert.Equal(t, geom.Rect{X: 122, Y: 92, W: 50, H: 30}, dom.BorderBoxOf(flips),
		"flipped below the anchor the scroll lifted")
}

func TestPositionVisibilityHidesTheBox(t *testing.T) {
	const page = `body { margin: 0 }
.sc { width: 200px; height: 100px; overflow: auto }
.tall { height: 600px }
.a { width: 80px; height: 40px; margin-top: 20px; anchor-name: --a }
.p { position: absolute; position-anchor: --a; top: anchor(bottom); left: anchor(left); width: 50px; height: 30px }`
	el := func(class, style string, kids ...ui.Arg) *ui.Node {
		return html.Div(append([]ui.Arg{ui.Class(strings.Fields(class)...), css.Style(style)}, kids...)...)
	}
	sc := el("sc", "", el("tall", "", el("a", "")))
	visible := el("p", "")
	always := el("p", "position-visibility: always")
	overflowing := el("p", "position-visibility: no-overflow; top: anchor(top); width: 900px")
	fits := el("p", "position-visibility: no-overflow")
	d := usual.Document(css.Stylesheet(fstest.MapFS{"page.css": {Data: []byte(page)}}, "page.css"))
	d.Body().Append(sc, visible, always, overflowing, fits)
	size := geom.V2(800, 600)
	d.Layout(size)
	hidden := func(n *ui.Node) bool { b, _ := dom.Data(n).Placed.(*box.Box); return b.Discarded }
	assert.False(t, hidden(visible), "its anchor in view")
	assert.True(t, hidden(overflowing), "wider than the page")
	assert.False(t, hidden(fits))

	d.SetScroll(sc, geom.V2(0, 200))
	d.Layout(size)
	assert.True(t, hidden(visible), "anchor-visible, its anchor scrolled away")
	assert.False(t, hidden(always))
}

// TestAnchorsFollowTheScrollTheDefaultAnchorShares scrolls two scrollers one in
// the other, the default anchor in the inner one and the anchor the insets read
// in the outer one: an inset follows a scroll along an axis only where its
// anchor and the default anchor have the same nearest scroll container there,
// and no scroll at all without a default anchor, as Chrome 158 and CSS Anchor
// Positioning's scroll compensation.
func TestAnchorsFollowTheScrollTheDefaultAnchorShares(t *testing.T) {
	const page = `body { margin: 0 }
.sc { position: relative; width: 200px; height: 200px; overflow: scroll }
.sp { width: 500px; height: 500px }
.a, .p { width: 10px; height: 10px }
.a { position: absolute; top: 100px; left: 100px }
.p { position: fixed }`
	el := func(class, style string, kids ...ui.Arg) *ui.Node {
		return html.Div(append([]ui.Arg{ui.Class(strings.Fields(class)...), css.Style(style)}, kids...)...)
	}
	size := geom.V2(800, 600)
	at := func(n *ui.Node) geom.Vec2 {
		b := dom.BorderBoxOf(n)
		return geom.V2(b.X, b.Y)
	}
	scrolled := func(inner string, popups ...*ui.Node) {
		in := el("sc", inner, el("sp", ""), el("a", "anchor-name: --default"))
		out := el("sc", "", in, el("sp", ""), el("a", "anchor-name: --target"))
		d := usual.Document(css.Stylesheet(fstest.MapFS{"page.css": {Data: []byte(page)}}, "page.css"))
		d.Body().Append(append([]*ui.Node{out}, popups...)...)
		d.Layout(size)
		d.SetScroll(out, geom.V2(50, 50))
		d.SetScroll(in, geom.V2(5, 5))
		d.Layout(size)
	}
	other := el("p", "position-anchor: --default; top: anchor(--target top); left: anchor(--target left)")
	mixed := el("p", "position-anchor: --default; top: anchor(top); left: anchor(--target left)")
	alone := el("p", "top: anchor(--target top); left: anchor(--target left)")
	own := el("p", "position-anchor: --default; top: anchor(top); left: anchor(left)")

	scrolled("", other, mixed, alone, own)
	assert.Equal(t, geom.V2(100, 100), at(other), "the anchors' nearest scrollers differ: no scroll followed")
	assert.Equal(t, geom.V2(100, 45), at(mixed), "the default anchor's own inset follows both scrollers")
	assert.Equal(t, geom.V2(100, 100), at(alone), "no default anchor: no scroll followed")
	assert.Equal(t, geom.V2(45, 45), at(own), "the default anchor follows both scrollers")

	scrolled("overflow-x: clip", other, mixed)
	assert.Equal(t, geom.V2(50, 100), at(other), "across, the inner one clips: both anchors share the outer one")
	assert.Equal(t, geom.V2(50, 45), at(mixed))
}

// TestAScrollNeverGrowsTheOverflowItScrollsThrough anchors a tall box to a
// sticky anchor in a scroller: the anchored box follows the anchor stuck to
// the top as the scroller scrolls, but counts in the scrollable overflow
// where its layout stood before, as Chrome, so the scroll height stays.
func TestAScrollNeverGrowsTheOverflowItScrollsThrough(t *testing.T) {
	const page = `body { margin: 0 }
.sc { position: relative; width: 300px; height: 200px; overflow-y: auto }
.a { position: sticky; top: 0; width: 10px; height: 10px; anchor-name: --foo }
.p { position: absolute; position-anchor: --foo; position-area: bottom right; width: 16px; height: 300px }`
	el := func(class string, kids ...ui.Arg) *ui.Node {
		return html.Div(append([]ui.Arg{ui.Class(class)}, kids...)...)
	}
	size := geom.V2(800, 600)
	tall := el("p")
	sc := el("sc", el("a"), tall)
	d := usual.Document(css.Stylesheet(fstest.MapFS{"page.css": {Data: []byte(page)}}, "page.css"))
	d.Body().Append(sc)
	d.Layout(size)
	before, _ := d.BoxesOf(sc)
	assert.Equal(t, float32(310), before.Scrollable.Y, "the anchor and the box below it")

	d.SetScroll(sc, geom.V2(0, 110))
	d.Layout(size)
	d.SetScroll(sc, geom.V2(0, 110))
	d.Layout(size)

	after, _ := d.BoxesOf(sc)
	assert.Equal(t, float32(310), after.Scrollable.Y, "the scroll height stays")
	assert.Equal(t, float32(10), d.BorderBox(tall).Y, "the box follows its anchor stuck to the top of the scroller")
}
