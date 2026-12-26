package css

import (
	"strings"

	"github.com/lantervale/ember/internal/values"
)

// readTransforms reads transform's list of functions, or none.
func readTransforms(v []Component) ([]values.TransformOp, bool) {
	if len(v) == 0 {
		return nil, false
	}
	if isWord(v[0], kwNone) {
		return nil, true
	}

	out := make([]values.TransformOp, 0, len(v))
	for _, c := range v {
		out = append(out, readTransformOp(c))
	}

	return out, true
}

// readTransformOp reads one transform function: its arguments without
// their commas, each as its maths, a matrix's as the plain numbers too.
func readTransformOp(c Component) values.TransformOp {
	op := values.TransformOp{Name: strings.ToLower(c.Text)}
	isMatrix := op.Name == fnMatrix || op.Name == fnMatrix3D
	for _, a := range items(c.Args) {
		if a.Kind == Comma {
			continue
		}
		if isWord(a, kwNone) {
			op.None = true
		}
		d, _ := parseDim(a)
		op.Args = append(op.Args, d)
		if isMatrix {
			op.Raw = append(op.Raw, float32(a.Num))
		}
	}

	return op
}

// readTranslation reads translate.
func readTranslation(v []Component) (values.Translation, bool) {
	if len(v) == 0 {
		return values.Translation{}, false
	}
	if isWord(v[0], kwNone) {
		return values.Translation{None: true}, true
	}

	t := values.Translation{Lengths: make([]specifiedLength, 0, len(v))}
	for _, c := range v {
		l, _ := readLength(c)
		t.Lengths = append(t.Lengths, l)
	}

	return t, true
}

// readRotation reads rotate.
func readRotation(v []Component) (values.Rotation, bool) {
	if len(v) == 0 {
		return values.Rotation{}, false
	}
	if isWord(v[0], kwNone) {
		return values.Rotation{None: true}, true
	}
	deg, axis, _ := rotation(v)

	return values.Rotation{Deg: readAngle(deg), Axis: axis}, true
}

// readScaling reads scale.
func readScaling(v []Component) (values.Scaling, bool) {
	if len(v) == 0 {
		return values.Scaling{}, false
	}
	if isWord(v[0], kwNone) {
		return values.Scaling{None: true}, true
	}

	s := values.Scaling{Nums: make([]Dim, 0, len(v))}
	for _, c := range v {
		d, _ := readNumber(c)
		s.Nums = append(s.Nums, d)
	}

	return s, true
}
