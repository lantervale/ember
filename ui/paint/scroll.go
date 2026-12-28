package paint

import (
	"math"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/box"
)

// barSize is the room a bar takes along its edge and barWidth how wide it
// draws, as the old ember/ui's scrollbars.
const (
	barSize  = 10
	barWidth = 6
)

//nolint:gochecknoglobals // fixed values every paint reads; Go has no constant colours, tables or shapes
var (
	thumbColor = color.RGBA(1, 1, 1, 0.25)
	// An overlay thumb lies on content of any colour: dark, with a light
	// edge a point out, as macOS draws its own.
	overlayThumb = color.RGBA(0, 0, 0, 0.5)
	overlayEdge  = color.RGBA(1, 1, 1, 0.35)
)

// Bars are where a scroll container's bars lie, in the root's space: the
// view they scroll, the tracks and thumbs of those showing, and the
// content's size.
type Bars struct {
	View geom.Rect
	// Port is the size of the view less the gutters its bars take.
	Port                           geom.Vec2
	VTrack, VThumb, HTrack, HThumb geom.Rect
	V, H                           bool
	Content                        geom.Vec2
	// Scroll is the offset the thumbs show, from Start, the least one: below
	// zero for a box that scrolls from its end.
	Scroll, Start geom.Vec2
	// Overlay bars lie over the content, not in a gutter beside it.
	Overlay bool
	// Parts are the parts its sheets style, drawn in VBar, HBar and Corner
	// in place of ui's own look; nil for that look.
	Parts              *computed.ScrollbarParts
	VBar, HBar, Corner geom.Rect
	// VButtons and HButtons are the bars' styled buttons, in the order of
	// style.BarParts.Buttons, empty where none shows.
	VButtons, HButtons [4]geom.Rect
	// ResizerAt is the corner of a box the user may resize, where a press
	// drags its size, and Resizer its ::-webkit-resizer, drawn there; nil
	// where no rule styles it, for Chrome's grip.
	Resizer     *computed.Computed
	ResizerAt   geom.Rect
	ResizerLeft bool
	// Thumb and Track are scrollbar-color's, Thumb nil for auto: the
	// thumbs drawn in it, the gutters filled with Track.
	Thumb *color.Color
	Track color.Color
	// look is Chrome's classic look a bar in a gutter takes with no
	// scrollbar-color, nil for ui's own; vActive and hActive its thumbs
	// under the pointer or pressed.
	look             *barLook
	vActive, hActive bool
}

// Clamp is off kept within what the bars scroll.
func (l Bars) Clamp(off geom.Vec2) geom.Vec2 {
	return box.ClampScroll(off, l.Start, l.Content, l.Port)
}

// A thumb is sized and placed on the whole bar, as Chrome sizes the box of
// export's bordered thumb, then drawn inset by thumbInset at both ends, as
// that box's borders inset what Chrome paints; minThumb is the least box.
const (
	thumbInset = 4
	minThumb   = 16 + 2*thumbInset
)

// BarsOf is where b's bars lie, its border box's top-left at at: along its
// padding box's right and bottom edges, the vertical one along its left
// under direction rtl, as Chrome's, in the gutter layout keeps beside
// the scrollport, overflow: scroll always and auto when the content
// overflows that way; none for scrollbar-width: none, which still scrolls
// by the wheel. Overlay bars lie in the same place with no gutter under
// them, over the content's edge. A box the user may resize has its styled
// resizer in the corner.
func BarsOf(b *box.Box, at geom.Vec2) Bars {
	return barsOf(b, at).resizer(shown(b), b.Scrollbar.X, b.Scrollbar.Y)
}

