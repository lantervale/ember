package css

import (
	"errors"
	"strings"

	"github.com/lantervale/ember/internal/properties"
)

// The corner shorthands (CSS Borders 4): corner, a corner's and a side's,
// each its corners' shapes and radii in either order. Each is written as
// Chrome writes it: the shapes, but for round ones, then the radii, but
// for zero ones, 0px where both are left out.

// cornerShorthands are the corner shorthands by the corners each sets,
// named by their shapes' longhands.
//
//nolint:gochecknoglobals,goconst // the shorthands' table
var cornerShorthands = map[string][]string{
	"corner":          {"top-left", "top-right", "bottom-right", "bottom-left"},
	"corner-top-left": {"top-left"}, "corner-top-right": {"top-right"},
	"corner-bottom-right": {"bottom-right"}, "corner-bottom-left": {"bottom-left"},
	"corner-top": {"top-left", "top-right"}, "corner-right": {"top-right", "bottom-right"},
	"corner-bottom": {"bottom-left", "bottom-right"}, "corner-left": {"top-left", "bottom-left"},
	"corner-block-start": {"top-left", "top-right"}, "corner-block-end": {"bottom-left", "bottom-right"},
	"corner-inline-start": {"top-left", "bottom-left"}, "corner-inline-end": {"top-right", "bottom-right"},
}

var _ = func() bool {
	for name := range cornerShorthands {
		specifiedForm(name, cornerSpecified(name))
		writesShorthand(name, cornerText)
	}
	return true
}()

// expandCorner reads a corner shorthand: one shape a corner at most, and
// one radius a corner, a slash before their heights, in either order; a
// part left out goes back to round and 0.
func expandCorner(long []string, v []Component, out map[string][]Component) error {
	n := len(long) / 2
	shapes, radii, err := cornerRuns(v)
	if err != nil {
		return err
	}

	for i := range n {
		out[long[n+i]] = []Component{word(kwRound)}
		out[long[i]] = []Component{zeroLength(Component{Token: Token{Kind: Number, Text: "0"}})}
	}
	if len(shapes) > 0 {
		picked, ok := spread(shapes, n)
		if !ok {
			return errors.New("too many corner shapes")
		}
		for i := range n {
			out[long[n+i]] = []Component{picked[i]}
		}
	}
	if len(radii) > 0 {
		if radiiErr := spreadRadii(radii, long[:n], out); radiiErr != nil {
			return radiiErr
		}
	}
	return nil
}

// cornerRuns cuts v into its shapes and its radii, each a run of its own.
func cornerRuns(v []Component) ([]Component, []Component, error) {
	var shapes, radii []Component
	runs := 0
	wasShape := false
	for i, c := range v {
		shape := cornerShape(c) == nil
		if i == 0 || shape != wasShape {
			runs++
		}
		wasShape = shape
		if shape {
			shapes = append(shapes, c)
			continue
		}
		radii = append(radii, c)
	}
	if len(v) == 0 || runs > 2 {
		return nil, nil, errors.New("a corner takes its shapes and its radii, each in one run")
	}
	return shapes, radii, nil
}

// spread gives v's values to n corners as border-radius does: four as
// they come, two each to its own, one to every corner.
func spread(v []Component, n int) ([]Component, bool) {
	if len(v) > n {
		return nil, false
	}
	picks := map[int][][4]int{
		1: {{0}},
		2: {{0, 0}, {0, 1}},
		4: {{0, 0, 0, 0}, {0, 1, 0, 1}, {0, 1, 2, 1}, {0, 1, 2, 3}},
	}
	pick := picks[n][len(v)-1]
	out := make([]Component, n)
	for i := range n {
		out[i] = v[pick[i]]
	}
	return out, true
}

// spreadRadii gives the radii, their widths then their heights after a
// slash, to the corners' radius longhands; a corner alone takes its
// width and its height without one.
func spreadRadii(radii []Component, long []string, out map[string][]Component) error {
	parts := splitOn(radii, isSlash)
	if len(parts) > 2 {
		return errors.New("a corner's radii take one slash at most")
	}
	if len(long) == 1 && len(parts) == 1 && len(radii) == 2 {
		parts = [][]Component{radii[:1], radii[1:]}
	}
	for _, part := range parts {
		if err := repeated(sizeLP, len(long))(part); err != nil {
			return err
		}
	}
	widths, _ := spread(parts[0], len(long))
	heights := widths
	if len(parts) == 2 {
		heights, _ = spread(parts[1], len(long))
	}
	for i, l := range long {
		out[l] = radiusOf(widths[i], heights[i])
	}
	return nil
}

// radiusOf is a corner's radius of width and height, one length where
// they are the same, a bare zero as 0px.
func radiusOf(width, height Component) []Component {
	width = zeroLength(width)
	height = zeroLength(height)
	if width.String() == height.String() {
		return []Component{width}
	}
	return []Component{width, blank(), height}
}

// zeroLength is c, a bare zero as 0px.
func zeroLength(c Component) Component {
	if c.Kind != Number || c.Num != 0 {
		return c
	}
	return Component{Token: Token{Kind: Dimension, Text: "0", Num: 0, Unit: "px"}}
}

// cornerSpecified is a corner shorthand as written: its longhands'
// specified forms, as cornerText puts them.
func cornerSpecified(name string) func(v []Component) string {
	return func(v []Component) string {
		if globalKeyword(v) != "" {
			return strings.ToLower(spelled(items(v)))
		}
		long, err := expand(name, items(v))
		if err != nil {
			return spelled(items(v))
		}
		names := properties.Shorthands[name]
		parts := make([]string, len(names))
		for i, l := range names {
			parts[i] = specified(l, long[l])
		}
		return cornerText(parts)
	}
}

// cornerText is a corner shorthand from its longhands' values, its
// corners' radii then their shapes: the shapes but where all are round,
// then the radii but where all are 0px, 0px where both are left out.
func cornerText(v []string) string {
	n := len(v) / 2
	radii, shapes := v[:n], v[n:]

	var words []string
	if !allOf(shapes, isRoundShape) {
		words = append(words, cornerShapesText(shapes))
	}
	if !allOf(radii, isZeroRadius) {
		words = append(words, cornerRadiiText(radii))
	}
	if len(words) == 0 {
		return zeroPx
	}
	return strings.Join(words, " ")
}

// isRoundShape reports a corner's shape of round, as written or computed.
func isRoundShape(shape string) bool { return shape == kwRound || shape == "superellipse(1)" }

// isZeroRadius reports a corner's radius of 0px.
func isZeroRadius(radius string) bool { return radius == zeroPx }

func cornerShapesText(shapes []string) string {
	switch len(shapes) {
	case 4:
		return fourSidesText(shapes)
	case 2:
		return pairText(shapes)
	}
	return shapes[0]
}

// cornerRadiiText is the corners' radii: border-radius' form for four,
// the two widths then the heights after a slash for two, a corner's own
// for one.
func cornerRadiiText(radii []string) string {
	switch len(radii) {
	case 4:
		return radiiText(radii)
	case 1:
		return radii[0]
	}
	var widths, heights []string
	for _, corner := range radii {
		width, height := radiusPair(corner)
		widths = append(widths, width)
		heights = append(heights, height)
	}
	across := pairText(widths)
	if strings.Join(widths, " ") == strings.Join(heights, " ") {
		return across
	}
	return across + " / " + pairText(heights)
}
