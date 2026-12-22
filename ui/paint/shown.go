package paint

import (
	"math"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/exif"
)

// Shown has paint tell shown, for each picture Images finds that it
// draws, how many device pixels the whole picture covers there, across
// and down as the picture stands upright: the most of its pixels that
// draw can use, so a host may decode it down to that size (decision
// 0280). A picture drawn pixelated tells its natural size, every texel
// of it shown. It is told once a draw, the same picture as many times as
// it is drawn.
func Shown(shown func(name string, pixels geom.Vec2)) Option {
	return func(p *painter) { p.shown = shown }
}

// drew tells Shown that the picture name, found as tex for an element of
// style st, is drawn size points large, its whole picture as it shows,
// under the surface's transform.
func (p *painter) drew(name string, tex *twod.Texture, st *computed.Computed, size geom.Vec2) {
	if p.shown == nil || name == "" || tex == nil {
		return
	}
	px := size.Scale(p.pixelsAcross())
	if st != nil && st.ImageRendering == computed.RenderPixelated {
		px = tex.Size()
	}
	if st != nil && st.ImageOrientation == computed.OrientNone && p.orientation != nil &&
		exif.Swaps(p.orientation(name)) {
		px = geom.V2(px.Y, px.X)
	}
	p.shown(name, px)
}

// pixelsAcross is how many device pixels a point of the surface takes now:
// the paint's scale, more where a transform scales up what is drawn. A
// transform scaling down counts as none, so an offscreen picture, whose
// transform may hold the device's scale already, never asks for less
// than the page around it.
func (p *painter) pixelsAcross() float32 {
	scale := p.scale
	if scale <= 0 {
		scale = 1
	}
	det := func(xf geom.Transform2D) float64 { return math.Abs(float64(xf.X.X*xf.Y.Y - xf.X.Y*xf.Y.X)) }
	base, now := det(p.base), det(p.s.Transform())
	if base <= 0 || now <= base {
		return scale
	}
	return scale * float32(math.Sqrt(now/base))
}

// borderShown is the size a border image of natural size is drawn at as a
// whole over r: each slice scaled as its side is drawn thick, the middle
// column and row as they stretch, the edges along them; the largest of
// those scales the whole picture.
func borderShown(r geom.Rect, natural geom.Vec2, slice, widths computed.Sides[float32]) geom.Vec2 {
	if slice == (computed.Sides[float32]{}) {
		return geom.V2(r.W, r.H)
	}
	k := max(ratioOf(widths.Top, slice.Top), ratioOf(widths.Bottom, slice.Bottom),
		ratioOf(widths.Left, slice.Left), ratioOf(widths.Right, slice.Right),
		ratioOf(r.W-widths.Left-widths.Right, natural.X-slice.Left-slice.Right),
		ratioOf(r.H-widths.Top-widths.Bottom, natural.Y-slice.Top-slice.Bottom))
	return natural.Scale(k)
}

// ratioOf is w over s, 0 where s is none.
func ratioOf(w, s float32) float32 {
	if s <= 0 {
		return 0
	}
	return w / s
}
