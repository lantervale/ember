package svg_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

// TestThePointerIsOverAShape moves the pointer over a page: a shape is hovered as any element is, and
// the rules that read it show.
func TestThePointerIsOverAShape(t *testing.T) {
	d, picture, bars, rect := chart(`
		body { margin: 0; }
		.chart { box-sizing: content-box; padding: 4px; }
		.bar:hover { fill: red; }
		.bars:hover path { fill: blue; }
	`)
	win := platform.NewWindow(platform.Size(200, 200))
	win.Add(d)
	w := ember.New().AddEntities(win)
	w.RunFrames(1)
	at := func(x, y float32) geom.Vec2 {
		box := d.BorderBox(picture)

		return geom.V2(box.X+x, box.Y+y)
	}
	over := func(x, y float32) string {
		win.Input().SetMouse(at(x, y))
		w.RunFrames(2)

		return drawnFrom(t, picture)
	}
	hovered := func(n *ui.Node) bool { return dom.StateOf(n).Has(dom.Hover) }

	assert.NotContains(t, over(100, 100), "style=")

	shown := over(6, 18) // the rect alone: the picture is twice its size, from 4, 4
	assert.Same(t, rect, d.ElementAt(at(6, 18)))
	assert.Equal(t, []*ui.Node{rect, picture}, d.ElementsAt(at(6, 18))[:2])
	assert.Contains(t, shown, "fill: rgba(255,0,0,1)")
	assert.Contains(t, shown, "fill: rgba(0,0,255,1)", "by the group, which holds it")
	assert.True(t, hovered(rect) && hovered(bars) && hovered(picture))

	shown = over(2, 2) // in the padding
	assert.NotContains(t, shown, "rgba(255,0,0,1)")
	assert.True(t, hovered(picture))
	assert.False(t, hovered(rect) || hovered(bars))
}

// TestAShapeIsFoundPastWhatIsLent has the picture written with a symbol of another svg ahead of its
// own shapes.
func TestAShapeIsFoundPastWhatIsLent(t *testing.T) {
	mark := ofSVG("path", "d", "M0 0h4v4h-4z")
	symbol := ofSVG("symbol", "id", "mark")
	symbol.Append(mark)
	sheet := ofSVG("svg", "width", "0", "height", "0")
	sheet.Append(symbol)
	d, picture, bars, rect := chart("body { margin: 0 }")
	use := ofSVG("use", "href", "#mark", "x", "4", "y", "4")
	bars.Append(use)
	d.Body().Append(sheet)

	d.Layout(geom.V2(200, 200))
	box := d.BorderBox(picture)

	assert.Same(t, use, d.ElementAt(geom.V2(box.X+12, box.Y+12)))
	assert.Same(t, rect, d.ElementAt(geom.V2(box.X+2, box.Y+14)))
}

// TestThePointerFindsTheUseThatShowsACopy has a rule reach what a use shows, which is then written
// apart, after all that the svg holds: the use is what is pointed at, and what is under :hover.
func TestThePointerFindsTheUseThatShowsACopy(t *testing.T) {
	symbol := holding(ofSVG("symbol", "id", "mark"), ofSVG("path", "class", "ring", "d", "M0 0h4v4h-4z"))
	sheet := holding(ofSVG("svg", "style", "display: none"), symbol)
	d, picture, bars, rect := chart(`
		body { margin: 0; }
		.ring { fill: var(--ink, red); }
		use:hover { --ink: blue; }
	`)
	use := ofSVG("use", "href", "#mark", "x", "4", "y", "4")
	bars.Append(use)
	d.Body().Append(sheet)
	win := platform.NewWindow(platform.Size(200, 200))
	win.Add(d)
	w := ember.New().AddEntities(win)
	w.RunFrames(2)
	over := func(x, y float32) *ui.Node {
		box := d.BorderBox(picture)
		at := geom.V2(box.X+x, box.Y+y)
		win.Input().SetMouse(at)
		w.RunFrames(2)

		return d.ElementAt(at)
	}

	assert.Same(t, rect, over(2, 14))
	assert.Equal(t, []string{"fill: rgba(255,0,0,1)"}, shownByUses(t, picture))
	assert.Same(t, use, over(12, 12))
	assert.Equal(t, []string{"fill: rgba(0,0,255,1)"}, shownByUses(t, picture))
}
