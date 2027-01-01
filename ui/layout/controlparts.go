package layout

import (
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// partKind is the box of its own a control lays its ::before and ::after
// out round, as Chrome's shadow tree does.
type partKind uint8

const (
	noPart partKind = iota
	// innerPart is a progress's or a meter's inner element: a block as
	// tall as the control's content box, between the lines of its
	// ::before and its ::after.
	innerPart
	// sliderPart is a range's slider container, taking the room its
	// ::before and its ::after leave in the row they make.
	sliderPart
)

//nolint:gochecknoglobals // the parts' styles, fixed as Chrome's sheet gives them
var partStyles = [...]*computed.Computed{innerPart: innerStyle(), sliderPart: sliderStyle()}

func innerStyle() *computed.Computed {
	s := computed.Initial()
	s.Display = computed.Block
	s.Size.Height = computed.Percent(100)
	return s
}

func sliderStyle() *computed.Computed {
	s := computed.Initial()
	s.Display = computed.Block
	s.Grow, s.Shrink, s.Basis = 1, 1, computed.Percent(0)
	s.MinSize.Width = computed.Px(0)
	return s
}

// controlPartOf is the part a progress, a meter or a range with a ::before or
// an ::after lays them out round, noPart for any other element.
func controlPartOf(e *dom.Node) partKind {
	d := dom.Data(e)
	if d.Before == nil && d.After == nil {
		return noPart
	}
	if dom.TagOf(e) == dom.Progress || dom.TagOf(e) == dom.Meter {
		return innerPart
	}
	if dom.TagOf(e) == dom.Input && dom.DrawnAsRange(e, d.Style) {
		return sliderPart
	}
	return noPart
}

// ranged reports a range.
func (n *node) ranged() bool {
	return n.box.Node != nil && dom.DrawnAsRange(n.box.Node, n.box.Style)
}

// formControl reports an element HTML has as a form control, which a block shrinks to its
// natural width, as Chrome: no other element that a behaviour makes a field.
func (n *node) formControl() bool {
	if n.box.Node == nil {
		return false
	}
	tag := dom.TagOf(n.box.Node)

	return tag == dom.Input || tag == dom.Textarea || tag == dom.Select || tag == dom.Button || n.ranged()
}

// keptWhole reports a form control that columns never cut, as Chrome keeps each but a fieldset: those of
// formControl, and an output. A meter and a progress are none.
func (n *node) keptWhole() bool {
	if n.formControl() {
		return true
	}

	return n.box.Node != nil && n.box.Node.TagName() == "output"
}

// Chrome's range: its track's length, its own thumb's side.
const trackLength, nativeThumb = 129, 16

// RangeNatural is the content size of a range of style st on the page: its natural
// one, which its sizes left auto take.
func RangeNatural(st *computed.Computed) geom.Vec2 {
	s := rangeNatural(st)
	if st.Mode.Vertical() {
		s = s.across()
	}
	return geom.Vec2{X: s.w, Y: s.h}
}

// rangeNatural is the content size of a range of physical style st in its own frame,
// as Chrome's shadow tree gives it: its track's length along it, and across it its own
// thumb's side, the track's length for one of appearance slider-vertical in horizontal
// lines, which runs down it, and nothing for one of appearance none (its parts then
// give it its min-size).
func rangeNatural(st *computed.Computed) size {
	switch {
	case !st.Appearance.Native():
		return size{trackLength, 0}
	case st.Appearance == computed.AppearanceSliderVertical && !st.Mode.Vertical():
		return size{trackLength, trackLength}
	}
	return size{trackLength, nativeThumb}
}

// sliderRow gives a range laid out as a row round its slider container, its width not
// given, its track's length along it, as Chrome's keeps whatever its ::before and its
// ::after hold.
func (n *node) sliderRow(in input) input {
	if !n.slider || some(in.known.w) {
		return in
	}
	st := n.st
	pb := edges(st.Padding, in.parent.w).add(n.borders()).sum()
	w := float32(trackLength) + pb.w
	if in.sizing == inherentSize {
		adj := boxSizingAdjustment(st, pb)
		if styled := resolveSize(st.Size, in.parent).mAdd(adj); some(styled.w) {
			return in
		}
		minSize := resolveMinSize(st, in.parent).mAdd(adj)
		maxSize := resolveMaxSize(st, in.parent).mAdd(adj)
		w = mClamp(w, minSize.w, maxSize.w)
	}
	in.known.w = w
	return in
}

// buildParts gives n, a control of part k, its ::before, the part and
// its ::after: a range laid out as a flex row, a progress or a meter as
// a block of them. The control's children are never shown, as in Chrome.
func (t *tree) buildParts(n *node, k partKind) {
	d := dom.Data(n.box.Node)
	var flow []item
	if d.Before != nil {
		flow = append(flow, t.flat(n, d.Before)...)
	}
	st := partStyles[k]
	part := &node{box: &box.Box{Kind: box.ControlPart, Style: st}, st: st, parent: n, fresh: true}
	if k == sliderPart {
		// the slider container holds the track, whose thickness the row takes
		part.natural, n.natural = size{0, n.natural.h}, size{}
	}
	flow = append(flow, item{part: part})
	if d.After != nil {
		flow = append(flow, t.flat(n, d.After)...)
	}
	n.slider = k == sliderPart
	t.buildItems(n, t.lift(n, flow))
}