func barsOf(b *box.Box, at geom.Vec2) Bars {
	view := padding(b, at)
	st := shown(b)
	l := Bars{View: view, Port: geom.V2(view.W-b.Scrollbar.X, view.H-b.Scrollbar.Y), Content: b.Content, Scroll: b.Scroll,
		Start: b.ScrollStart, Overlay: st.ScrollbarOverlay}
	o := st.Overflow
	longer, wider := box.Overflows(b.Content.Y, view.H), box.Overflows(b.Content.X, view.W)
	l.V = !st.ScrollbarNone && (o.Height == computed.Scroll || o.Height == computed.OverflowAuto && longer)
	l.H = !st.ScrollbarNone && (o.Width == computed.Scroll || o.Width == computed.OverflowAuto && wider)
	if st.Scrollbar != nil && !l.Overlay {
		return l.styled(b, st)
	}
	if !l.Overlay && !st.ScrollbarColored && (b.Scrollbar.X > 0 || b.Scrollbar.Y > 0) {
		return l.classic(b, st)
	}
	if st.ScrollbarColored {
		l.Thumb, l.Track = &st.ScrollbarThumb, st.ScrollbarTrack
		if !l.Overlay {
			l.VBar = geom.Rect{X: view.X + view.W - b.Scrollbar.X, Y: view.Y, W: b.Scrollbar.X, H: view.H - b.Scrollbar.Y}
			l.HBar = geom.Rect{X: view.X, Y: view.Y + view.H - b.Scrollbar.Y, W: view.W - b.Scrollbar.X, H: b.Scrollbar.Y}
			l.Corner = geom.Rect{X: l.VBar.X, Y: l.HBar.Y, W: b.Scrollbar.X, H: b.Scrollbar.Y}
			if st.Dir == computed.RTL {
				l.VBar.X, l.Corner.X, l.HBar.X = view.X, view.X, view.X+b.Scrollbar.X
			}
		}
	}
	corner := func(on bool) float32 {
		if on {
			return barSize
		}
		return 0
	}
	rtl := st.Dir == computed.RTL
	if l.V {
		l.VTrack = geom.Rect{X: view.X + view.W - barSize + 2, Y: view.Y + 4, W: barWidth, H: view.H - 8 - corner(l.H)}
		if rtl {
			l.VTrack.X = view.X + barSize - 2 - barWidth
		}
		if longer {
			bar := view.H - corner(l.H)
			h := max(bar*view.H/b.Content.Y, minThumb)
			y := view.Y + (bar-h)*(b.Scroll.Y-b.ScrollStart.Y)/(b.Content.Y-l.Port.Y)
			l.VThumb = geom.Rect{X: l.VTrack.X, Y: y + thumbInset, W: barWidth, H: h - 2*thumbInset}
		}
	}
	if l.H {
		l.HTrack = geom.Rect{X: view.X + 4, Y: view.Y + view.H - barSize + 2, W: view.W - 8 - corner(l.V), H: barWidth}
		if rtl {
			l.HTrack.X += corner(l.V)
		}
		if wider {
			bar := view.W - corner(l.V)
			w := max(bar*view.W/b.Content.X, minThumb)
			x := l.HTrack.X - 4 + (bar-w)*(b.Scroll.X-b.ScrollStart.X)/(b.Content.X-l.Port.X)
			l.HThumb = geom.Rect{X: x + thumbInset, Y: l.HTrack.Y, W: w - 2*thumbInset, H: barWidth}
		}
	}
	return l
}

// minStyledThumb is the shortest a styled thumb draws whose min-height
// (min-width on a horizontal bar) is auto, measured from Chrome 157.
const minStyledThumb = 26

