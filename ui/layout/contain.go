package layout

import "github.com/lantervale/ember/ui/internal/style"

// containedAxes are the axes n's size containment frees from its content:
// both for contain: size, a size container or content-visibility: hidden,
// the width for inline-size.
// Containment skips non-atomic inline boxes, tables and their parts.
func (n *node) containedAxes() bools {
	st := n.st
	switch {
	case st.Display == style.Inline && !n.replaced, st.Table, st.TablePart != style.NoTablePart:
		return bools{}
	case st.ContainerType == style.ContainerSize, st.Contain&style.ContainSize != 0,
		st.ContentVisibility == style.ContentHidden:
		return bools{w: true, h: true}
	case st.ContainerType == style.ContainerInlineSize, st.Contain&style.ContainInlineSize != 0:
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
	return content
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
		minSize = stretched(resolveSize(st.MinSize, in.parent).withAspectRatio(ratio).mAdd(adj), st.MinSize, st, in.parent)
		maxSize = stretched(resolveMax(st.MaxSize, in.parent).mAdd(adj), st.MaxSize, st, in.parent)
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
	if st.Display != style.GridDisplay && st.Display != style.InlineGrid {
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
func emptyTracks(list []style.TrackRepeat, gap style.Length, narrowest bool) float32 {
	var length float32
	count := 0
	for _, r := range list {
		repeat := r.Count
		switch r.Count {
		case style.AutoFill:
			repeat = 1
		case style.AutoFit:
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

func emptyTrack(track style.Track, narrowest bool) float32 {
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

func emptyMin(l style.Length) float32 {
	if fixedPx(l) {
		return l.Px
	}
	return 0
}

// fixedPx reports a length of pixels alone, no percentage or math
// function in it.
func fixedPx(l style.Length) bool {
	var plain style.Length
	return l.Kind == style.Fixed && !l.IsPercent && l.Percent == 0 && l.Calc == plain.Calc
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
