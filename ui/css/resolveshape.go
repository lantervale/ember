//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/outline"
)

// resolveShape is a basic shape in its reference box on the element: each
// length worked out, a url() followed to the page's SVG clipPath.
func (x *ctx) resolveShape(s specifiedShape) computed.ClipPath {
	if s.ref != "" {
		return x.resolveReference(s.ref)
	}

	c := computed.ClipPath{
		Shape:   s.shape,
		Box:     s.box,
		AtSet:   s.atSet,
		Path:    s.path,
		EvenOdd: s.evenOdd,
	}
	c.Inset = computed.Sides[computed.Length]{
		Top:    x.resolveLength(s.inset[0]),
		Right:  x.resolveLength(s.inset[1]),
		Bottom: x.resolveLength(s.inset[2]),
		Left:   x.resolveLength(s.inset[3]),
	}
	c.Round = computed.Corners[computed.Size[computed.Length]]{
		TopLeft:     x.resolveCorner(s.round[0]),
		TopRight:    x.resolveCorner(s.round[1]),
		BottomRight: x.resolveCorner(s.round[2]),
		BottomLeft:  x.resolveCorner(s.round[3]),
	}
	for i, r := range s.radius {
		c.Radius[i] = computed.ShapeRadius{Side: r.side, Length: x.resolveLength(r.length)}
	}
	c.At = x.resolvePoint(s.at)
	if len(s.points) > 0 {
		c.Points = make([][2]computed.Length, len(s.points))
		for i, p := range s.points {
			c.Points[i] = x.resolvePoint(p)
		}
	}
	c.PolygonRound = x.resolveLength(s.polygonRound)
	c.Start = x.resolvePoint(s.start)
	if len(s.commands) > 0 {
		c.Commands = make([]computed.ShapeCommand, len(s.commands))
		for i, cmd := range s.commands {
			c.Commands[i] = x.resolveCommand(cmd)
		}
	}

	return c
}

// resolvePoint is a pair of lengths on the element.
func (x *ctx) resolvePoint(p [2]specifiedLength) [2]computed.Length {
	return [2]computed.Length{x.resolveLength(p[0]), x.resolveLength(p[1])}
}

// resolveCommand is one command of shape() on the element.
func (x *ctx) resolveCommand(s specifiedCommand) computed.ShapeCommand {
	cmd := computed.ShapeCommand{
		Op:       s.op,
		By:       s.by,
		To:       x.resolvePoint(s.to),
		Controls: s.controls,
		Radius:   x.resolvePoint(s.radius),
		Rotate:   float32(x.resolveAngle(s.rotate)),
		CW:       s.cw,
		Large:    s.large,
	}
	for i, control := range s.control {
		cmd.Control[i] = computed.ShapeControl{At: x.resolvePoint(control.at), From: control.from}
	}

	return cmd
}

// resolveReference is clip-path: url(), its address kept. One to a
// clipPath of an svg element of the page, by its fragment, clips by that
// clipPath's shapes as a path() in the box's space (clipPathUnits
// userSpaceOnUse); one to nothing, to anything else or to a clipPath of
// objectBoundingBox units, which ember does not draw, clips nothing.
func (x *ctx) resolveReference(address string) computed.ClipPath {
	c := computed.ClipPath{Ref: address}
	id, local := strings.CutPrefix(address, "#")
	if x.node == nil || !local || id == "" {
		return c
	}
	x.perNode = true
	markup, ok := clipPathMarkup(x.node, id)
	if !ok {
		return c
	}
	d, evenOdd, userSpace := clipPathData(markup)
	if !userSpace {
		return c
	}
	_, data, parsed := outline.Parse(d)
	if !parsed || data == "" {
		return c
	}
	c.Shape = computed.ShapePath
	c.Path = data
	c.EvenOdd = evenOdd

	return c
}

// resolveBorderShape is border-shape on the element: its shapes resolved.
func (x *ctx) resolveBorderShape(s specifiedBorderShape) computed.BorderShape {
	if s.none {
		return computed.BorderShape{}
	}
	b := computed.BorderShape{Outer: x.resolveShape(s.outer), HasInner: s.hasInner}
	if s.hasInner {
		b.Inner = x.resolveShape(s.inner)
	}

	return b
}

// resolveViewBox is object-view-box on the element: its four values
// resolved, the auto edges kept.
func (x *ctx) resolveViewBox(s specifiedViewBox) computed.ObjectViewBox {
	b := computed.ObjectViewBox{Kind: s.kind, Auto: s.auto}
	for i, v := range s.values {
		b.Values[i] = x.resolveLength(v)
	}

	return b
}

// resolveOffsetPath is offset-path on the element: its ray's angle and
// start, or its shape, resolved.
func (x *ctx) resolveOffsetPath(s specifiedOffsetPath) computed.OffsetPath {
	p := computed.OffsetPath{IsRay: s.isRay}
	if !s.isRay {
		p.Shape = x.resolveShape(s.shape)
		return p
	}
	p.Shape.Box = s.shape.box
	p.Ray = computed.Ray{
		Deg:     float32(x.resolveAngle(s.ray.deg)),
		Size:    s.ray.size,
		Contain: s.ray.contain,
		AtSet:   s.ray.atSet,
	}
	if s.ray.atSet {
		p.Ray.At = x.resolvePoint(s.ray.at)
	}

	return p
}

// resolveOffsetPlace is offset-position or offset-anchor on the element.
func (x *ctx) resolveOffsetPlace(s specifiedOffsetPlace) computed.OffsetPlace {
	p := computed.OffsetPlace{Kind: s.kind}
	if s.kind == computed.PlaceAt {
		p.At = x.resolvePoint(s.at)
	}

	return p
}

// resolveOffsetRotate is offset-rotate on the element: its angle in
// degrees, reverse 180 more.
func (x *ctx) resolveOffsetRotate(s specifiedOffsetRotation) computed.OffsetRotation {
	r := computed.OffsetRotation{Auto: s.auto, Deg: float32(x.resolveAngle(s.deg))}
	if s.reverse {
		r.Deg += 180
	}

	return r
}

// resolveClipRect is clip on the element: each edge in pixels, the auto
// ones kept.
func (x *ctx) resolveClipRect(s specifiedClipRect) computed.ClipRect {
	r := computed.ClipRect{Set: s.set}
	edges := [4]float32{}
	for i, e := range s.edges {
		if !s.auto[i] {
			edges[i] = x.resolveLength(e).At(0)
		}
	}
	r.Edges = computed.Sides[float32]{Top: edges[0], Right: edges[1], Bottom: edges[2], Left: edges[3]}
	r.Auto = computed.Sides[bool]{Top: s.auto[0], Right: s.auto[1], Bottom: s.auto[2], Left: s.auto[3]}

	return r
}
