package css

import "strings"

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