// styled lays l out as Chrome lays out a scrollbar its sheets style: each
// bar as thick as its ::-webkit-scrollbar, along the padding box's edge
// less the corner, its buttons at its ends, its track what they leave
// less the track's margins along it, and the thumb sized by the share of
// the content in view, no shorter than its min-height, placed along the
// track by the offset; none where it doesn't fit the track. A box the
// user may resize keeps the corner beside one bar too.
func (l Bars) styled(b *box.Box, st *computed.Computed) Bars {
	parts, view := st.Scrollbar, l.View
	w, h := st.ScrollbarWidth, st.ScrollbarHeight
	l.Parts = parts
	l.V, l.H = l.V && w > 0, l.H && h > 0
	port := geom.V2(view.W-b.Scrollbar.X, view.H-b.Scrollbar.Y)
	rtl := st.Dir == computed.RTL
	cw, ch := l.corner(st.Resizable(), w, h)
	margin := func(m computed.Length) float32 { v, _ := m.Resolve(0); return v }
	if l.V {
		l.VBar = geom.Rect{X: view.X + view.W - w, Y: view.Y, W: w, H: view.H - ch}
		if rtl {
			l.VBar.X = view.X
		}
		buttons, before, after, fits := buttonsAlong(parts.V.Buttons, l.VBar.Y, l.VBar.H,
			func(t *computed.Computed) computed.Length { return t.Size.Height },
			func(t *computed.Computed) (computed.Length, computed.Length) {
				return t.MinSize.Height, t.MaxSize.Height
			})
		for i, r := range buttons {
			if r.H > 0 {
				l.VButtons[i] = geom.Rect{X: l.VBar.X, Y: r.Y, W: w, H: r.H}
			}
		}
		l.VTrack = l.VBar
		l.VTrack.Y, l.VTrack.H = l.VTrack.Y+before, max(l.VTrack.H-before-after, 0)
		if t := parts.V.Track; t != nil && fits {
			top, bottom := margin(t.Margin.Top), margin(t.Margin.Bottom)
			l.VTrack.Y, l.VTrack.H = l.VTrack.Y+top, max(l.VTrack.H-top-bottom, 0)
		}
		if at, n, ok := thumbAlong(l.VTrack.Y, l.VTrack.H, port.Y, b.Content.Y, b.Scroll.Y-b.ScrollStart.Y,
			minThumbOf(parts.V.Thumb, parts.V.Thumb != nil && parts.V.Thumb.MinSize.Height.Kind != computed.Auto,
				func(t *computed.Computed) computed.Length { return t.MinSize.Height })); ok {
			l.VThumb = geom.Rect{X: l.VBar.X, Y: at, W: w, H: n}
		}
	}
	if l.H {
		l.HBar = geom.Rect{X: view.X, Y: view.Y + view.H - h, W: view.W - cw, H: h}
		if rtl {
			l.HBar.X += cw
		}
		buttons, before, after, fits := buttonsAlong(parts.H.Buttons, l.HBar.X, l.HBar.W,
			func(t *computed.Computed) computed.Length { return t.Size.Width },
			func(t *computed.Computed) (computed.Length, computed.Length) { return t.MinSize.Width, t.MaxSize.Width })
		for i, r := range buttons {
			if r.H > 0 {
				l.HButtons[i] = geom.Rect{X: r.Y, Y: l.HBar.Y, W: r.H, H: h}
			}
		}
		l.HTrack = l.HBar
		l.HTrack.X, l.HTrack.W = l.HTrack.X+before, max(l.HTrack.W-before-after, 0)
		if t := parts.H.Track; t != nil && fits {
			left, right := margin(t.Margin.Left), margin(t.Margin.Right)
			l.HTrack.X, l.HTrack.W = l.HTrack.X+left, max(l.HTrack.W-left-right, 0)
		}
		if at, n, ok := thumbAlong(l.HTrack.X, l.HTrack.W, port.X, b.Content.X, b.Scroll.X-b.ScrollStart.X,
			minThumbOf(parts.H.Thumb, parts.H.Thumb != nil && parts.H.Thumb.MinSize.Width.Kind != computed.Auto,
				func(t *computed.Computed) computed.Length { return t.MinSize.Width })); ok {
			l.HThumb = geom.Rect{X: at, Y: l.HBar.Y, W: n, H: h}
		}
	}
	if cw > 0 && ch > 0 {
		l.Corner = geom.Rect{X: view.X + view.W - cw, Y: view.Y + view.H - ch, W: cw, H: ch}
		if rtl {
			l.Corner.X = view.X
		}
	}
	return l
}

// resizer gives l the resizer of a box of style st the user may resize,
// its bars w and h thick, in the corner Chrome keeps for it: where the
// bars meet, square beside a lone bar, and as thick as Chrome's own bars
// with none.
func (l Bars) resizer(st *computed.Computed, w, h float32) Bars {
	if !st.Resizable() {
		return l
	}
	if w, h = l.corner(true, w, h); w == 0 {
		w, h = barGutter, barGutter
	}
	l.Resizer = st.Resizer
	l.ResizerAt = geom.Rect{X: l.View.X + l.View.W - w, Y: l.View.Y + l.View.H - h, W: w, H: h}
	if st.Dir == computed.RTL {
		l.ResizerAt.X, l.ResizerLeft = l.View.X, true
	}
	return l
}

// corner is the size of the corner where l's bars, w and h thick, meet,
// or beside a lone bar of a box resizable; none otherwise.
func (l Bars) corner(resizable bool, w, h float32) (float32, float32) {
	switch {
	case l.V && l.H:
		return w, h
	case l.V && resizable:
		return w, w
	case l.H && resizable:
		return h, h
	}
	return 0, 0
}

// barGutter is the thickness of Chrome's own bars on macOS.
const barGutter = 15

// autoButton is the length of a styled button whose height (width on a
// horizontal bar) is auto, measured from Chrome 157.
const autoButton = 16

