package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/values"
)

// specifiedFilter is one function of filter or backdrop-filter as
// declared: its kind, and its argument in the shape its kind takes, a
// length for blur, an angle for hue-rotate, a number for the rest, a
// shadow for drop-shadow, a reference for url().
type specifiedFilter struct {
	Kind   computed.FilterKind
	Given  bool
	Length specifiedLength
	Amount Dim
	Shadow specifiedShadow
	Ref    string
}

// readFilters reads a list of filter functions, or none.
func readFilters(v []Component) ([]specifiedFilter, bool) {
	if len(v) == 0 {
		return nil, false
	}
	if isWord(v[0], kwNone) {
		return nil, true
	}

	out := make([]specifiedFilter, 0, len(v))
	for _, c := range v {
		out = append(out, readFilter(c))
	}

	return out, true
}

// readFilter reads one filter function with nothing of the element.
func readFilter(c Component) specifiedFilter {
	if ref, ok := filterURL(c); ok {
		return specifiedFilter{Kind: computed.FilterURL, Ref: strings.TrimPrefix(ref, "#")}
	}

	f := specifiedFilter{Kind: filterKinds[strings.ToLower(c.Text)]}
	args := items(c.Args)
	switch f.Kind {
	case computed.DropShadow:
		f.Shadow = readShadow(args)
	case computed.Blur:
		if len(args) > 0 {
			f.Given = true
			f.Length, _ = readLength(args[0])
		}
	case computed.HueRotate:
		if len(args) > 0 {
			f.Given = true
			f.Amount = readAngle(args[0])
		}
	case computed.Grayscale, computed.Invert, computed.OpacityFilter, computed.Sepia,
		computed.Brightness, computed.Contrast, computed.Saturate:
		if len(args) > 0 {
			f.Given = true
			f.Amount, _ = readNumber(args[0])
		}
	case computed.FilterURL:
	}

	return f
}

// readAngle reads an angle, math included, as its Dim waiting for the
// element's units; a bare number is no angle and stands for 0.
func readAngle(c Component) Dim {
	if c.Kind == Number {
		return values.Degrees(0)
	}
	d, _ := parseDim(c)

	return d
}
