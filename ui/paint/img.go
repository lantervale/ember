package paint

import (
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// img draws an img element's picture, its src or the candidate it chose
// found through Images, at its pixels over the density it was chosen
// for, in its content box by object-fit and object-position, cut to the box where
// it overflows; a src Images doesn't find draws as a broken image. The box
// and the picture snap to device pixels as Chrome's do, so a pixelated
// picture's texels fall on whole pixels as a background's do.
func (p *painter) img(e entry, alpha float32) {
	src, _ := dom.Picture(e.b.Node)
	st := shown(e.b)
	if v := p.shapes(src); v != nil {
		p.shapesImg(e, v, st, alpha)
		return
	}
	tex := p.find(computed.Image{Source: src}, st)
	if tex == nil {
		if dom.AsksForPicture(e.b.Node) && p.image != nil && !e.b.Loading {
			p.brokenImage(e, alpha)
		}
		return
	}
	size := tex.Size().Scale(1 / dom.Density(e.b.Node))
	if size.X <= 0 || size.Y <= 0 {
		return
	}
	box := p.snap(content(e))
	place := p.placed(box, size, st)
	p.drew(src, tex, st, geom.V2(place.whole.W, place.whole.H))
	if place.clipped {
		p.s.PushClip(place.clip)
		defer p.s.PopClip()
	}
	p.s.SmoothImage(place.whole, tex, texels(tex), fade(color.White, alpha))
}

// elementPicture draws the picture of e cut to its round corners, tinted where a selection
// holds it, as Chrome's.
func (p *painter) elementPicture(e entry, alpha float32) {
	if p.cutToCorners(e) {
		defer p.s.PopClip()
	}

	p.img(e, alpha)
	if p.sel == nil || !p.sel.Holds(e.b.Node) {
		return
	}

	back, _ := p.selectionColors(shown(e.b), color.Color{}, alpha)
	p.s.Rect(p.snap(content(e)), back)
}

// placement is where a replaced element's picture is drawn: whole, the
// picture's own rectangle, cut to clip where clipped.
type placement struct {
	whole   geom.Rect
	clip    geom.Rect
	clipped bool
}

// placed is where a picture of natural size goes in box, the content box
// of an element of style st: its object-view-box placed by object-fit and
// object-position as the whole picture is without one, the picture drawn
// round it at the scale it lands at; cut to box where it overflows.
func (p *painter) placed(box geom.Rect, natural geom.Vec2, st *computed.Computed) placement {
	kept, cropped := st.ObjectViewBox.In(natural)
	if !cropped {
		at, overflows := objectFit(st.ObjectFit, box, natural, st.ObjectPosition)
		return placement{whole: p.snap(at), clip: box, clipped: overflows}
	}
	at, _ := objectFit(st.ObjectFit, box, geom.V2(kept.W, kept.H), st.ObjectPosition)
	at = p.snap(at)
	scaleX := at.W / kept.W
	scaleY := at.H / kept.H
	drawn := geom.Rect{
		X: at.X - kept.X*scaleX,
		Y: at.Y - kept.Y*scaleY,
		W: natural.X * scaleX,
		H: natural.Y * scaleY,
	}

	return placement{whole: drawn, clip: box, clipped: true}
}

// shapesImg draws an img whose picture is drawn from shapes: placed as
// one of pixels, of the size it asks for, or its content box's where it
// asks for none, and drawn at the size it lands at.
func (p *painter) shapesImg(e entry, v Vector, st *computed.Computed, alpha float32) {
	area := p.snap(content(e))
	if area.W <= 0 || area.H <= 0 {
		return
	}
	in, density := v.Intrinsic(), dom.Density(e.b.Node)
	in.Width, in.Height = in.Width/density, in.Height/density
	natural := in.Natural(geom.V2(area.W, area.H))
	if in.Width <= 0 || in.Height <= 0 {
		// no natural size of its own: no view box cuts it
		st = withoutViewBox(st)
	}
	place := p.placed(area, natural, st)
	at := place.whole
	if at.W <= 0 || at.H <= 0 {
		return
	}
	tint := fade(color.White, alpha)
	within := at
	if place.clipped {
		within = place.clip
		p.s.PushClip(place.clip)
		defer p.s.PopClip()
	}
	if p.large(at) && p.shapesInTiles(v, at, within, tint) {
		return
	}
	if tex := p.drawn(v, geom.V2(at.W, at.H)); tex != nil {
		p.s.SmoothImage(at, tex, whole, tint)
	}
}

// withoutViewBox is st with no object-view-box, a copy where it has one.
func withoutViewBox(st *computed.Computed) *computed.Computed {
	if st.ObjectViewBox.Kind == computed.ViewBoxNone {
		return st
	}
	plain := st.Clone()
	plain.OwnRare().ObjectViewBox = computed.ObjectViewBox{}

	return plain
}

// objectFit is where a picture of natural size goes in box by fit, placed
// by position as a background image is, and whether it overflows box.
func objectFit(
	fit computed.ObjectFit, box geom.Rect, natural geom.Vec2, position computed.BackgroundPosition,
) (geom.Rect, bool) {
	size := natural
	switch fit {
	case computed.FitFill:
		return box, false
	case computed.FitContain:
		size = natural.Scale(min(box.W/natural.X, box.H/natural.Y))
	case computed.FitCover:
		size = natural.Scale(max(box.W/natural.X, box.H/natural.Y))
	case computed.FitScaleDown:
		size = natural.Scale(min(1, box.W/natural.X, box.H/natural.Y))
	case computed.FitNone:
	}
	r := geom.Rect{
		X: place(position.X, position.FromRight, box.X, box.W, size.X),
		Y: place(position.Y, position.FromBottom, box.Y, box.H, size.Y),
		W: size.X, H: size.Y,
	}
	return r, size.X > box.W || size.Y > box.H
}
