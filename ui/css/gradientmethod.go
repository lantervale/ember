package css

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

var (
	_ = specifiedForm(propBackgroundImage, specifiedImages)
	_ = specifiedForm(propMaskImage, specifiedImages)
)

const (
	propBackgroundImage = "background-image"
	propMaskImage       = "mask-image"
)

// isRectangularSpace and isPolarSpace report what space name a gradient
// interpolates in, color-mix()'s own: the polar ones take a hue method.
func isRectangularSpace(name string) bool {
	_, predefined := predefinedSpaces[name]
	return predefined || name == fnLab || name == fnOklab
}

func isPolarSpace(name string) bool {
	return name == spaceFunctions[spaceHSL] || name == spaceFunctions[spaceHWB] || name == fnLCH || name == fnOklch
}

// interpolation is a gradient's colour interpolation method: its space,
// and for a polar one its hue method, "" when shorter.
type interpolation struct {
	space, hue string
}

// splitMethod is a gradient's first part without its colour interpolation
// method, which stands before or after the rest, and that method; ok is
// false for a method that is not one.
func splitMethod(v []Component) ([]Component, *interpolation, error) {
	at := -1
	for i, c := range v {
		if isWord(c, "in") {
			at = i
			break
		}
	}
	if at < 0 {
		return v, nil, nil
	}

	end := at + 2
	if end > len(v) {
		return v, nil, errors.New("in needs a colour space")
	}
	space := strings.ToLower(v[at+1].Text)
	method := &interpolation{space: space}
	switch {
	case v[at+1].Kind != Ident:
		return v, nil, fmt.Errorf("expected a colour space, found %q", v[at+1].String())
	case isPolarSpace(space):
		if end+1 < len(v) && isWord(v[end+1], "hue") && slices.Contains(hueMethods[:], strings.ToLower(v[end].Text)) {
			method.hue = strings.ToLower(v[end].Text)
			end += 2
		}
	case !isRectangularSpace(space):
		return v, nil, fmt.Errorf("unknown colour space %q", space)
	}
	if at != 0 && end != len(v) {
		return v, nil, errors.New("the colour interpolation method goes before or after the rest")
	}

	rest := append(append([]Component{}, v[:at]...), v[end:]...)
	return rest, method, nil
}

// text is the method as a gradient writes it, "" for the default of its
// stops: sRGB for legacy colours alone, Oklab once one is not.
func (m *interpolation) text(legacy bool) string {
	if m == nil {
		return ""
	}
	space := m.space
	if predefined, ok := predefinedSpaces[space]; ok {
		space = colorSpaceNames[predefined]
	}
	shorter := hueMethods[0]
	if m.hue == "" || m.hue == shorter {
		defaultSpace := fnOklab
		if legacy {
			defaultSpace = colorSpaceNames[spaceSRGB]
		}
		if space == defaultSpace {
			return ""
		}
		return "in " + space
	}
	return "in " + space + " " + m.hue + " hue"
}

// legacyStops reports whether every colour of a gradient's stops is
// written in a legacy syntax: a name, a hex, rgb() or hsl() with no
// component none.
func legacyStops(parts [][]Component) bool {
	for _, p := range parts {
		if len(p) == 0 || colorTerm(p[0]) != nil {
			continue
		}
		c := p[0]
		if c.Kind == Function && (!isLegacyColourFunction(c.Text) || holdsNone(c.Args)) {
			return false
		}
	}
	return true
}

func isLegacyColourFunction(name string) bool {
	sp, ok := functionSpaces[strings.ToLower(name)]
	return ok && (sp == spaceSRGB || sp == spaceHSL)
}

// specifiedImages is background-image or mask-image as the CSSOM
// serializes it: each gradient's interpolation method after its own
// words, its default left out, the rest as written.
func specifiedImages(v []Component) string {
	layers := splitOn(items(v), func(c Component) bool { return c.Kind == Comma })
	written := make([]string, len(layers))
	for i, layer := range layers {
		written[i] = specifiedImageWords(layer)
		if len(layer) != 1 {
			continue
		}
		if _, ok := gradientKind(layer[0]); ok {
			written[i] = canonicalGradient(layer[0], specifiedImageWords)
		}
	}
	return strings.Join(written, ", ")
}

