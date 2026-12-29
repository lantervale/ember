package ui

import (
	"math"
	"strconv"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// insetSides are top, right, bottom and left by name, in the order of a
// style.Sides.
//
//nolint:gochecknoglobals // lookup table
var insetSides = map[string]int{"top": 0, "right": 1, "bottom": 2, "left": 3}

// resolvedInset is top, right, bottom or left of a positioned element laid
// out, as CSSOM's resolved value has it and Chrome writes it: in pixels,
// percentages of the containing block resolved; an auto side of a box
// positioned relatively the negation of the side across, of one
// positioned absolutely where layout placed it, of a sticky one auto.
// False for a static element and one without a box.
func (d *Document) resolvedInset(n *Node, name string) (string, bool) {
	side, ok := insetSides[name]
	if !ok || d.tree == nil || d.tree.Of[n] == nil {
		return "", false
	}
	if _, shown := d.BoxOf(n); !shown {
		return "", false
	}
	st := dom.Data(n).Style
	if st == nil {
		return "", false
	}

	insets := sidesOf(st.Inset)
	own := insets[side]
	across := insets[(side+2)%4]
	switch st.Position {
	case computed.Relative:
		ref := d.contentSize(dom.ParentOf(n))
		return relativeInset(own, across, along(ref, side)), true
	case computed.Sticky:
		if own.Kind == computed.Auto {
			return "auto", true
		}
		ref := d.contentSize(dom.ParentOf(n))
		return pixelsOf(own.At(along(ref, side))), true
	case computed.Absolute, computed.FixedPosition:
		return d.placedInset(n, st, side, own, across), true
	case computed.Static:
	}
	return "", false
}

// optionLength is the inset, size or margin name of the position option n's anchors
// placed it by, false where its own declarations stand.
func (d *Document) optionLength(n *Node, name string) (computed.Length, bool) {
	if d.tree == nil {
		return computed.Length{}, false
	}
	b := d.tree.Of[n]
	if b == nil || b.Option == nil {
		return computed.Length{}, false
	}

	return b.Option.Length(name)
}

func sidesOf(s computed.Sides[computed.Length]) [4]computed.Length {
	return [4]computed.Length{s.Top, s.Right, s.Bottom, s.Left}
}

// along is the size of ref a side's percentages are of: its height for
// top and bottom, its width for left and right.
func along(ref geom.Vec2, side int) float32 {
	if side%2 == 0 {
		return ref.Y
	}
	return ref.X
}

// relativeInset is a relatively positioned box's side: its own, else the
// negation of the side across, else nothing.
func relativeInset(own, across computed.Length, ref float32) string {
	switch {
	case own.Kind != computed.Auto:
		return pixelsOf(own.At(ref))
	case across.Kind != computed.Auto:
		return pixelsOf(-across.At(ref))
	}
	return "0px"
}

// placedInset is an absolutely or fixed positioned box's side: as given
// when the side across is given too, else how far layout placed its
// margin box from its containing block's padding box.
func (d *Document) placedInset(n *Node, st *computed.Computed, side int, own, across computed.Length) string {
	block := d.paddingBox(d.containingBlock(n, st))
	if own.Kind != computed.Auto && across.Kind != computed.Auto {
		ref := along(geom.V2(block.W, block.H), side)
		return pixelsOf(own.At(ref))
	}

	margin := d.marginBox(n)
	gaps := [4]float32{
		margin.Y - block.Y,
		block.X + block.W - (margin.X + margin.W),
		block.Y + block.H - (margin.Y + margin.H),
		margin.X - block.X,
	}
	return pixelsOf(gaps[side])
}

// containingBlock is the element whose padding box holds an absolutely or
// fixed positioned n: its nearest positioned ancestor, or one holding
// fixed boxes for a fixed n; nil for the viewport.
func (d *Document) containingBlock(n *Node, st *computed.Computed) *Node {
	for p := dom.ParentOf(n); p != nil; p = dom.ParentOf(p) {
		ps := dom.Data(p).Style
		if ps == nil || ps.Display == computed.Contents || d.tree.Of[p] == nil {
			continue // one of display: contents has no box to hold another in
		}
		if ps.HoldsFixed() {
			return p
		}
		if st.Position == computed.Absolute && ps.HoldsAbsolute() {
			return p
		}
	}
	return nil
}

// paddingBox is the padding box of n in layout's space, the viewport's
// for nil.
func (d *Document) paddingBox(n *Node) geom.Rect {
	if n == nil {
		return geom.Rect{W: d.viewport.W, H: d.viewport.H}
	}
	b := d.tree.Of[n]
	r := dom.BorderBoxOf(n)
	return geom.Rect{
		X: r.X + b.Border.Left,
		Y: r.Y + b.Border.Top,
		W: r.W - b.Border.Left - b.Border.Right,
		H: r.H - b.Border.Top - b.Border.Bottom,
	}
}

// contentSize is the size of n's content box, the viewport's for nil.
func (d *Document) contentSize(n *Node) geom.Vec2 {
	if n == nil || d.tree.Of[n] == nil {
		return geom.V2(d.viewport.W, d.viewport.H)
	}
	b := d.tree.Of[n]
	padding := d.paddingBox(n)
	w := padding.W - b.Padding.Left - b.Padding.Right
	h := padding.H - b.Padding.Top - b.Padding.Bottom
	return geom.V2(w, h)
}

// marginBox is n's margin box in layout's space.
func (d *Document) marginBox(n *Node) geom.Rect {
	b := d.tree.Of[n]
	r := dom.BorderBoxOf(n)
	return geom.Rect{
		X: r.X - b.Margin.Left,
		Y: r.Y - b.Margin.Top,
		W: r.W + b.Margin.Horizontal(),
		H: r.H + b.Margin.Vertical(),
	}
}

// pixelsOf is v in pixels to a thousandth, the noise layout's sums leave
// in a length taken off: 20.7px, not 20.700012px.
func pixelsOf(v float32) string {
	rounded := math.Round(float64(v)*1000) / 1000
	return strconv.FormatFloat(rounded, 'f', -1, 64) + "px"
}
