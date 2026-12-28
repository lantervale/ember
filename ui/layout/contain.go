package layout

import (
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// containedAxes are the axes n's size containment frees from its content:
// both for contain: size, a size container or content-visibility: hidden,
// the width for inline-size.
// Containment skips non-atomic inline boxes, tables and their parts, and a ruby's annotations.
func (n *node) containedAxes() bools {
	st := n.st
	switch {
	case st.Display == computed.Inline && !n.replaced, st.Table, st.TablePart != computed.NoTablePart,
		st.Ruby == computed.RubyText:
		return bools{}
	case st.ContainerType == computed.ContainerSize, st.Contain&computed.ContainSize != 0,
		st.ContentVisibility == computed.ContentHidden:
		return bools{w: true, h: true}
	case st.ContainerType == computed.ContainerInlineSize, st.Contain&computed.ContainInlineSize != 0:
		return bools{w: true}
	}
	return bools{}
}

// intrinsicContent is the size contain-intrinsic-size gives n's content
// on each axis, that of its content were it empty where it is none, in
// avail.
func (n *node) intrinsicContent(avail spaces) size {
	content := n.emptyContent(avail)
	if w := n.st.ContainIntrinsic.Width; w.Fixed {
		content.w = w.Px
	}
	if h := n.st.ContainIntrinsic.Height; h.Fixed {
		content.h = h.Px
	}
	remembered, ok := n.remembered()
	if !ok || n.st.ContentVisibility != computed.ContentHidden {
		return content
	}
	if n.st.ContainIntrinsic.Width.Auto {
		content.w = remembered.X
	}
	if n.st.ContainIntrinsic.Height.Auto {
		content.h = remembered.Y
	}
	return content
}

// remembered is n's last remembered size, inline then block, false for
// none. CSS Sizing sizes by it only while n skips its contents.
func (n *node) remembered() (geom.Vec2, bool) {
	node := n.box.Node
	if node == nil {
		return geom.Vec2{}, false
	}
	data := dom.Data(node)

	return data.Remembered(), data.Remembers()
}

// remember lists n's box for a rendering to keep its content box as its
// last remembered size, when n is shown with contain-intrinsic-size:
// auto on an axis. One with auto on neither axis forgets it now, as CSS
// Sizing does once a box is made without it.
func (t *tree) remember(n *node) {
	node := n.box.Node
	st := n.st
	if node == nil || n.box.Kind != box.Element || st.Display == computed.DisplayNone {
		return
	}
	if !n.rendered() {
		return
	}
	auto := st.ContainIntrinsic.Width.Auto || st.ContainIntrinsic.Height.Auto
	if !auto {
		dom.Data(node).SetRemembers(false)
		return
	}
	t.out.Remembering = append(t.out.Remembering, n.box)
}

// rendered reports whether n and every box round it are shown: one under
// display: none is laid out without being rendered.
func (n *node) rendered() bool {
	for a := n; a != nil; a = a.parent {
		if a.st.Display == computed.DisplayNone {
			return false
		}
	}
	return true
}

// contain is in with the size n would have without content on each axis
// its containment frees and in leaves open: its own size, else its
// padding, border and gutter round the content contain-intrinsic-size
// gives it, within its min and max. Its content is then laid out in that
// size, overflowing it as it may.
func (n *node) contain(in input) input {
	axes := n.containedAxes()
	if !axes.w && !axes.h || (!axes.w || some(in.known.w)) && (!axes.h || some(in.known.h)) {
		return in
	}
	st := n.st
	pb := edges(st.Padding, in.parent.w).add(n.borders())
	gutter := n.ownGutter()
	inset := pb.sum().add(size{gutter.x, gutter.y})
	intrinsic := inset.add(n.intrinsicContent(in.avail))
	styled, minSize, maxSize := noSize, noSize, noSize
	if in.sizing == inherentSize {
		ratio := n.containedRatio()
		adj := boxSizingAdjustment(st, pb.sum())
		styled = resolveSize(st.Size, in.parent).withAspectRatio(ratio).mAdd(adj)
		minSize = stretched(resolveMinSize(st, in.parent).withAspectRatio(ratio).mAdd(adj), st.MinSize, st, in.parent)
		maxSize = stretched(resolveMaxSize(st, in.parent).mAdd(adj), st.MaxSize, st, in.parent)
	}
	empty := in.known.or(styled).or(intrinsic).mClamp(minSize, maxSize).mMax(inset)
	if axes.w && !some(in.known.w) {
		in.known.w = empty.w
	}
	if axes.h && !some(in.known.h) {
		in.known.h = empty.h
	}
	return in
}

// emptyContent is the size n's content has with nothing in it, in avail:
// a grid's explicit tracks and the gaps between them, nothing for another
// box.
func (n *node) emptyContent(avail spaces) size {
	st := n.st
	if st.Display != computed.GridDisplay && st.Display != computed.InlineGrid {
		return size{}
	}
	narrowest := avail.w.kind == minContent
	width := emptyTracks(st.Columns, st.Gap.Width, narrowest)
	height := emptyTracks(st.Rows, st.Gap.Height, false)
	return size{width, height}
}

// emptyTracks is how long the explicit tracks of list are with no item in
// them, gap apart: a track its fixed maximum, or its fixed minimum when
// narrowest or it has no fixed maximum, else nothing. A repeat that fills
// the room counts once, one that fits it collapses, gaps and all.
func emptyTracks(list []computed.TrackRepeat, gap computed.Length, narrowest bool) float32 {
	var length float32
	count := 0
	for _, r := range list {
		repeat := r.Count
		switch r.Count {
		case computed.AutoFill:
			repeat = 1
		case computed.AutoFit:
			repeat = 0
		}
		for range repeat {
			for _, track := range r.Tracks {
				length += emptyTrack(track, narrowest)
				count++
			}
		}
	}
	if count > 1 && fixedPx(gap) {
		length += gap.Px * float32(count-1)
	}
	return length
}

func emptyTrack(track computed.Track, narrowest bool) float32 {
	switch {
	case narrowest && fixedPx(track.Min):
		return track.Min.Px
	case fixedPx(track.Max):
		return max(track.Max.Px, emptyMin(track.Min))
	case fixedPx(track.Min):
		return track.Min.Px
	}
	return 0
}

func emptyMin(l computed.Length) float32 {
	if fixedPx(l) {
		return l.Px
	}
	return 0
}

// fixedPx reports a length of pixels alone, no percentage or math
// function in it.
func fixedPx(l computed.Length) bool {
	var plain computed.Length
	return l.Kind == computed.Fixed && !l.IsPercent && l.Percent == 0 && l.Calc == plain.Calc
}

// containedRatio is the aspect ratio n keeps under size containment: its
// own, else for an img the one its width and height attributes give,
// its picture's being out of reach.
func (n *node) containedRatio() float32 {
	if ratio := aspectRatio(n.st); ratio != none && ratio > 0 {
		return ratio
	}
	if n.replaced && n.box.Node != nil {
		if ratio := attributeRatio(n.box.Node); ratio > 0 {
			return ratio
		}
	}
	return none
}
