package ui

import (
	"math"
	"strconv"
	"strings"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/css"
)

// MatchedRules is what the cascade found for the element n at the last
// frame, the strongest first: the rules of the sheets that match it,
// ember's own among them, its style attribute and its presentational
// attributes, each with its sheet, where it opens there, the @media
// rules and the layer it stands in, and its declarations, those a
// stronger one overrides marked. It is for tools that show a screen's
// styles; it works the cascade of n out again, so ask it for the
// element looked at, never for a tree every frame. Empty for a text
// node and for an element not yet styled.
func (d *Document) MatchedRules(n *Node) []css.Match {
	d.take()
	return css.Inspect(d.trans.Element(n)).Matched()
}

// ComputedStyle is every property of the element n after the cascade,
// by name, its custom properties last: the value its winning
// declaration gives it with var() replaced and lengths in px, its
// parent's where it inherits, the initial value otherwise. Keywords,
// colours and percentages stay as written: what layout made of them is
// in BoxesOf, but for the values layout resolves, as ComputedValue
// gives them. As MatchedRules, it is for tools, and costs the cascade
// of n and of its ancestors. A change of n or of an element above it
// since the last frame, a class on the root redefining a custom
// property, is seen at once, as a browser's getComputedStyle sees it.
func (d *Document) ComputedStyle(n *Node) []css.Property {
	d.restyleFor(n)
	props := css.Inspect(d.trans.Element(n)).Computed()
	for i, p := range props {
		if v, ok := d.resolvedValue(n, p.Name); ok {
			props[i].Value = v
		}
	}
	return props
}

// ComputedValue is one property of ComputedStyle, false for a name that
// is no longhand of the subset or custom property of n. A property that
// does not inherit costs the cascade of n alone.
//
// grid-template-columns and grid-template-rows of a grid container laid
// out are its tracks as the last layout sized them, implicit ones too, in
// px with the names its track list gives their lines, as Chrome's
// getComputedStyle resolves them; a laid out element's transform has its
// percentages resolved against its border box; a positioned element's
// top, right, bottom and left are in pixels as CSSOM resolves them
// (resolvedInset).
func (d *Document) ComputedValue(n *Node, name string) (string, bool) {
	d.restyleFor(n)
	if v, ok := d.resolvedValue(n, name); ok {
		return v, true
	}
	return css.Inspect(d.trans.Element(n)).ComputedValue(name)
}

// ComputedValueBeforeLayout is ComputedValue as the cascade computes it,
// before layout resolves it: a transform's functions with their
// percentages, an inset auto under position-area, a margin's
// percentage, as Typed OM's computedStyleMap reads them.
func (d *Document) ComputedValueBeforeLayout(n *Node, name string) (string, bool) {
	d.restyleFor(n)
	return css.Inspect(d.trans.Element(n)).ComputedValue(name)
}

// resolvedValue is the property name of n as layout resolves it, false
// where its computed value stands: the grid tracks, transform, insets,
// origins, and percentage margins and paddings of an element laid out.
func (d *Document) resolvedValue(n *Node, name string) (string, bool) {
	if name == "transform" {
		return d.resolvedTransform(n)
	}

	return d.resolvedByLayout(n, name)
}

// resolvedByLayout is resolvedValue but for a transform, whose functions the
// language writes.
func (d *Document) resolvedByLayout(n *Node, name string) (string, bool) {
	switch name {
	case "grid-template-columns", "grid-template-rows":
		return d.resolvedTracks(n, name == "grid-template-columns")
	case propTransformOrigin, propPerspectiveOrigin:
		return d.resolvedOrigin(n, name)
	}
	if v, ok := d.resolvedBoxSide(n, name); ok {
		return v, true
	}
	return d.resolvedInset(n, name)
}

// inGrid reports whether n is laid out in its parent's grid: a grid container is a
// subgrid only there.
func (d *Document) inGrid(n *Node) bool {
	parent := n.Parent()
	if parent == nil {
		return false
	}
	outer := d.tree.Of[parent]
	return outer != nil && outer.Grid != nil
}

// resolvedTransform is a laid out element's transform with its
// percentages resolved against its border box, as Chrome's
// getComputedStyle resolves them; false for an element without a box.
func (d *Document) resolvedTransform(n *Node) (string, bool) {
	shown, size, hasBox := d.transformed(n)
	if !hasBox {
		return "", false
	}

	return css.TransformAt(shown, size), true
}

