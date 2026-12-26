//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
)

// sidesOfABorder is how many sides a border has.
const sidesOfABorder = 4

var _ = func() bool {
	writesDeclaredShorthand("border", borderText)
	for _, width := range properties.Shorthands[computed.ShortBorderWidth] {
		side := strings.TrimSuffix(width, "-width")
		writesDeclaredShorthand(side, sideText)
	}

	return true
}()

// borderText is a declared border from its longhands: the width, the style and the
// colour its four sides share, "" where two sides differ or it has a picture.
func borderText(values []string) string {
	drawn := 3 * sidesOfABorder
	if !withoutPicture(values[drawn:]) {
		return ""
	}

	var shared []string
	for from := 0; from < drawn; from += sidesOfABorder {
		value, same := sharedValue(values[from : from+sidesOfABorder])
		if !same {
			return ""
		}
		shared = append(shared, value)
	}

	return sideText(shared)
}

// sideText is a declared side of a border from its width, its style and its colour,
// each left out at its initial value: "" where all three are, as Chrome has it.
func sideText(values []string) string {
	var said []string
	for i, longhand := range properties.Shorthands["border-top"] {
		if values[i] != properties.Known[longhand].Initial {
			said = append(said, values[i])
		}
	}

	return strings.Join(said, " ")
}

// sharedValue is the value all of values are, false when two differ.
func sharedValue(values []string) (string, bool) {
	for _, value := range values[1:] {
		if value != values[0] {
			return "", false
		}
	}

	return values[0], true
}

// withoutPicture reports whether the longhands of border-image have their initial
// values.
func withoutPicture(values []string) bool {
	for i, longhand := range properties.Shorthands[computed.ShortBorderImage] {
		if values[i] != properties.Known[longhand].Initial {
			return false
		}
	}

	return true
}
