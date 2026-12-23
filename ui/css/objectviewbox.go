package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

const propObjectViewBox = "object-view-box"

// viewBoxKinds are the functions object-view-box takes, by name.
//
//nolint:gochecknoglobals // lookup table
var viewBoxKinds = map[string]computed.ViewBoxKind{
	kwInset: computed.ViewBoxInset,
	kwRect:  computed.ViewBoxRect,
	"xywh":  computed.ViewBoxXywh,
}

// checkObjectViewBox takes none or one of inset(), rect() and xywh(),
// with no rounded corners.
func checkObjectViewBox(v []Component) error {
	_, err := readViewBox(v)
	return err
}

// readViewBoxValue reads an object-view-box value as its described entry does.
func readViewBoxValue(v []Component) (specifiedViewBox, bool) {
	b, err := readViewBox(v)

	return b, err == nil
}

var _ = writes(propObjectViewBox, viewBoxText, always)

// viewBoxText writes s's object-view-box as getComputedStyle reads it:
// none, or its function with its lengths; "" where a length is one it
// can't write.
func viewBoxText(s *computed.Computed) string {
	b := s.ObjectViewBox
	var args string
	switch b.Kind {
	case computed.ViewBoxNone:
		return kwNone
	case computed.ViewBoxInset:
		args = sidesValue(b.Values[0], b.Values[1], b.Values[2], b.Values[3])
	case computed.ViewBoxRect, computed.ViewBoxXywh:
		args = viewBoxArgs(b)
	}
	if args == "" {
		return ""
	}
	name := kwInset
	for fn, kind := range viewBoxKinds {
		if kind == b.Kind {
			name = fn
		}
	}

	return name + "(" + args + ")"
}

// viewBoxArgs are rect()'s or xywh()'s four values, auto where an edge
// is; "" where one can't be written.
func viewBoxArgs(b computed.ObjectViewBox) string {
	words := make([]string, len(b.Values))
	for i, l := range b.Values {
		if b.Auto[i] {
			words[i] = kwAuto
			continue
		}
		words[i] = lengthValue(l)
		if words[i] == "" {
			return ""
		}
	}

	return strings.Join(words, " ")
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
