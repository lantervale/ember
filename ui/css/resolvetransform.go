//ember:token-free
package css

import (
	"math"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// resolveTransforms is transform's list of functions on the element.
func (x *ctx) resolveTransforms(list []values.TransformOp) []computed.TransformOp {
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
func (x *ctx) resolveTransformOp(s values.TransformOp) computed.TransformOp {
	a := s.Args
	length := func(i int) computed.Length { return x.resolveLength(values.NewSize(computed.Fixed, a[i])) }
	num := func(i int) float32 { return x.resolveNumber(a[i]) }
	rad := func(i int) float32 { return float32(x.resolveAngle(a[i]) * math.Pi / 180) }

	var op computed.TransformOp
	switch s.Name {
	case values.TransformTranslate, values.TransformTranslateX, values.TransformTranslateY:
		op.Kind = computed.Translate
		op.X, op.Y = computed.Px(0), computed.Px(0)
		if s.Name == values.TransformTranslateY {
			op.Y = length(0)
		} else {
			op.X = length(0)
			if len(a) > 1 {
				op.Y = length(1)
			}
		}
	case values.TransformScale, values.TransformScaleX, values.TransformScaleY:
		op.Kind = computed.ScaleOp
		op.A[0], op.A[1] = 1, 1
		switch s.Name {
		case values.TransformScaleX:
			op.A[0] = num(0)
		case values.TransformScaleY:
			op.A[1] = num(0)
		default:
			op.A[0], op.A[1] = num(0), num(0)
			if len(a) > 1 {
				op.A[1] = num(1)
			}
		}
	case values.TransformRotate:
		op.Kind = computed.Rotate
		op.A[0] = rad(0)
	case values.TransformSkew, values.TransformSkewX, values.TransformSkewY:
		op.Kind = computed.Skew
		switch s.Name {
		case values.TransformSkewY:
			op.A[1] = rad(0)
		default:
			op.A[0] = rad(0)
			if len(a) > 1 {
				op.A[1] = rad(1)
			}
		}
	case values.TransformMatrix:
		op.Kind = computed.Matrix
		copy(op.A[:], s.Raw)
	default:
		return x.resolveTransformOp3D(s)
	}

	return op
}

// resolveTransformOp3D is the transform function that moves the box out
// of the page, on the element.
func (x *ctx) resolveTransformOp3D(s values.TransformOp) computed.TransformOp {
	a := s.Args
	length := func(i int) computed.Length { return x.resolveLength(values.NewSize(computed.Fixed, a[i])) }
	num := func(i int) float32 { return x.resolveNumber(a[i]) }
	rad := func(i int) float32 { return float32(x.resolveAngle(a[i]) * math.Pi / 180) }

	op := computed.TransformOp{X: computed.Px(0), Y: computed.Px(0)}
	switch s.Name {
	case values.TransformTranslateZ:
		op.Kind = computed.Translate
		op.Depth = length(0).Px
	case values.TransformTranslate3D:
		op.Kind = computed.Translate
		op.X = length(0)
		op.Y = length(1)
		op.Depth = length(2).Px
	case values.TransformScaleZ:
		op.Kind = computed.ScaleOp
		op.A[0], op.A[1] = 1, 1
		op.Depth = num(0) - 1
	case values.TransformScale3D:
		op.Kind = computed.ScaleOp
		op.A[0], op.A[1] = num(0), num(1)
		op.Depth = num(2) - 1
	case values.TransformRotateX, values.TransformRotateY, values.TransformRotateZ:
		op.Kind = computed.Rotate
		op.A[0] = rad(0)
		op.Axis, _ = computed.AxisOf(s.Name[len(s.Name)-1:])
	case values.TransformRotate3D:
		op.Kind = computed.Rotate
		op.Axis = [3]float32{num(0), num(1), num(2)}
		op.A[0] = rad(3)
	case values.TransformPerspective:
		op.Kind = computed.Perspective
		if !s.None {
			op.A[0] = length(0).Px
		}
	case values.TransformMatrix3D:
		op.Kind = computed.Matrix3D
		copy(op.M[:], s.Raw)
	}

	return op
}

// resolveTranslation is translate on the element: its lengths of the
// border box, the third in pixels.
func (x *ctx) resolveTranslation(s values.Translation) computed.Translation {
	if s.None {
		return computed.Translation{}
	}

	t := computed.Translation{X: x.resolveLength(s.Lengths[0]), Y: computed.Px(0), Set: true}
	if len(s.Lengths) > 1 {
		t.Y = x.resolveLength(s.Lengths[1])
	}
	if len(s.Lengths) > 2 {
		t.Z = x.resolveLength(s.Lengths[2]).Px
	}

	return t
}

// resolveRotation is rotate on the element: its angle in degrees.
func (x *ctx) resolveRotation(s values.Rotation) computed.Rotation {
	if s.None {
		return computed.Rotation{}
	}

	return computed.Rotation{Deg: float32(x.resolveAngle(s.Deg)), Axis: s.Axis, Set: true}
}

// resolveScaling is scale on the element: its numbers worked out, one for
// both axes, the third 1 when none is written.
func (x *ctx) resolveScaling(s values.Scaling) computed.Scaling {
	if s.None {
		return computed.Scaling{}
	}

	out := computed.Scaling{X: x.resolveNumber(s.Nums[0]), Z: 1, Set: true}
	out.Y = out.X
	if len(s.Nums) > 1 {
		out.Y = x.resolveNumber(s.Nums[1])
	}
	if len(s.Nums) > 2 {
		out.Z = x.resolveNumber(s.Nums[2])
	}

	return out
}