// buttonsAlong places a bar's buttons, of the styles buttons, along it
// from start, length long, as Chrome places them, in whole points: their spans, as Y and
// H of each rect, the room they take at the bar's start and end, and
// whether they fit: when they are longer than the bar, none shows and
// the track is the whole bar, its margins left out. A button shows only
// with display: block, as on macOS, whose own bars have none.
func buttonsAlong(buttons [4]*computed.Computed, start, length float32, size func(*computed.Computed) computed.Length,
	limits func(*computed.Computed) (computed.Length, computed.Length)) ([4]geom.Rect, float32, float32, bool) {
	var n [4]float32
	for i, st := range buttons {
		if st == nil || st.Display != computed.Block {
			continue
		}
		v := float32(autoButton)
		if l := size(st); l.Kind != computed.Auto {
			v, _ = l.Resolve(length)
		}
		least, most := limits(st)
		if least.Kind != computed.Auto {
			m, _ := least.Resolve(length)
			v = max(v, m)
		}
		if most.Kind != computed.None && most.Kind != computed.Auto {
			m, _ := most.Resolve(length)
			v = min(v, m)
		}
		n[i] = float32(int(max(v, 0)))
	}
	var out [4]geom.Rect
	before, after := n[0]+n[1], n[2]+n[3]
	if before+after > length {
		return out, 0, 0, false
	}
	out[0] = geom.Rect{Y: start, H: n[0]}
	out[1] = geom.Rect{Y: start + n[0], H: n[1]}
	out[3] = geom.Rect{Y: start + length - n[3], H: n[3]}
	out[2] = geom.Rect{Y: start + length - n[3] - n[2], H: n[2]}
	return out, before, after, true
}

// minThumbOf is a styled thumb's least length: its min-height or
// min-width when set, else minStyledThumb.
func minThumbOf(t *computed.Computed, set bool, get func(*computed.Computed) computed.Length) float32 {
	if !set {
		return minStyledThumb
	}
	v, _ := get(t).Resolve(0)
	return max(v, 0)
}

// thumbAlong is where a styled thumb starts along a track from start, of
// length track, and its length, in whole points as Chrome's, no
// longer than the track; not ok when the content fits the port.
func thumbAlong(start, track, port, content, scroll, least float32) (float32, float32, bool) {
	if !box.Overflows(content, port) || track <= 0 {
		return 0, 0, false
	}
	n := min(max(round(track*port/content), least), track)
	return start + float32(int((track-n)*min(max(scroll, 0), content-port)/(content-port))), n, true
}

func round(v float32) float32 { return float32(math.Round(float64(v))) }

// bars paints l: its styled parts, else ui's own look, then its styled
// resizer.
func (p *painter) bars(l Bars, alpha float32) {
	if l.Parts != nil {
		p.styledBars(l, alpha)
	} else {
		l.paint(p.s, alpha)
	}
	if l.Resizer != nil {
		p.part(l.Resizer, l.ResizerAt, alpha)
	} else if l.ResizerAt.W > 0 {
		p.grip(l.ResizerAt, l.ResizerLeft, alpha)
	}
}

// grip draws Chrome's own resizer in the corner r, as Chrome on macOS
// draws it whatever the corner's size: two diagonal strokes a point wide
// near its bottom-right corner, dark over light a point below, to show on
// any background; mirrored in the bottom-left corner. The strokes stand on
// the corner's device pixels, as Chrome draws them in the box's snapped
// rectangle: a corner a fraction off draws the same grip.
func (p *painter) grip(r geom.Rect, left bool, alpha float32) {
	if p.probing {
		return
	}
	r = p.snap(r)
	at := func(dx, dy float32) geom.Vec2 {
		if left {
			return geom.V2(r.X-dx, r.Y+r.H+dy)
		}
		return geom.V2(r.X+r.W+dx, r.Y+r.H+dy)
	}
	for i, ink := range []color.Color{color.RGBA(0, 0, 0, 0.6), color.RGBA(1, 1, 1, 0.6)} {
		dy := float32(i)
		p.s.Line(at(-1.75, -9.5+dy), at(-9.25, -2+dy), 1, fade(ink, alpha))
		p.s.Line(at(-1.75, -6.25+dy), at(-6, -2+dy), 1, fade(ink, alpha))
	}
}

