package ui

import (
	"math"
	"strconv"
	"strings"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// resolvedByLayout is the property name of n as layout resolves it, false where its
// computed value stands: the grid tracks, insets, origins, and percentage margins
// and paddings of an element laid out. A transform is the language's to write, from
// transformed.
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
	parent := dom.ParentOf(n)
	if parent == nil {
		return false
	}
	outer := d.tree.Of[parent]
	return outer != nil && outer.Grid != nil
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
	border := dom.BorderBoxOf(n)

	return shown, geom.V2(border.W, border.H), true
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

// restyled works the styles out again before the frame does when anything of the
// page changed since they last were, a control's value included: a selector may have
// an element follow one below it or beside it. The changes counted since then are
// read first, as the page stays marked until it is laid out, and a script may read
// many values before that.
func (d *Document) restyled() {
	d.take()

	const own = dom.DirtyStyle | dom.DirtyTree | dom.DirtyState | dom.DirtyStyleText
	root := dom.Data(d.top()).Dirty
	below := root&dom.DirtyDescendant != 0 && d.styledAt != d.changesNow()
	if root&own != 0 || below || d.restated {
		d.style()
	}
}

// changesNow counts the changes to the nodes and to what styles them.
func (d *Document) changesNow() [2]uint64 {
	return [2]uint64{dom.Changes(), d.trans.Changes()}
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
	border := dom.BorderBoxOf(n)
	padding := geom.Rect{X: border.X + b.Border.Left, Y: border.Y + b.Border.Top,
		W: border.W - b.Border.Horizontal(), H: border.H - b.Border.Vertical()}
	margin := geom.Rect{X: border.X - b.Margin.Left, Y: border.Y - b.Margin.Top,
		W: border.W + b.Margin.Horizontal(), H: border.H + b.Margin.Vertical()}
	zoom := d.Zoom()

	return Boxes{Margin: d.shownAt(margin), Border: d.shownAt(border), Padding: d.shownAt(padding),
		Content: content, Scrollable: b.Content.Scale(zoom), Scrollbar: b.Scrollbar.Scale(zoom)}, true
}

// cssNone is the keyword none, as inspection writes it.
const cssNone = "none"