// specifiedImageWords are v's components as the CSSOM serializes them, a
// space between each.
func specifiedImageWords(v []Component) string {
	words := make([]string, len(v))
	for i, c := range v {
		words[i] = specifiedComponent(propBackgroundImage, c)
	}
	return strings.Join(words, " ")
}

// canonicalGradient is c with its interpolation method after its own
// words, its default left out, and a radial one's ellipse left out where
// its two sizes say it; write writes the other parts.
func canonicalGradient(c Component, write func([]Component) string) string {
	parts := splitOn(items(c.Args), func(c Component) bool { return c.Kind == Comma })
	if len(parts) == 0 {
		return c.String()
	}
	rest, method, err := splitMethod(parts[0])
	if err != nil {
		return c.String()
	}

	var stops [][]Component
	var own []Component
	if method != nil || isPrelude(c, rest) {
		own = rest
		stops = parts[1:]
	} else {
		stops = parts
	}
	if kind, _ := gradientKind(c); kind == computed.RadialGradient {
		own = withoutImpliedEllipse(own)
	}

	var first []string
	if len(own) > 0 {
		first = append(first, write(own))
	}
	if m := method.text(legacyStops(stops)); m != "" {
		first = append(first, m)
	}
	args := make([]string, 0, len(stops)+1)
	if len(first) > 0 {
		args = append(args, strings.Join(first, " "))
	}
	for _, s := range stops {
		args = append(args, write(s))
	}
	return strings.ToLower(c.Text) + "(" + strings.Join(args, ", ") + ")"
}

func isPrelude(c Component, v []Component) bool {
	kind, _ := gradientKind(c)
	return len(v) > 0 && prelude(kind, v) == nil
}

// withoutImpliedEllipse is a radial gradient's own words without ellipse
// when two sizes follow it, which say it alone.
func withoutImpliedEllipse(v []Component) []Component {
	if len(v) >= 3 && isWord(v[0], kwEllipse) && lengthPercent(v[1]) == nil && lengthPercent(v[2]) == nil {
		return v[1:]
	}
	return v
}

// computedImages is background-image or mask-image, its colours already
// computed, as getComputedStyle writes it: each gradient's interpolation
// method after its own words, its default left out, its lengths in
// pixels and its position from the box's top-left.
func (x *ctx) computedImages(v []Component) string {
	layers := splitOn(items(v), func(c Component) bool { return c.Kind == Comma })
	written := make([]string, len(layers))
	for i, layer := range layers {
		written[i] = x.written(layer)
		if len(layer) != 1 {
			continue
		}
		if _, ok := gradientKind(layer[0]); ok {
			written[i] = canonicalGradient(layer[0], x.computedWords)
		}
		if isCrossFade(layer[0]) {
			written[i] = x.canonicalCrossFade(layer[0])
		}
		if isImageFunction(layer[0]) {
			written[i] = x.canonicalImageFunction(layer[0])
		}
	}
	return strings.Join(written, ", ")
}

// computedWords are a gradient's words as computed: colours as they
// compute, lengths in pixels, and a position after at from the box's
// top-left.
func (x *ctx) computedWords(v []Component) string {
	v = computedColours(v)
	at := len(v)
	for i, c := range v {
		if isWord(c, "at") {
			at = i
			break
		}
	}
	words := x.written(v[:at])
	if at == len(v) {
		return words
	}

	place, err := readPlaceAt(x, v[at+1:])
	if err != nil {
		return x.written(v)
	}
	position := "at " + lengthValue(place[0]) + " " + lengthValue(place[1])
	if words == "" {
		return position
	}
	return words + " " + position
}

func holdsNone(args []Component) bool {
	for _, a := range args {
		if isWord(a, kwNone) {
			return true
		}
	}
	return false
}
