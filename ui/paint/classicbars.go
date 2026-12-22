package paint

import (
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

// barLook is the colours of Chrome's classic bars, as it draws macOS's
// when they keep a gutter: the track, a line along its side by the
// content and one along its outer side, and the thumb, at rest and under
// the pointer or pressed.
type barLook struct {
	track, inner, outer color.Color
	thumb, active       color.Color
}

// lightBars and darkBars are Chrome 159's classic bars in a light and a
// dark color scheme, measured on macOS (decision 0291).
//
//nolint:gochecknoglobals // fixed values every paint reads; Go has no constant colours
var (
	lightBars = barLook{
		track:  color.Hex("#fafafa"),
		inner:  color.Hex("#e8e8e8"),
		outer:  color.Hex("#ededed"),
		thumb:  color.Hex("#c1c1c1"),
		active: color.Hex("#7d7d7d"),
	}
	darkBars = barLook{
		track:  color.Hex("#2c2c2c"),
		inner:  color.Hex("#3d3d3d"),
		outer:  color.Hex("#515151"),
		thumb:  color.Hex("#6b6b6b"),
		active: color.Hex("#939393"),
	}
)

// A classic thumb is 8 points thick, 4 in from the bar's side by the
// content, with round ends; it is sized and placed on the whole bar, no
// shorter than minClassicThumb, and drawn classicThumbEnd in from its
// ends, less for a thumb too short to spare them.
const (
	classicThumbWidth = 8
	classicThumbSide  = 4
	classicThumbEnd   = 3
	minClassicThumb   = 18
)

// classic lays l out as Chrome's classic bars, b's scrollbar-color auto
// and its bars in gutters beside the scrollport: each bar the gutter's
// thickness, along the padding box's edge less the corner, its track the
// whole bar and its thumb sized on it by the share of the content in
// view; drawn in the look of b's color scheme, the thumb the pointer is
// on or presses darker.
func (l Bars) classic(b *box.Box, st *computed.Computed) Bars {
	view, gutter := l.View, b.Scrollbar
	l.look = &lightBars
	if st.Dark {
		l.look = &darkBars
	}
	rtl := st.Dir == computed.RTL
	l.V, l.H = l.V && gutter.X > 0, l.H && gutter.Y > 0
	cw, ch := l.corner(false, gutter.X, gutter.Y)
	if l.V {
		l.VBar = geom.Rect{X: view.X + view.W - gutter.X, Y: view.Y, W: gutter.X, H: view.H - ch}
		if rtl {
			l.VBar.X = view.X
		}
		l.VTrack = l.VBar
		scroll := b.Scroll.Y - b.ScrollStart.Y
		if at, n, ok := thumbAlong(l.VTrack.Y, l.VTrack.H, l.Port.Y, b.Content.Y, scroll, minClassicThumb); ok {
			l.VThumb = geom.Rect{X: l.VBar.X, Y: at, W: gutter.X, H: n}
		}
	}
	if l.H {
		l.HBar = geom.Rect{X: view.X, Y: view.Y + view.H - gutter.Y, W: view.W - cw, H: gutter.Y}
		if rtl {
			l.HBar.X += cw
		}
		l.HTrack = l.HBar
		scroll := b.Scroll.X - b.ScrollStart.X
		if at, n, ok := thumbAlong(l.HTrack.X, l.HTrack.W, l.Port.X, b.Content.X, scroll, minClassicThumb); ok {
			l.HThumb = geom.Rect{X: at, Y: l.HBar.Y, W: n, H: gutter.Y}
		}
	}
	if cw > 0 && ch > 0 {
		l.Corner = geom.Rect{X: view.X + view.W - cw, Y: view.Y + view.H - ch, W: cw, H: ch}
		if rtl {
			l.Corner.X = view.X
		}
	}
	l.vActive, l.hActive = activeThumbs(b)

	return l
}

// activeThumbs reports whether b's vertical and horizontal thumbs are
// under the pointer or pressed, as the Document's bar states say.
func activeThumbs(b *box.Box) (bool, bool) {
	if b.Node == nil {
		return false, false
	}
	data := dom.Data(b.Node)
	on := func(horizontal bool) bool {
		thumb := computed.BarThumb
		if horizontal {
			thumb |= computed.BarHorizontal
		}
		return data.BarHover == thumb || data.BarPressed == thumb
	}

	return on(false), on(true)
}

// paintClassic draws l in Chrome's classic look: the bars and the corner
// in the track's colour, the line along each bar's side by the content,
// the line along their outer sides through the corner, then the thumbs.
func (l Bars) paintClassic(s Surface, alpha float32) {
	k := l.look
	for _, r := range []geom.Rect{l.VBar, l.HBar, l.Corner} {
		if r.W > 0 && r.H > 0 {
			s.Rect(r, fade(k.track, alpha))
		}
	}
	right := l.VBar.X > l.View.X
	if l.V {
		inner := geom.Rect{X: l.VBar.X, Y: l.VBar.Y, W: 1, H: l.VBar.H}
		if !right {
			inner.X = l.VBar.X + l.VBar.W - 1
		}
		s.Rect(inner, fade(k.inner, alpha))
	}
	if l.H {
		inner := geom.Rect{X: l.HBar.X, Y: l.HBar.Y, W: l.HBar.W, H: 1}
		s.Rect(inner, fade(k.inner, alpha))
	}
	if l.V {
		outer := geom.Rect{X: l.VBar.X + l.VBar.W - 1, Y: l.VBar.Y, W: 1, H: l.VBar.H + l.Corner.H}
		if !right {
			outer.X = l.VBar.X
		}
		s.Rect(outer, fade(k.outer, alpha))
	}
	if l.H {
		outer := geom.Rect{X: min(l.HBar.X, l.Corner.X), Y: l.HBar.Y + l.HBar.H - 1, W: l.HBar.W + l.Corner.W, H: 1}
		if l.Corner.W == 0 {
			outer.X = l.HBar.X
		}
		s.Rect(outer, fade(k.outer, alpha))
	}
	if l.V && l.VThumb.H > 0 {
		s.RoundRect(l.classicThumb(l.VThumb, true, right), classicThumbWidth/2, fade(k.ink(l.vActive), alpha))
	}
	if l.H && l.HThumb.W > 0 {
		s.RoundRect(l.classicThumb(l.HThumb, false, right), classicThumbWidth/2, fade(k.ink(l.hActive), alpha))
	}
}

// ink is the thumb's colour, active under the pointer or pressed.
func (k *barLook) ink(active bool) color.Color {
	if active {
		return k.active
	}
	return k.thumb
}

// classicThumb is the part of the thumb r Chrome draws: 8 thick, 4 in from
// the bar's side by the content, and in from its ends by up to 3.
func (l Bars) classicThumb(r geom.Rect, vertical, right bool) geom.Rect {
	if vertical {
		end := thumbEnd(r.H)
		x := r.X + classicThumbSide
		if !right {
			x = r.X + r.W - classicThumbSide - classicThumbWidth
		}
		return geom.Rect{X: x, Y: r.Y + end, W: classicThumbWidth, H: r.H - 2*end}
	}
	end := thumbEnd(r.W)

	return geom.Rect{X: r.X + end, Y: r.Y + classicThumbSide, W: r.W - 2*end, H: classicThumbWidth}
}

// thumbEnd is how far in from its ends a thumb n long is drawn: 3, less
// for a thumb shorter than twice the thickness and those ends.
func thumbEnd(n float32) float32 {
	return min(classicThumbEnd, max((n-2*classicThumbWidth)/2, 0))
}
