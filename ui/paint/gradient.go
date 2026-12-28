package paint

import (
	"math"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/draw"
)

// gradient fills area, the padding box, rounded by radius, with g: the
// box cut into bands along the gradient line, each band's colour blended
// between its two edges, the line's ends held past the first and the
// last stop. Rounded, the bands fill the whole box inside a rounded clip
// (decision 0058), whose coverage anti-aliases the corners as Chrome does;
// inside a rounded overflow clip, that one is then the innermost, and the
// outer curve cuts the gradient as its rect.
//
// Turned or skewed, the bands reach a point past area, and its clip,
// turned with it, cuts them anti-aliased, as Chrome's edges are.
func (p *painter) gradient(area geom.Rect, radius radii, g *computed.Gradient, alpha float32) {
	xf := p.s.Transform()
	if xf.X.Y == 0 && xf.Y.X == 0 {
		p.gradientIn(area, radius, g, alpha, 0)
		return
	}
	if radius == (radii{}) {
		p.s.PushClip(area)
		defer p.s.PopClip()
	}
	p.gradientIn(area, radius, g, alpha, 1)
}

// gradientIn is gradient, a linear one's bands reaching bleed past area.
// A tile, cut by its view's clip, has none, so tiles meet edge to edge.
func (p *painter) gradientIn(area geom.Rect, radius radii, g *computed.Gradient, alpha, bleed float32) {
	if len(g.Stops) == 0 || area.W <= 0 || area.H <= 0 {
		return
	}
	if radius != (radii{}) {
		p.s.PushClipRounded(area, radius)
		defer p.s.PopClip()
	}
	switch g.Kind {
	case computed.ConicGradient:
		p.s.PushClip(area)
		p.conic(area, g, alpha)
		p.s.PopClip()
		return
	case computed.RadialGradient:
		p.s.PushClip(area)
		p.radial(area, g, alpha)
		p.s.PopClip()
		return
	case computed.LinearGradient:
	}
	d := lineDirection(g, area)
	span := float32(math.Abs(float64(area.W*d.X)) + math.Abs(float64(area.H*d.Y)))
	start := geom.V2(area.X+area.W/2, area.Y+area.H/2).Sub(d.Scale(span / 2))
	ramp, width, length := p.rampOf(g, span, span, span)
	r := grow(area, bleed)
	p.s.GradientRamp(
		r,
		cornersFrom(r, start),
		ramp,
		rampKind(g, draw.KindGradientLinear, draw.KindRepeatingLinear),
		geom.V3(d.X/length, d.Y/length, 0),
		width,
		fade(color.White, alpha),
	)
}

// rampKind is the draw kind of g: plain, or repeating for a repeating
// gradient.
func rampKind(g *computed.Gradient, plain, repeating int) int {
	if g.Repeating {
		return repeating
	}

	return plain
}

// cornersFrom is r's corners relative to origin, the UV of a gradient's
// quad: the gradient's space has its origin on its line.
func cornersFrom(r geom.Rect, origin geom.Vec2) [4]float32 {
	return [4]float32{r.X - origin.X, r.Y - origin.Y, r.X + r.W - origin.X, r.Y + r.H - origin.Y}
}

// lineDirection is the gradient line's unit direction in area: its angle,
// 0 up and clockwise, or, toward a corner, square to the diagonal through
// the two corners beside it.
func lineDirection(g *computed.Gradient, area geom.Rect) geom.Vec2 {
	if g.Corner != ([2]int8{}) {
		return geom.V2(float32(g.Corner[0])*area.H, float32(g.Corner[1])*area.W).Normalize()
	}
	a := float64(g.Angle) * math.Pi / 180
	return geom.V2(float32(math.Sin(a)), float32(-math.Cos(a)))
}

// encoded is c in encoded sRGB, premultiplied: what Chrome blends.
func encoded(c color.Color) [4]float32 {
	e := c.SRGB()
	return [4]float32{e[0] * c.A, e[1] * c.A, e[2] * c.A, c.A}
}

// centreOf is a conic or radial gradient's centre in area.
func centreOf(g *computed.Gradient, area geom.Rect) geom.Vec2 {
	return geom.V2(place(g.At.X, g.At.FromRight, area.X, area.W, 0), place(g.At.Y, g.At.FromBottom, area.Y, area.H, 0))
}

// conic fills area with the conic gradient g: one quad round its centre,
// a turn from its from angle, 0 up and clockwise, reading the ramp of a
// turn where each pixel's angle lies, a texel a device pixel of the turn
// at the farthest corner.
func (p *painter) conic(area geom.Rect, g *computed.Gradient, alpha float32) {
	c := centreOf(g, area)
	ramp, width, length := p.rampOf(g, 1, 1, 2*math.Pi*cornerReach(area, c, 1, 1))
	r := grow(area, 1)
	p.s.GradientRamp(
		r,
		cornersFrom(r, c),
		ramp,
		rampKind(g, draw.KindGradientConic, draw.KindRepeatingConic),
		geom.V3(float32(float64(g.Angle)*math.Pi/180), 1/length, 0),
		width,
		fade(color.White, alpha),
	)
}

// radialRadii are a radial gradient's radii across and down in area, as
// CSS sizes it: its explicit size, else to its closest or farthest side,
// or through its closest or farthest corner, an ellipse keeping its sides'
// proportions.
func radialRadii(g *computed.Gradient, area geom.Rect, c geom.Vec2) (float32, float32) {
	if g.Sized {
		return sizedRadii(g, area)
	}
	l, r := abs32(c.X-area.X), abs32(area.X+area.W-c.X)
	t, b := abs32(c.Y-area.Y), abs32(area.Y+area.H-c.Y)
	near, far := geom.V2(min(l, r), min(t, b)), geom.V2(max(l, r), max(t, b))
	var rx, ry float32
	switch g.Size {
	case computed.ClosestSide:
		rx, ry = near.X, near.Y
		if g.Circle {
			rx = min(near.X, near.Y)
			ry = rx
		}
	case computed.FarthestSide:
		rx, ry = far.X, far.Y
		if g.Circle {
			rx = max(far.X, far.Y)
			ry = rx
		}
	case computed.ClosestCorner:
		rx, ry = near.X*math.Sqrt2, near.Y*math.Sqrt2
		if g.Circle {
			rx = near.Len()
			ry = rx
		}
	case computed.FarthestCorner:
		rx, ry = far.X*math.Sqrt2, far.Y*math.Sqrt2
		if g.Circle {
			rx = far.Len()
			ry = rx
		}
	}
	return max(rx, 1e-3), max(ry, 1e-3)
}

func abs32(v float32) float32 { return float32(math.Abs(float64(v))) }

// radial fills area with the radial gradient g: one quad round its
// centre, reading the ramp of its line, the horizontal radius long as
// CSS counts its stops, where each pixel's distance in radii lies, out
// to the farthest corner.
func (p *painter) radial(area geom.Rect, g *computed.Gradient, alpha float32) {
	c := centreOf(g, area)
	rx, ry := radialRadii(g, area, c)
	reach := cornerReach(area, c, rx, ry)
	ramp, width, length := p.rampOf(g, rx, rx*reach, rx*reach)
	r := grow(area, 1)
	p.s.GradientRamp(
		r,
		cornersFrom(r, c),
		ramp,
		rampKind(g, draw.KindGradientRadial, draw.KindRepeatingRadial),
		geom.V3(1/rx, 1/ry, rx/length),
		width,
		fade(color.White, alpha),
	)
}
