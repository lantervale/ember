package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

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
func readViewBoxValue(v []Component) (values.ViewBox, bool) {
	b, err := readViewBox(v)

	return b, err == nil
}

var _ = writes(computed.PropObjectViewBox, viewBoxText, always)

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