// styledBars paints l's parts as boxes of their styles: each bar's own
// box, its buttons, its track, the track's pieces before and after the
// thumb's middle, as Chrome splits the track, the thumb, then the
// corner, white where no rule styles it, as Chrome's.
func (p *painter) styledBars(l Bars, alpha float32) {
	if p.probing {
		return
	}
	bar := func(on bool, parts computed.BarParts, whole, track, thumb geom.Rect, buttons [4]geom.Rect, vertical bool) {
		if !on {
			return
		}
		p.part(parts.Bar, whole, alpha)
		for i, r := range buttons {
			p.part(parts.Buttons[i], r, alpha)
		}
		p.part(parts.Track, track, alpha)
		before, after := track, track
		switch {
		case thumb.W <= 0 || thumb.H <= 0:
			before = geom.Rect{}
		case vertical:
			before.H = thumb.Y - track.Y + float32(int(thumb.H/2))
			after.Y, after.H = track.Y+before.H, track.H-before.H
		default:
			before.W = thumb.X - track.X + float32(int(thumb.W/2))
			after.X, after.W = track.X+before.W, track.W-before.W
		}
		p.part(parts.Start, before, alpha)
		p.part(parts.End, after, alpha)
		p.part(parts.Thumb, thumb, alpha)
	}
	bar(l.V, l.Parts.V, l.VBar, l.VTrack, l.VThumb, l.VButtons, true)
	bar(l.H, l.Parts.H, l.HBar, l.HTrack, l.HThumb, l.HButtons, false)
	if l.Parts.Corner == nil && l.Corner.W > 0 && l.Corner.H > 0 {
		p.s.Rect(l.Corner, fade(color.White, alpha))
		return
	}
	p.part(l.Parts.Corner, l.Corner, alpha)
}

// part paints a scrollbar's or a control's part of style st in r, as an
// element's box: its shadows, backgrounds and borders. A hit test meets no
// part: the pointer is on the element the part is of.
func (p *painter) part(st *computed.Computed, r geom.Rect, alpha float32) {
	if p.probing || st == nil || r.W <= 0 || r.H <= 0 || st.Display == computed.DisplayNone {
		return
	}
	b := &box.Box{Kind: box.Element, Style: st, Size: geom.V2(r.W, r.H),
		Border: box.Edges{Top: st.Border.Top, Right: st.Border.Right, Bottom: st.Border.Bottom, Left: st.Border.Left}}
	p.decorate(entry{b: b, at: geom.V2(r.X, r.Y)}, alpha)
}

func (l Bars) paint(s Surface, alpha float32) {
	if l.look != nil {
		l.paintClassic(s, alpha)
		return
	}
	ink := thumbColor
	if l.Thumb != nil {
		ink = *l.Thumb
		for _, r := range []geom.Rect{l.VBar, l.HBar, l.Corner} {
			if r.W > 0 && r.H > 0 {
				s.Rect(r, fade(l.Track, alpha))
			}
		}
	}
	thumb := func(r geom.Rect) {
		if !l.Overlay {
			s.RoundRect(r, 3, fade(ink, alpha))
			return
		}
		s.RoundRect(r.Inset(-1), 4, fade(overlayEdge, alpha))
		if l.Thumb != nil {
			s.RoundRect(r, 3, fade(ink, alpha))
			return
		}
		s.RoundRect(r, 3, fade(overlayThumb, alpha))
	}
	if l.VThumb.H > 0 {
		thumb(l.VThumb)
	}
	if l.HThumb.W > 0 {
		thumb(l.HThumb)
	}
}

// Over reports whether p is on a bar showing: a styled one's whole bar,
// ui's own track.
func (l Bars) Over(p geom.Vec2) bool {
	if l.Parts != nil || l.look != nil {
		return l.V && l.VBar.Contains(p) || l.H && l.HBar.Contains(p)
	}
	return l.V && l.VTrack.Contains(p) || l.H && l.HTrack.Contains(p)
}

// PartAt is the part of l's styled bars at p, as Chrome tells it: a
// button, the thumb, the track before or after it, or the bar off them;
// none off the bars, and on ui's own bars, which no part styles.
func (l Bars) PartAt(p geom.Vec2) computed.BarPart {
	if l.Parts == nil && l.look == nil {
		return computed.NoBarPart
	}
	part := func(track, thumb geom.Rect, buttons [4]geom.Rect, vertical bool) computed.BarPart {
		for i, r := range buttons {
			if r.Contains(p) {
				return computed.BarBackStart + computed.BarPart(i)
			}
		}
		switch {
		case thumb.Contains(p):
			return computed.BarThumb
		case !track.Contains(p):
			return computed.BarBackground
		case vertical && p.Y < thumb.Y || !vertical && p.X < thumb.X || thumb.W <= 0 || thumb.H <= 0:
			return computed.BarBackTrack
		}
		return computed.BarForwardTrack
	}
	switch {
	case l.V && l.VBar.Contains(p):
		return part(l.VTrack, l.VThumb, l.VButtons, true)
	case l.H && l.HBar.Contains(p):
		return part(l.HTrack, l.HThumb, l.HButtons, false) | computed.BarHorizontal
	}
	return computed.NoBarPart
}

