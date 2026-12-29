package ui

import (
	"fmt"
	"testing"
	"testing/fstest"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/platform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func placedRight(t *testing.T, d *Document) {
	t.Helper()
	for n, b := range d.tree.Of {
		require.Equal(t, b.Rect(), d.BorderBox(n), "%s", dom.TagOf(n))
	}
}

func scrollingList(rows int) (*Document, *Node, []*Node, *Node) {
	sheet := fstest.MapFS{"a.css": {Data: []byte(`
		#list { overflow: auto; height: 100px; width: 200px; }
		.row { height: 20px; }
		.sticky { position: sticky; top: 0; height: 10px; }
		.abs { position: absolute; left: 3px; top: 4px; width: 5px; height: 5px; }`)}}
	list := Div(ID("list"), Div(Class("sticky")))
	var items []*Node
	for i := range rows {
		r := Div(Class("row"), Text(fmt.Sprint("row ", i)), Span(Class("abs")))
		items = append(items, r)
		list.Append(r)
	}
	outside := Div(Text("outside"), Div(styleText("display: none"), Span(Text("hidden"))),
		Div(styleText("display: contents"), Span(Text("contents"))))
	d := usualDocument(sheetFile(sheet, "a.css"))
	d.Body().Append(outside, Div(styleText("position: relative"), list))
	return d, list, items, outside
}

func TestLayoutPlacesEveryNodeAtItsBox(t *testing.T) {
	d, _, _, _ := scrollingList(20)
	d.Layout(geom.V2(300, 200))
	placedRight(t, d)
}

func TestAScrollMovesTheBoxesAndTouchesNoNode(t *testing.T) {
	d, list, items, _ := scrollingList(20)
	d.Layout(geom.V2(300, 200))
	top, placed := d.BorderBox(items[0]).Y, d.placed

	dom.Data(list).SetScroll(geom.V2(0, 60))
	d.Layout(geom.V2(300, 200))

	assert.Equal(t, placed, d.placed)
	assert.InDelta(t, top-60, d.BorderBox(items[0]).Y, 0.01)
	placedRight(t, d)
}

func TestAQuietFrameTouchesNoNode(t *testing.T) {
	d, _, _, _ := scrollingList(20)
	d.Layout(geom.V2(300, 200))
	placed := d.placed
	d.Layout(geom.V2(300, 200))
	assert.Equal(t, placed, d.placed)
}

func TestAHiddenNodeLosesItsRect(t *testing.T) {
	d, _, _, outside := scrollingList(3)
	shown := Span(Text("shown"))
	outside.Append(shown)
	d.Layout(geom.V2(300, 200))
	require.Positive(t, d.BorderBox(shown).W)

	shown.SetAttr("style", "display: none")
	d.Layout(geom.V2(300, 200))
	assert.Equal(t, geom.Rect{}, d.BorderBox(shown))
	placedRight(t, d)
}

func TestARemovedNodeLosesItsBox(t *testing.T) {
	d, _, items, outside := scrollingList(3)
	d.Layout(geom.V2(300, 200))
	require.Positive(t, d.BorderBox(items[1]).W)

	items[1].Remove()
	outside.SetText("replaced")
	d.Layout(geom.V2(300, 200))

	assert.Equal(t, geom.Rect{}, d.BorderBox(items[1]))
	placedRight(t, d)
}

func TestWhatAHiddenElementHoldsLosesItsBox(t *testing.T) {
	inner := Span(Text("inner"))
	inline := Span(Text("inline"))
	wrap := Div(inner)
	d := usualDocument()
	d.Body().Append(wrap, P(Text("a "), inline))
	d.Layout(geom.V2(300, 200))
	require.Positive(t, d.BorderBox(inner).W)
	require.Positive(t, d.BorderBox(inline).W)

	wrap.SetAttr("style", "display: none")
	inline.SetAttr("style", "display: none")
	d.Layout(geom.V2(300, 200))
	assert.Equal(t, geom.Rect{}, d.BorderBox(inner), "under a hidden block")
	assert.Equal(t, geom.Rect{}, d.BorderBox(inline), "a hidden inline element")
}

func TestAnotherDeviceLaysNothingOutAgainUnlessAStyleReadsIt(t *testing.T) {
	run := func(css string) (*Document, *Node, func()) {
		p := P(Text("a paragraph"))
		d := usualDocument(sheetText(css))
		d.Body().Append(p)
		for range 50 {
			d.Body().Append(P(Text("another")))
		}
		win := platform.NewWindow(platform.Size(300, 200))
		win.Add(d)
		w := ember.New().AddEntities(win)
		w.RunFrames(4)
		return d, p, func() {
			win.Input().SetMouse(geom.V2(150, 190))
			w.RunFrames(3)
		}
	}
	d, p, mouse := run(`p { height: 20px }`)
	placed, height := d.placed, d.BorderBox(p).H
	mouse()
	device, _ := d.HTML().Attr("data-input-device")
	require.Equal(t, "mouse", device)
	assert.Equal(t, placed, d.placed, "no style reads the device: nothing is laid out again")
	assert.InDelta(t, height, d.BorderBox(p).H, 0.01)

	d, p, mouse = run(`p { height: 20px } [data-input-device="mouse"] p { height: 30px }`)
	placed = d.placed
	mouse()
	assert.Greater(t, d.placed, placed, "a style that reads it lays out what it changed")
	assert.InDelta(t, 30, d.BorderBox(p).H, 0.01)
}
