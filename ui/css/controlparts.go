//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/selectors"
)

// nativeThumb is the side of Chrome's own range thumb, which a range
// drawn from its CSS keeps unless its ::-webkit-slider-thumb's
// appearance is none.
const nativeThumb = 16

// rangeType is a range input's type attribute.
const rangeType = "range"

// controlParts gives a range, a progress or a meter of style c the parts
// its sheets style, each inheriting from the part it is in, as in
// Chrome's shadow tree. A range of appearance none whose height is auto
// is at least as tall as its track, which is as tall as its thumb unless
// sized: its min-height, so its ::before and ::after can make it taller.
func (r *restyler) controlParts(c *computed.Computed, n *dom.Node, rem float32) {
	var p computed.ControlParts
	st := n.State()
	in := func(hover, active dom.State) selectors.PartState {
		var s selectors.PartState
		if st.Has(hover) {
			s |= selectors.PartHover
		}
		if st.Has(active) {
			s |= selectors.PartActive
		}
		return s
	}
	outer, middle, inner := in(dom.ContainerHover, dom.ContainerActive), in(dom.TrackHover, dom.TrackActive),
		in(dom.ThumbHover, dom.ThumbActive)
	part := func(name string, in *computed.Computed, s selectors.PartState) *computed.Computed {
		if in == nil {
			in = c
		}
		return r.part(n, in, rem, name, s)
	}
	t, _ := n.Attr("type")
	switch tag := n.Tag(); {
	case tag == dom.Progress:
		p.Inner = r.part(n, c, rem, selectors.ProgressInner, outer)
		p.Bar = part(selectors.ProgressBar, p.Inner, middle)
		p.Value = part(selectors.ProgressValue, p.Bar, inner)
	case tag == dom.Meter:
		p.Inner = r.part(n, c, rem, selectors.MeterInner, outer)
		p.Bar = part(selectors.MeterBar, p.Inner, middle)
		regions := [...]string{
			selectors.MeterOptimum,
			selectors.MeterSuboptimum,
			selectors.MeterEvenLessGood,
		}
		for i, name := range regions {
			p.Regions[i] = part(name, p.Bar, inner)
		}
	case tag == dom.Input && strings.EqualFold(t, rangeType):
		p.Container = r.part(n, c, rem, selectors.SliderContainer, outer)
		p.Track = part(selectors.SliderTrack, p.Container, middle)
		p.Thumb = part(selectors.SliderThumb, p.Track, inner)
		if !c.Appearance.Native() {
			minAcross(c, p.Container, p.Track, p.Thumb)
		}
	default:
		return
	}
	if p != (computed.ControlParts{}) {
		c.Parts = &p
	}
}

// minAcross makes a range of appearance none and style c whose size
// across its track is auto at least as thick as its slider container,
// round its track, whose thickness is its thumb's unless sized: its
// min-height, its min-width where its lines are vertical.
func minAcross(c, container, track, thumb *computed.Computed) {
	x := across{c.Mode.Vertical()}
	if x.size(c).Kind != computed.Auto {
		return
	}
	t := float32(nativeThumb)
	if thumb != nil && !thumb.Appearance.Native() && thumb.Display != computed.DisplayNone {
		t = x.outer(thumb, 0)
	}
	if track != nil {
		t = x.outer(track, t)
	}
	if container != nil {
		t = x.outer(container, t)
	}
	if c.BoxSizing == computed.BorderBox {
		t += x.edges(c)
	}
	least := &c.MinSize.Height
	if x.vertical {
		least = &c.MinSize.Width
	}
	if m, ok := least.Resolve(0); least.Kind == computed.Auto || ok && least.Percent == 0 && m < t {
		*least = computed.Px(t)
	}
}

// across reads a part's box across a range's track: down a horizontal
// range, along a vertical one's width.
type across struct{ vertical bool }

// size is st's height, its width across a vertical track.
func (x across) size(st *computed.Computed) computed.Length {
	if x.vertical {
		return st.Size.Width
	}
	return st.Size.Height
}

// outer is the thickness of a part of style st with its margins, its
// content content thick when its size is auto.
func (x across) outer(st *computed.Computed, content float32) float32 {
	l := x.size(st)
	v, ok := l.Resolve(0)
	switch {
	case !ok || l.Kind == computed.Auto || l.Percent != 0:
		v = content + x.edges(st)
	case st.BoxSizing == computed.ContentBox:
		v += x.edges(st)
	}
	a, b := st.Margin.Top, st.Margin.Bottom
	if x.vertical {
		a, b = st.Margin.Left, st.Margin.Right
	}
	ma, _ := a.Resolve(0)
	mb, _ := b.Resolve(0)
	return max(v, x.edges(st)) + ma + mb
}

// edges is st's padding and borders on either side of its content.
func (x across) edges(st *computed.Computed) float32 {
	if x.vertical {
		l, _ := st.Padding.Left.Resolve(0)
		r, _ := st.Padding.Right.Resolve(0)
		return l + r + st.Border.Left + st.Border.Right
	}
	t, _ := st.Padding.Top.Resolve(0)
	b, _ := st.Padding.Bottom.Resolve(0)
	return t + b + st.Border.Top + st.Border.Bottom
}
