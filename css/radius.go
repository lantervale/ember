package css

import (
	"fmt"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
)

// Elliptical corners: a border-*-radius of a width and a height, and
// border-radius of the four widths, then the four heights after a slash,
// written as few as say them, as Chrome writes them.

var _ = func() bool {
	specifiedForm(computed.ShortBorderRadius, radiiSpecified)
	writesShorthand(computed.ShortBorderRadius, radiiText)
	for _, name := range properties.Shorthands[computed.ShortBorderRadius] {
		specifiedForm(name, cornerRadiusSpecified)
	}
	for logical, physical := range properties.Logical {
		if strings.HasSuffix(physical, "-radius") {
			specifiedForm(logical, cornerRadiusSpecified)
		}
	}
	return true
}()

// expandRadius reads border-radius: one to four widths, then one to four
// heights after a slash, the heights the widths where there is none.
func expandRadius(long []string, v []Component, out map[string][]Component) error {
	parts := splitOn(v, isSlash)
	if len(parts) > 2 {
		return fmt.Errorf("border-radius takes one slash at most")
	}
	widths, err := fourCorners(parts[0])
	if err != nil {
		return err
	}
	if len(parts) == 1 {
		for i, l := range long {
			out[l] = []Component{widths[i]}
		}
		return nil
	}

	heights, err := fourCorners(parts[1])
	if err != nil {
		return err
	}
	for i, l := range long {
		out[l] = []Component{widths[i], blank(), heights[i]}
	}
	return nil
}

// fourCorners are one to four radii given to the four corners, as
// margin gives its sides.
func fourCorners(v []Component) ([4]Component, error) {
	var corners [4]Component
	if err := repeated(sizeLP, 4)(v); err != nil {
		return corners, err
	}
	pick := [4][4]int{{0, 0, 0, 0}, {0, 1, 0, 1}, {0, 1, 2, 1}, {0, 1, 2, 3}}[len(v)-1]
	for i := range corners {
		corners[i] = v[pick[i]]
	}
	return corners, nil
}

// cornerRadiusSpecified is a corner's radius: its width, and its height
// where it is not the same.
func cornerRadiusSpecified(v []Component) string {
	parts := items(v)
	words := make([]string, len(parts))
	for i, c := range parts {
		words[i] = specifiedComponent(computed.ShortBorderRadius, c)
	}
	if len(words) == 2 && words[0] == words[1] {
		return words[0]
	}
	return strings.Join(words, " ")
}

func radiiSpecified(v []Component) string {
	if globalKeyword(v) != "" {
		return strings.ToLower(spelled(items(v)))
	}
	parts, ok := longhandsSpecified(computed.ShortBorderRadius, v)
	if !ok {
		return spelled(items(v))
	}
	return radiiText(parts)
}

// radiiText is border-radius from its four corners' radii, each a width
// and a height or one for both: the four widths as few as say them,
// then the four heights after a slash where they are not the widths.
func radiiText(v []string) string {
	var widths, heights []string
	for _, corner := range v {
		width, height := radiusPair(corner)
		widths = append(widths, width)
		heights = append(heights, height)
	}
	across := fourSidesText(widths)
	down := fourSidesText(heights)
	if strings.Join(widths, " ") == strings.Join(heights, " ") {
		return across
	}
	return across + " / " + down
}

// radiusPair splits a corner's radius at the space between its width and
// its height, outside any parentheses: both the same where it has one.
func radiusPair(corner string) (string, string) {
	depth := 0
	for i, r := range corner {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
		case ' ':
			if depth == 0 {
				return corner[:i], corner[i+1:]
			}
		}
	}
	return corner, corner
}