// Pointer is the mouse over a scroll container this frame.
type Pointer struct {
	At geom.Vec2
	// Pressed is the left button going down this frame, Down it held.
	Pressed, Down bool
	// Wheel is the wheel's lines this frame; Shift turns a vertical wheel
	// sideways.
	Wheel geom.Vec2
	Shift bool
	// Hover is the pointer over the container, nothing covering it.
	Hover bool
	// Page is how far a click on a track pages on each axis, the view's
	// length where zero, and Line how far a click on a button scrolls.
	Page geom.Vec2
	Line float32
}

// Scrolling is a scroll container's drag of its thumbs, kept between
// frames by its node.
type Scrolling struct {
	dragV, dragH bool
	grab         float32
}

// Input is the offset l's container scrolls to for p, step points a wheel
// line, as the old ember/ui's bars do: the wheel turns it, a thumb drags it, a
// click on a track pages it, and one on a styled button scrolls a line.
// It reports whether the bars took the mouse, so what is under them
// doesn't also take the click.
func (s *Scrolling) Input(l Bars, p Pointer, step float32) (geom.Vec2, bool) {
	offset, took := l.Scroll, false
	if w := p.Wheel; p.Hover && (w.X != 0 || w.Y != 0) {
		if p.Shift && w.X == 0 {
			w = geom.V2(w.Y, 0)
		}
		offset = offset.Add(w.Scale(step * 3))
	}
	if p.Pressed {
		offset, took = s.press(l, p, offset)
	}
	switch {
	case !p.Down:
		s.LetGo()
	case s.dragV:
		if travel := l.VTrack.H - l.VThumb.H; travel > 0 {
			offset.Y = l.Start.Y + (p.At.Y-s.grab-l.VTrack.Y)/travel*(l.Content.Y-l.View.H)
		}
		took = true
	case s.dragH:
		if travel := l.HTrack.W - l.HThumb.W; travel > 0 {
			offset.X = l.Start.X + (p.At.X-s.grab-l.HTrack.X)/travel*(l.Content.X-l.View.W)
		}
		took = true
	}
	return l.Clamp(offset), took
}

// LetGo has the pointer let go of the thumb it drags.
func (s *Scrolling) LetGo() { s.dragV, s.dragH = false, false }

// press is offset after p presses l's bars, and whether they took the
// press: on a thumb to drag it, on a track to page it, on a styled button
// to scroll a line.
func (s *Scrolling) press(l Bars, p Pointer, offset geom.Vec2) (geom.Vec2, bool) {
	switch {
	case l.V && l.VTrack.Contains(p.At):
		if l.VThumb.Contains(p.At) {
			s.dragV, s.grab = true, p.At.Y-l.VThumb.Y
		} else if l.VThumb.H > 0 {
			offset.Y += page(p.At.Y < l.VThumb.Y, orView(p.Page.Y, l.View.H))
		}
	case l.H && l.HTrack.Contains(p.At):
		if l.HThumb.Contains(p.At) {
			s.dragH, s.grab = true, p.At.X-l.HThumb.X
		} else if l.HThumb.W > 0 {
			offset.X += page(p.At.X < l.HThumb.X, orView(p.Page.X, l.View.W))
		}
	case l.Over(p.At):
		part := l.PartAt(p.At)
		if by := p.Line * buttonWay(part); part&computed.BarHorizontal != 0 {
			offset.X += by
		} else {
			offset.Y += by
		}
	default:
		return offset, false
	}
	return offset, true
}

// buttonWay is the way a press on part scrolls: back, on, or not at all
// off the buttons.
func buttonWay(part computed.BarPart) float32 {
	if p := part.Part(); p == computed.BarBackStart || p == computed.BarBackEnd {
		return -1
	} else if p == computed.BarForwardStart || p == computed.BarForwardEnd {
		return 1
	}
	return 0
}

// Dragging reports whether a thumb is being dragged.
func (s *Scrolling) Dragging() bool { return s.dragV || s.dragH }

func orView(v, otherwise float32) float32 {
	if v == 0 {
		return otherwise
	}
	return v
}

func page(back bool, by float32) float32 {
	if back {
		return -by
	}
	return by
}
