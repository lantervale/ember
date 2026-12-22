package paint //nolint:testpackage // white-box: builds box trees by hand and reads the painter's own state

import (
	"testing"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/control"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestModalDialogsStackAboveEveryZIndexInShowModalOrder(t *testing.T) {
	first, second := &control.Dialog{}, &control.Dialog{}
	a := ctl(dom.Dialog, 100, 60)
	a.Style.Background, a.Style.Position, a.Style.ZAuto = red, computed.FixedPosition, true
	withBackdrop(a)
	b := ctl(dom.Dialog, 100, 60)
	b.Style.Background, b.Style.Position, b.Style.ZAuto = blue, computed.FixedPosition, true
	withBackdrop(b)
	high := el(0, 0, 50, 50, func(s *computed.Computed) {
		s.Background, s.Position, s.ZAuto, s.ZIndex = green, computed.Relative, false, 10
	})
	inA := el(0, 0, 40, 40, func(s *computed.Computed) {
		s.Background, s.Position, s.ZAuto, s.ZIndex = white, computed.Relative, false, 5
	})
	a.Append(inA)
	second.ShowModal()
	first.ShowModal()
	find := Controls(func(n *dom.Node) any {
		switch n {
		case a.Node:
			return second
		case b.Node:
			return first
		}
		return nil
	})
	r := newRecorder()
	Paint(r, tree(el(0, 0, 400, 300, nil, b, a, high)), find)
	var order []color.Color
	for _, o := range r.of("rect") {
		order = append(order, o.Color)
	}
	require.Len(t, order, 6)
	assert.Equal(t, []color.Color{green, backdrop, red, white, backdrop, blue}, order,
		"the page with its z-index 10 first; then a, opened modal first, its backdrop and its own stacking; then b over it")
	assert.Equal(t, geom.Rect{W: 400, H: 300}, r.of("rect")[1].Rect)
}

func TestAModalShownAgainPaintsOnTop(t *testing.T) {
	first, second := &control.Dialog{}, &control.Dialog{}
	a := ctl(dom.Dialog, 100, 60)
	a.Style.Background, a.Style.Position, a.Style.ZAuto = red, computed.FixedPosition, true
	withBackdrop(a)
	b := ctl(dom.Dialog, 100, 60)
	b.Style.Background, b.Style.Position, b.Style.ZAuto = blue, computed.FixedPosition, true
	withBackdrop(b)
	first.ShowModal()
	second.ShowModal()
	first.Close("")
	first.ShowModal()
	find := Controls(func(n *dom.Node) any {
		switch n {
		case a.Node:
			return first
		case b.Node:
			return second
		}
		return nil
	})
	r := newRecorder()
	Paint(r, tree(el(0, 0, 400, 300, nil, a, b)), find)
	var order []color.Color
	for _, o := range r.of("rect") {
		order = append(order, o.Color)
	}
	assert.Equal(t, []color.Color{backdrop, blue, backdrop, red}, order, "closed and shown modal again, the highest")
}

func TestTheTopLayerTakesThePointerOverAnyZIndex(t *testing.T) {
	dlg := ctl(dom.Dialog, 100, 60)
	dlg.Style.Background, dlg.Style.Position = white, computed.FixedPosition
	dlg.Style.ZAuto = true
	withBackdrop(dlg)
	m := &control.Dialog{}
	m.ShowModal()
	high := el(0, 0, 50, 50, func(s *computed.Computed) {
		s.Background, s.Position, s.ZAuto, s.ZIndex = green, computed.Relative, false, 10
	})
	find := Controls(func(n *dom.Node) any {
		if n == dlg.Node {
			return m
		}
		return nil
	})
	root := el(0, 0, 400, 300, nil, dlg, high)
	assert.Same(t, dlg, HitTest(tree(root), geom.V2(20, 20), find), "the dialog, over the z-index 10 box")
	assert.Same(t, dlg, HitTest(tree(root), geom.V2(5, 5), find),
		"and its backdrop, over the corner of the box it leaves bare")
}

// withBackdrop gives the dialog box b a ::backdrop box over the tests'
// 400×300 viewport, in the backdrop colour, as layout places it: against
// the viewport, among b's children.
func withBackdrop(b *box.Box) {
	g := dom.NewGenerated(b.Node, dom.Backdrop)
	bd := el(-b.Pos.X, -b.Pos.Y, 400, 300, func(s *computed.Computed) {
		s.Background, s.Position, s.Overlay = backdrop, computed.FixedPosition, "auto"
	})
	bd.Kind, bd.Node = box.Element, g
	bd.Parent = b
	b.Children = append([]*box.Box{bd}, b.Children...)
}

