package css

import "strings"

// specifiedTransformOp is one function of transform as declared: its name
// and its arguments as the maths of each, waiting for the element's
// units; raw are the plain numbers a matrix is written with, and none is
// perspective(none).
type specifiedTransformOp struct {
	name string
	args []Dim
	raw  []float32
	none bool
}

// readTransforms reads transform's list of functions, or none.
func readTransforms(v []Component) ([]specifiedTransformOp, bool) {
	if len(v) == 0 {
		return nil, false
	}
	if isWord(v[0], kwNone) {
		return nil, true
	}

	out := make([]specifiedTransformOp, 0, len(v))
	for _, c := range v {
		out = append(out, readTransformOp(c))
	}

	return out, true
}

// readTransformOp reads one transform function: its arguments without
// their commas, each as its maths and as the plain number it was written.
func readTransformOp(c Component) specifiedTransformOp {
	op := specifiedTransformOp{name: strings.ToLower(c.Text)}
	for _, a := range items(c.Args) {
		if a.Kind == Comma {
			continue
		}
		if isWord(a, kwNone) {
			op.none = true
		}
		d, _ := parseDim(a)
		op.args = append(op.args, d)
		op.raw = append(op.raw, float32(a.Num))
	}

	return op
}

// specifiedTranslation is translate as declared: none, or one to three
// lengths, the third a plain length towards the viewer.
type specifiedTranslation struct {
	none    bool
	lengths []specifiedLength
}

// readTranslation reads translate.
func readTranslation(v []Component) (specifiedTranslation, bool) {
	if len(v) == 0 {
		return specifiedTranslation{}, false
	}
	if isWord(v[0], kwNone) {
		return specifiedTranslation{none: true}, true
	}

	t := specifiedTranslation{lengths: make([]specifiedLength, 0, len(v))}
	for _, c := range v {
		l, _ := readLength(c)
		t.lengths = append(t.lengths, l)
	}

	return t, true
}

// specifiedRotation is rotate as declared: none, or an angle about an
// axis, z when none is written.
type specifiedRotation struct {
	none bool
	deg  Dim
	axis [3]float32
}

// readRotation reads rotate.
func readRotation(v []Component) (specifiedRotation, bool) {
	if len(v) == 0 {
		return specifiedRotation{}, false
	}
	if isWord(v[0], kwNone) {
		return specifiedRotation{none: true}, true
	}
	deg, axis, _ := rotation(v)

	return specifiedRotation{deg: readAngle(deg), axis: axis}, true
}

// specifiedScaling is scale as declared: none, or one to three numbers.
type specifiedScaling struct {
	none bool
	nums []Dim
}

// readScaling reads scale.
func readScaling(v []Component) (specifiedScaling, bool) {
	if len(v) == 0 {
		return specifiedScaling{}, false
	}
	if isWord(v[0], kwNone) {
		return specifiedScaling{none: true}, true
	}

	s := specifiedScaling{nums: make([]Dim, 0, len(v))}
	for _, c := range v {
		d, _ := readNumber(c)
		s.nums = append(s.nums, d)
	}

	return s, true
}
