//ember:token-free
package css

import "github.com/lantervale/ember/internal/computed"

// How the longhands of a shape move: clip, border-shape, object-view-box and the
// offsets of a path.

// clipRects interpolates two rect()s edge by edge where both have their
// auto edges on the same sides, as Chrome does; any other two flip.
//
//nolint:gochecknoglobals // an interpolation, fixed
var clipRects = interp[computed.ClipRect]{
	lerp: func(a, b computed.ClipRect, t float32) (computed.ClipRect, bool) {
		if !a.Set || !b.Set || a.Auto != b.Auto {
			return a, false
		}
		out := b
		out.Edges = computed.Sides[float32]{
			Top: lerpf(a.Edges.Top, b.Edges.Top, t), Right: lerpf(a.Edges.Right, b.Edges.Right, t),
			Bottom: lerpf(a.Edges.Bottom, b.Edges.Bottom, t), Left: lerpf(a.Edges.Left, b.Edges.Left, t),
		}
		return out, true
	},
	equal: same[computed.ClipRect],
}

// borderShapes interpolates two border-shapes shape by shape, as clip-path
// moves its shapes, one without an inner shape taking its outer one.
//
//nolint:gochecknoglobals // an interpolation, fixed
var borderShapes = interp[computed.BorderShape]{
	lerp: func(a, b computed.BorderShape, t float32) (computed.BorderShape, bool) {
		if a.None() || b.None() {
			return a, false
		}
		a, b = boxedLike(a, b), boxedLike(b, a)
		outer, outerOK := clipPaths.lerp(a.Outer, b.Outer, t)
		inner, innerOK := clipPaths.lerp(innerShape(a), innerShape(b), t)
		out := computed.BorderShape{Outer: outer, Inner: inner, HasInner: a.HasInner || b.HasInner}
		return out, outerOK && innerOK
	},
	equal: func(a, b computed.BorderShape) bool { return a.Equal(&b) },
}

// boxedLike is a, a lone shape written without its box taking the boxes
// of other's two shapes, as Chrome moves one toward the other.
func boxedLike(a, other computed.BorderShape) computed.BorderShape {
	if a.HasInner || !other.HasInner || a.Outer.Box != computed.ShapeBoxUnset {
		return a
	}
	a.Inner = a.Outer
	a.Outer.Box = other.Outer.Box
	a.Inner.Box = other.Inner.Box
	a.HasInner = true
	return a
}

// innerShape is b's inner shape, or its outer one in the inner's place:
// the border box written where it was the outer's unwritten box.
func innerShape(b computed.BorderShape) computed.ClipPath {
	if b.HasInner {
		return b.Inner
	}
	inner := b.Outer
	if inner.Box == computed.ShapeBoxUnset {
		inner.Box = computed.ShapeBorderBox
	}
	return inner
}

// viewBoxes interpolates two view boxes of the same function, rect()'s
// auto edges alike, value by value, and adds them so; any other two flip.
//
//nolint:gochecknoglobals // an interpolation, fixed
var viewBoxes = interp[computed.ObjectViewBox]{
	lerp: func(a, b computed.ObjectViewBox, t float32) (computed.ObjectViewBox, bool) {
		if !viewBoxesAlike(a, b) {
			return a, false
		}
		out := b
		for i := range out.Values {
			l, ok := lerpLength(a.Values[i], b.Values[i], t, i >= 2 && b.Kind == computed.ViewBoxXywh)
			if !ok {
				return a, false
			}
			out.Values[i] = l
		}
		return out, true
	},
	equal: func(a, b computed.ObjectViewBox) bool { return a == b },
	add: func(a, b computed.ObjectViewBox, _ bool) (computed.ObjectViewBox, bool) {
		if !viewBoxesAlike(a, b) {
			return b, false
		}
		sum := b
		for i := range sum.Values {
			l, ok := addLength(a.Values[i], b.Values[i])
			if !ok {
				return b, false
			}
			sum.Values[i] = l
		}
		return sum, true
	},
}

// viewBoxesAlike reports two view boxes that move one into the other:
// the same function other than none, their auto edges the same.
func viewBoxesAlike(a, b computed.ObjectViewBox) bool {
	return a.Kind == b.Kind && a.Kind != computed.ViewBoxNone && a.Auto == b.Auto
}

//nolint:gochecknoglobals // an interpolation, fixed
var offsetPaths = interp[computed.OffsetPath]{
	lerp:  lerpOffsetPath,
	equal: func(a, b computed.OffsetPath) bool { return a.Equal(&b) },
}

// lerpOffsetPath moves two rays of one size, contain and start alike, or
// two shapes as clip-path does; any other two flip.
func lerpOffsetPath(a, b computed.OffsetPath, t float32) (computed.OffsetPath, bool) {
	if a.IsRay != b.IsRay || a.Shape.Box != b.Shape.Box {
		return a, false
	}
	if !a.IsRay {
		shape, ok := clipPaths.lerp(a.Shape, b.Shape, t)
		return computed.OffsetPath{Shape: shape}, ok
	}

	ra, rb := a.Ray, b.Ray
	if ra.Size != rb.Size || ra.Contain != rb.Contain || ra.AtSet != rb.AtSet {
		return a, false
	}
	out := b
	out.Ray.Deg = lerpf(ra.Deg, rb.Deg, t)
	for i := range out.Ray.At {
		out.Ray.At[i], _ = lerpLength(ra.At[i], rb.At[i], t, false)
	}
	return out, true
}

//nolint:gochecknoglobals // an interpolation, fixed
var offsetPlaces = interp[computed.OffsetPlace]{
	lerp: func(a, b computed.OffsetPlace, t float32) (computed.OffsetPlace, bool) {
		if a.Kind != computed.PlaceAt || b.Kind != computed.PlaceAt {
			return a, a == b
		}
		out := computed.OffsetPlace{Kind: computed.PlaceAt}
		for i := range out.At {
			out.At[i], _ = lerpLength(a.At[i], b.At[i], t, false)
		}
		return out, true
	},
	equal: same[computed.OffsetPlace],
}

//nolint:gochecknoglobals // an interpolation, fixed
var offsetRotations = interp[computed.OffsetRotation]{
	lerp: func(a, b computed.OffsetRotation, t float32) (computed.OffsetRotation, bool) {
		if a.Auto != b.Auto {
			return a, false
		}
		return computed.OffsetRotation{Auto: a.Auto, Deg: lerpf(a.Deg, b.Deg, t)}, true
	},
	equal: same[computed.OffsetRotation],
}
