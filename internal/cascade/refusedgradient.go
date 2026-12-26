package cascade

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// refusedGradientParts reports a gradient's own words that CSS has no value for:
// a centre at what is no length or percentage, a colour space of no name or with
// a way round a hue circle it has not, a conic stop at what is no angle or share
// of the turn.
func refusedGradientParts(gradient *values.Gradient) bool {
	if at := gradient.At; at != nil && (refusedOffset(at.X) || refusedOffset(at.Y)) {
		return true
	}
	if method := gradient.Method; method != nil && (unknownSpace(method.Space) || huedInHuelessSpace(method)) {
		return true
	}
	if misplacedHint(gradient.Stops) || refusedRadii(gradient.Sizes) {
		return true
	}
	if gradient.Kind != computed.ConicGradient {
		return false
	}

	return slices.ContainsFunc(gradient.Stops, offTheTurn)
}

// knownSpaces are the colour spaces a gradient mixes in by name: color()'s, and
// the functions' own but the legacy ones.
//
//nolint:gochecknoglobals // lookup table
var knownSpaces = []string{"lab", "oklab", "hsl", "hwb", "lch", "oklch"}

func unknownSpace(name string) bool {
	_, predefined := values.PredefinedSpaces[name]

	return !predefined && !slices.Contains(knownSpaces, name)
}

// huedInHuelessSpace reports a method naming a way round the hue circle in a
// space that has no hue: only the polar spaces, hsl, hwb, lch and oklch, take one.
func huedInHuelessSpace(method *values.Interpolation) bool {
	if method == nil || method.Hue == "" {
		return false
	}

	space, known := values.FunctionSpaces[method.Space]
	polar := known && isPolar(space)

	return !polar
}

func isPolar(space values.Space) bool {
	polar := []values.Space{values.HSL, values.HWB, values.LCH, values.Oklch}

	return slices.Contains(polar, space)
}

// offTheTurn reports a placed conic stop at what is no angle and no percentage of
// the turn.
func offTheTurn(stop values.Stop) bool {
	if !stop.Placed {
		return false
	}
	turn := stop.Turn
	if turn == nil || !turn.Finite() {
		return true
	}
	percent := turn.Type() == values.Percent

	return !turn.IsAngle() && !percent
}
