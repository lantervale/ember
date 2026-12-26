package cascade

import (
	"slices"

	"github.com/lantervale/ember/internal/values"
)

// huedInHuelessSpace reports a gradient's colour interpolation method naming a
// way round the hue circle in a space that has no hue: only the polar spaces,
// hsl, hwb, lch and oklch, take one.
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
