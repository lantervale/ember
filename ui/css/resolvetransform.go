//ember:token-free
package css

import (
	"math"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/values"
)

// resolveTransforms is transform's list of functions on the element.
func (x *ctx) resolveTransforms(list []specifiedTransformOp) []computed.TransformOp {
	if list == nil {
		return nil
	}

	out := make([]computed.TransformOp, len(list))
	for i, s := range list {
		out[i] = x.resolveTransformOp(s)
	}

	return out
}

// resolveTransformOp is one transform function on the element: its
// lengths in the element's units, its angles in radians, its numbers
// worked out.
func (x *ctx) resolveTransformOp(s specifiedTransformOp) computed.TransformOp {
	a := s.args
	length := func(i int) computed.Length { return x.resolveLength(values.NewSize(computed.Fixed, a[i])) }
	num := func(i int) float32 { return x.resolveNumber(a[i]) }
	rad := func(i int) float32 { return float32(x.resolveAngle(a[i]) * math.Pi / 180) }

	var op computed.TransformOp
	switch s.name {
	case fnTranslate, fnTranslateX, fnTranslateY:
		op.Kind = computed.Translate
		op.X, op.Y = computed.Px(0), computed.Px(0)
		if s.name == fnTranslateY {
			op.Y = length(0)
		} else {
			op.X = length(0)
			if len(a) > 1 {
				op.Y = length(1)
			}
		}
	case fnScale, fnScaleX, fnScaleY:
		op.Kind = computed.ScaleOp
		op.A[0], op.A[1] = 1, 1
		switch s.name {
		case fnScaleX:
			op.A[0] = num(0)
		case fnScaleY:
			op.A[1] = num(0)
		default:
			op.A[0], op.A[1] = num(0), num(0)
			if len(a) > 1 {
				op.A[1] = num(1)
			}
		}
	case fnRotate:
		op.Kind = computed.Rotate
		op.A[0] = rad(0)
	case fnSkew, fnSkewX, fnSkewY:
		op.Kind = computed.Skew
		switch s.name {
		case fnSkewY:
			op.A[1] = rad(0)
		default:
			op.A[0] = rad(0)
			if len(a) > 1 {
				op.A[1] = rad(1)
			}
		}
	case fnMatrix:
		op.Kind = computed.Matrix
		copy(op.A[:], s.raw)
	default:
		return x.resolveTransformOp3D(s)
	}

	return op
}

// resolveTransformOp3D is the transform function that moves the box out
// of the page, on the element.
func (x *ctx) resolveTransformOp3D(s specifiedTransformOp) computed.TransformOp {
	a := s.args
	length := func(i int) computed.Length { return x.resolveLength(values.NewSize(computed.Fixed, a[i])) }
	num := func(i int) float32 { return x.resolveNumber(a[i]) }
	rad := func(i int) float32 { return float32(x.resolveAngle(a[i]) * math.Pi / 180) }

	op := computed.TransformOp{X: computed.Px(0), Y: computed.Px(0)}
	switch s.name {
	case fnTranslateZ:
		op.Kind = computed.Translate
		op.Depth = length(0).Px
	case fnTranslate3D:
		op.Kind = computed.Translate
		op.X = length(0)
		op.Y = length(1)
		op.Depth = length(2).Px
	case fnScaleZ:
		op.Kind = computed.ScaleOp
		op.A[0], op.A[1] = 1, 1
		op.Depth = num(0) - 1
	case fnScale3D:
		op.Kind = computed.ScaleOp
		op.A[0], op.A[1] = num(0), num(1)
		op.Depth = num(2) - 1
	case fnRotateX, fnRotateY, fnRotateZ:
		op.Kind = computed.Rotate
		op.A[0] = rad(0)
		op.Axis = namedAxes[s.name[len(s.name)-1:]]
	case fnRotate3D:
		op.Kind = computed.Rotate
		op.Axis = [3]float32{num(0), num(1), num(2)}
		op.A[0] = rad(3)
	case fnPerspective:
		op.Kind = computed.Perspective
		if !s.none {
			op.A[0] = length(0).Px
		}
	case fnMatrix3D:
		op.Kind = computed.Matrix3D
		copy(op.M[:], s.raw)
	}

	return op
}

// resolveTranslation is translate on the element: its lengths of the
// border box, the third in pixels.
func (x *ctx) resolveTranslation(s specifiedTranslation) computed.Translation {
	if s.none {
		return computed.Translation{}
	}

	t := computed.Translation{X: x.resolveLength(s.lengths[0]), Y: computed.Px(0), Set: true}
	if len(s.lengths) > 1 {
		t.Y = x.resolveLength(s.lengths[1])
	}
	if len(s.lengths) > 2 {
		t.Z = x.resolveLength(s.lengths[2]).Px
	}

	return t
}

// resolveRotation is rotate on the element: its angle in degrees.
func (x *ctx) resolveRotation(s specifiedRotation) computed.Rotation {
	if s.none {
		return computed.Rotation{}
	}

	return computed.Rotation{Deg: float32(x.resolveAngle(s.deg)), Axis: s.axis, Set: true}
}

// resolveScaling is scale on the element: its numbers worked out, one for
// both axes, the third 1 when none is written.
func (x *ctx) resolveScaling(s specifiedScaling) computed.Scaling {
	if s.none {
		return computed.Scaling{}
	}

	out := computed.Scaling{X: x.resolveNumber(s.nums[0]), Z: 1, Set: true}
	out.Y = out.X
	if len(s.nums) > 1 {
		out.Y = x.resolveNumber(s.nums[1])
	}
	if len(s.nums) > 2 {
		out.Z = x.resolveNumber(s.nums[2])
	}

	return out
}