// TestABackdropIsABoxOfItsOwnUnderItsElement paints the backdrop where its
// style puts it, in its own colour and opacity, under its dialog and over
// the page, the dialog's opacity none of its.
func TestABackdropIsABoxOfItsOwnUnderItsElement(t *testing.T) {
	m := &control.Dialog{}
	m.ShowModal()
	d := ctl(dom.Dialog, 100, 60)
	d.Style.Background, d.Style.Position, d.Style.ZAuto, d.Style.Opacity = red, computed.FixedPosition, true, 0.5
	withBackdrop(d)
	bd := d.Children[0]
	bd.Pos, bd.Size = geom.V2(90, 40), geom.V2(20, 10)
	bd.Style.Background = green
	page := el(0, 0, 400, 300, bg(blue), d)

	r := newRecorder()
	Paint(r, tree(page), Controls(func(*dom.Node) any { return m }))

	fills := r.of("rect")
	require.Len(t, fills, 3)
	assert.Equal(t, []color.Color{blue, green, color.RGBA(1, 0, 0, 0.5)},
		[]color.Color{fills[0].Color, fills[1].Color, fills[2].Color}, "the page, the backdrop, the dialog")
	assert.Equal(t, geom.Rect{X: 100, Y: 50, W: 20, H: 10}, fills[1].Rect, "where its box stands")

	bd.Style.Visible = false
	r = newRecorder()
	Paint(r, tree(page), Controls(func(*dom.Node) any { return m }))
	assert.Len(t, r.of("rect"), 2, "a hidden backdrop draws nothing")
}

// TestTheTopLayerPaintsWhateverItsAncestorsAre paints a modal dialog
// opened first, nested in one opened later, under it, and one under a
// parent of opacity 0 at all: the top layer is in show order, free of its
// ancestors, as Chrome.
func TestTheTopLayerPaintsWhateverItsAncestorsAre(t *testing.T) {
	first := &control.Dialog{}
	second := &control.Dialog{}
	hidden := &control.Dialog{}
	inner := topDialog(50, red)
	outer := topDialog(100, blue)
	outer.Append(inner)
	faded := topDialog(30, green)
	parent := el(200, 0, 50, 50, func(s *computed.Computed) { s.Opacity = 0 }, faded)
	first.ShowModal()
	second.ShowModal()
	hidden.ShowModal()
	find := Controls(func(n *dom.Node) any {
		switch n {
		case inner.Node:
			return first
		case outer.Node:
			return second
		case faded.Node:
			return hidden
		}
		return nil
	})

	r := newRecorder()
	Paint(r, tree(el(0, 0, 400, 300, nil, outer, parent)), find)

	assert.Equal(t, []color.Color{red, blue, green}, rectColours(r),
		"the inner dialog, shown first, under the outer one; the faded parent's dialog drawn whole")
	assert.Equal(t, geom.Rect{X: 210, Y: 10, W: 30, H: 30}, r.of("rect")[2].Rect, "where its box stands")
}

// TestATreeWithNoTopLayerIsNotWalkedForOne marks a tree with no top layer,
// as the Document does while no modal dialog nor popover is open: paint
// looks for none, so a box it would have lifted out stays where it is.
func TestATreeWithNoTopLayerIsNotWalkedForOne(t *testing.T) {
	m := &control.Dialog{}
	m.ShowModal()
	faded := topDialog(30, green)
	parent := el(200, 0, 50, 50, func(s *computed.Computed) { s.Opacity = 0 }, faded)
	page := tree(el(0, 0, 400, 300, nil, parent))
	find := Controls(func(*dom.Node) any { return m })

	r := newRecorder()
	Paint(r, page, find)
	require.Len(t, r.of("rect"), 1, "walked: the dialog lifted out of its faded parent")

	page.NoTopLayer = true
	r = newRecorder()
	Paint(r, page, find)
	assert.Empty(t, r.of("rect"), "not walked: nothing lifted out")
}

// topDialog is a dialog box of the top layer, size wide and high, in
// colour c.
func topDialog(size float32, c color.Color) *box.Box {
	d := ctl(dom.Dialog, size, size)
	d.Style.Background = c
	d.Style.Position = computed.FixedPosition
	d.Style.ZAuto = true

	return d
}

// rectColours are the colours of the rectangles r drew, in order.
func rectColours(r *recorder) []color.Color {
	var out []color.Color
	for _, o := range r.of("rect") {
		out = append(out, o.Color)
	}
	return out
}