// transformed is the style n shows with and the size of its border box; false for
// an element without a box.
func (d *Document) transformed(n *Node) (*computed.Computed, geom.Vec2, bool) {
	if d.tree == nil || d.tree.Of[n] == nil {
		return nil, geom.Vec2{}, false
	}
	shown := dom.Data(n).Shown
	if shown == nil {
		shown = dom.Data(n).Style
	}
	if shown == nil {
		return nil, geom.Vec2{}, false
	}
	border := n.Box()

	return shown, geom.V2(border.W, border.H), true
}

// ComputedPseudoValue is ComputedValue for the pseudo-element pseudo of
// the element n, named without its colons, as getComputedStyle(n,
// "::marker") reads it: what its own rules give the longhands it takes,
// the others n's where they inherit, initial otherwise. False for a
// pseudo-element ui does not know, a shorthand and a custom property.
func (d *Document) ComputedPseudoValue(n *Node, pseudo, name string) (string, bool) {
	d.restyleFor(n)
	return css.Inspect(d.trans.Element(n)).PseudoValue(pseudo, name)
}

// resolvedTracks is the used value of a laid out grid container's columns or rows; false
// for any other element, and for a subgrid's axis. A grid container's subgrid axis is none,
// its used value, where its parent is no grid; an element that is no grid keeps its own.
func (d *Document) resolvedTracks(n *Node, columns bool) (string, bool) {
	if d.tree == nil {
		return "", false
	}
	b := d.tree.Of[n]
	if b == nil || b.Style == nil {
		return "", false
	}
	subgrid := b.Style.Subgrid.Height
	if columns {
		subgrid = b.Style.Subgrid.Width
	}
	if subgrid && b.Grid != nil && !d.inGrid(n) {
		return cssNone, true
	}
	if b.Grid == nil {
		return "", false
	}
	axis := b.Grid.Rows
	if columns {
		if b.Style.Subgrid.Width {
			return "", false
		}
		axis = b.Grid.Columns
	} else if b.Style.Subgrid.Height {
		return "", false
	}
	if len(axis.Sizes) == 0 {
		return cssNone, true
	}
	var parts []string
	names := func(line int) {
		if i := line - axis.Implicit; i >= 0 && i < len(axis.Names) && len(axis.Names[i]) > 0 {
			parts = append(parts, "["+strings.Join(axis.Names[i], " ")+"]")
		}
	}
	for i, size := range axis.Sizes {
		names(i)
		parts = append(parts, trackPixels(size))
	}
	names(len(axis.Sizes))
	return strings.Join(parts, " "), true
}

// trackPixels writes a track's size as Chrome does: in its 1/64 px layout units, to six
// significant digits.
func trackPixels(size float32) string {
	v := math.Floor(float64(size)*64+0.01) / 64
	s := strconv.FormatFloat(v, 'g', 6, 64)
	if strings.Contains(s, "e") {
		s = strconv.FormatFloat(v, 'f', -1, 64)
	}
	return s + "px"
}

// restyleFor works the styles out again before the frame does when n,
// or an element above it, which n inherits from, changed since they last
// were.
func (d *Document) restyleFor(n *Node) {
	d.take()
	for a := n; a != nil; a = a.Parent() {
		if dom.Data(a).Dirty&(dom.DirtyStyle|dom.DirtyTree|dom.DirtyState) != 0 {
			d.style()
			return
		}
	}
}

// Boxes are the four boxes of an element, each inside the one before,
// and what scrolls in its padding box: the size of its scrollable
// overflow, what overflows its start included, and the room its
// scrollbars take along its right and bottom padding edges.
type Boxes struct {
	Margin, Border, Padding, Content geom.Rect
	Scrollable, Scrollbar            geom.Vec2
}

// BoxesOf is n's margin, border, padding and content boxes in the space
// BoxOf answers in, Content being BoxOf's own; false while n isn't laid
// out or isn't shown.
func (d *Document) BoxesOf(n *Node) (Boxes, bool) {
	content, ok := d.BoxOf(n)
	if !ok {
		return Boxes{}, false
	}
	b := d.tree.Of[n]
	border := n.Box()
	padding := geom.Rect{X: border.X + b.Border.Left, Y: border.Y + b.Border.Top,
		W: border.W - b.Border.Horizontal(), H: border.H - b.Border.Vertical()}
	margin := geom.Rect{X: border.X - b.Margin.Left, Y: border.Y - b.Margin.Top,
		W: border.W + b.Margin.Horizontal(), H: border.H + b.Margin.Vertical()}
	zoom := d.Zoom()

	return Boxes{Margin: d.toWindow(margin), Border: d.toWindow(border), Padding: d.toWindow(padding),
		Content: content, Scrollable: b.Content.Scale(zoom), Scrollbar: b.Scrollbar.Scale(zoom)}, true
}

// cssNone is the keyword none, as inspection writes it.
const cssNone = "none"
