package css

import "strings"

// specifiedTransformOp is one function of transform as declared: its name
// and its arguments as the maths of each, waiting for the element's
// units; raw are the plain numbers a matrix is written with, and none is
// perspective(none).
type specifiedTransformOp struct {
	Name string
	Args []Dim
	Raw  []float32
	None bool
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
	op := specifiedTransformOp{Name: strings.ToLower(c.Text)}
	for _, a := range items(c.Args) {
		if a.Kind == Comma {
			continue
		}
		if isWord(a, kwNone) {
			op.None = true
		}
		d, _ := parseDim(a)
		op.Args = append(op.Args, d)
		op.Raw = append(op.Raw, float32(a.Num))
	}

	return op
}

// specifiedTranslation is translate as declared: none, or one to three
// lengths, the third a plain length towards the viewer.
type specifiedTranslation struct {
	None    bool
	Lengths []specifiedLength
}

// readTranslation reads translate.
func readTranslation(v []Component) (specifiedTranslation, bool) {
	if len(v) == 0 {
		return specifiedTranslation{}, false
	}
	if isWord(v[0], kwNone) {
		return specifiedTranslation{None: true}, true
	}

	t := specifiedTranslation{Lengths: make([]specifiedLength, 0, len(v))}
	for _, c := range v {
		l, _ := readLength(c)
		t.Lengths = append(t.Lengths, l)
	}

	return t, true
}

// specifiedRotation is rotate as declared: none, or an angle about an
// axis, z when none is written.
type specifiedRotation struct {
	None bool
	Deg  Dim
	Axis [3]float32
}

// readRotation reads rotate.
func readRotation(v []Component) (specifiedRotation, bool) {
	if len(v) == 0 {
		return specifiedRotation{}, false
	}
	if isWord(v[0], kwNone) {
		return specifiedRotation{None: true}, true
	}
	deg, axis, _ := rotation(v)

	return specifiedRotation{Deg: readAngle(deg), Axis: axis}, true
}

// specifiedScaling is scale as declared: none, or one to three numbers.
type specifiedScaling struct {
	None bool
	Nums []Dim
}

// readScaling reads scale.
func readScaling(v []Component) (specifiedScaling, bool) {
	if len(v) == 0 {
		return specifiedScaling{}, false
	}
	if isWord(v[0], kwNone) {
		return specifiedScaling{None: true}, true
	}

	s := specifiedScaling{Nums: make([]Dim, 0, len(v))}
	for _, c := range v {
		d, _ := readNumber(c)
		s.Nums = append(s.Nums, d)
	}

	return s, true
}
