package cascade

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/outline"
	"github.com/lantervale/ember/internal/values"
)

// resolveShape is a basic shape in its reference box on the element: each
// length worked out, a url() followed to the page's SVG clipPath.
func (x *ctx) resolveShape(s values.Shape) computed.ClipPath {
	if s.Ref != "" {
		return x.resolveReference(s.Ref)
	}

	c := computed.ClipPath{
		Shape:   s.Shape,
		Box:     s.Box,
		AtSet:   s.AtSet,
		Path:    s.Path,
		EvenOdd: s.EvenOdd,
	}
	c.Inset = computed.Sides[computed.Length]{
		Top:    x.resolveLength(s.Inset[0]),
		Right:  x.resolveLength(s.Inset[1]),
		Bottom: x.resolveLength(s.Inset[2]),
		Left:   x.resolveLength(s.Inset[3]),
	}
	c.Round = computed.Corners[computed.Size[computed.Length]]{
		TopLeft:     x.resolveCorner(s.Round[0]),
		TopRight:    x.resolveCorner(s.Round[1]),
		BottomRight: x.resolveCorner(s.Round[2]),
		BottomLeft:  x.resolveCorner(s.Round[3]),
	}
	for i, r := range s.Radius {
		c.Radius[i] = computed.ShapeRadius{Side: r.Side, Length: x.resolveLength(r.Length).NotBelowZero()}
	}
	c.At = x.resolvePoint(s.At)
	if len(s.Points) > 0 {
		c.Points = make([][2]computed.Length, len(s.Points))
		for i, p := range s.Points {
			c.Points[i] = x.resolvePoint(p)
		}
	}
	c.PolygonRound = x.resolveLength(s.PolygonRound).NotBelowZero()
	c.Start = x.resolvePoint(s.Start)
	if len(s.Commands) > 0 {
		c.Commands = make([]computed.ShapeCommand, len(s.Commands))
		for i, cmd := range s.Commands {
			c.Commands[i] = x.resolveCommand(cmd)
		}
	}

	return c
}

// resolvePoint is a pair of lengths on the element.
func (x *ctx) resolvePoint(p [2]values.Size) [2]computed.Length {
	return [2]computed.Length{x.resolveLength(p[0]), x.resolveLength(p[1])}
}

// resolveCommand is one command of shape() on the element.
func (x *ctx) resolveCommand(s values.Command) computed.ShapeCommand {
	cmd := computed.ShapeCommand{
		Op:       s.Op,
		By:       s.By,
		To:       x.resolvePoint(s.To),
		Controls: s.Controls,
		Radius:   x.resolvePoint(s.Radius),
		Rotate:   float32(x.resolveAngle(s.Rotate)),
		CW:       s.Cw,
		Large:    s.Large,
	}
	for i, control := range s.Control {
		cmd.Control[i] = computed.ShapeControl{At: x.resolvePoint(control.At), From: control.From}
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

// clipPathMarkup is the markup of the clipPath of id in the svg elements
// of n's document, false where there is none.
func clipPathMarkup(n *dom.Node, id string) (string, bool) {
	root := n
	for dom.ParentOf(root) != nil {
		root = dom.ParentOf(root)
	}
	var found string
	var walk func(*dom.Node) bool
	walk = func(e *dom.Node) bool {
		if dom.TagOf(e) == dom.Svg {
			if markup, ok := clipPathIn(dom.MarkupOf(e), id); ok {
				found = markup
				return true
			}
		}
		for child := range dom.ChildrenOf(e) {
			if walk(child) {
				return true
			}
		}
		return false
	}
	return found, walk(root)
}

// resolveBorderShape is border-shape on the element: its shapes resolved.
func (x *ctx) resolveBorderShape(s values.BorderShape) computed.BorderShape {
	if s.None {
		return computed.BorderShape{}
	}
	b := computed.BorderShape{Outer: x.resolveShape(s.Outer), HasInner: s.HasInner}
	if s.HasInner {
		b.Inner = x.resolveShape(s.Inner)
	}

	return b
}

// resolveViewBox is object-view-box on the element: its four values
// resolved, the auto edges kept.
func (x *ctx) resolveViewBox(s values.ViewBox) computed.ObjectViewBox {
	b := computed.ObjectViewBox{Kind: s.Kind, Auto: s.Auto}
	for i, v := range s.Values {
		b.Values[i] = x.resolveLength(v)
	}

	return b
}

// resolveOffsetPath is offset-path on the element: its ray's angle and
// start, or its shape, resolved.
func (x *ctx) resolveOffsetPath(s values.OffsetPath) computed.OffsetPath {
	p := computed.OffsetPath{IsRay: s.IsRay}
	if !s.IsRay {
		p.Shape = x.resolveShape(s.Shape)
		return p
	}
	p.Shape.Box = s.Shape.Box
	p.Ray = computed.Ray{
		Deg:     float32(x.resolveAngle(s.Ray.Deg)),
		Size:    s.Ray.Size,
		Contain: s.Ray.Contain,
		AtSet:   s.Ray.AtSet,
	}
	if s.Ray.AtSet {
		p.Ray.At = x.resolvePoint(s.Ray.At)
	}

	return p
}

// resolveOffsetPlace is offset-position or offset-anchor on the element.
func (x *ctx) resolveOffsetPlace(s values.OffsetPlace) computed.OffsetPlace {
	p := computed.OffsetPlace{Kind: s.Kind}
	if s.Kind == computed.PlaceAt {
		p.At = x.resolvePoint(s.At)
	}

	return p
}

// resolveOffsetRotate is offset-rotate on the element: its angle in
// degrees, reverse 180 more.
func (x *ctx) resolveOffsetRotate(s values.OffsetRotation) computed.OffsetRotation {
	r := computed.OffsetRotation{Auto: s.Auto, Deg: float32(x.resolveAngle(s.Deg))}
	if s.Reverse {
		r.Deg += 180
	}

	return r
}

// resolveClipRect is clip on the element: each edge in pixels, the auto
// ones kept.
func (x *ctx) resolveClipRect(s values.ClipRect) computed.ClipRect {
	r := computed.ClipRect{Set: s.Set}
	edges := [4]float32{}
	for i, e := range s.Edges {
		if !s.Auto[i] {
			edges[i] = x.resolveLength(e).At(0)
		}
	}
	r.Edges = computed.Sides[float32]{Top: edges[0], Right: edges[1], Bottom: edges[2], Left: edges[3]}
	r.Auto = computed.Sides[bool]{Top: s.Auto[0], Right: s.Auto[1], Bottom: s.Auto[2], Left: s.Auto[3]}

	return r
}
