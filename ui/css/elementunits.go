package css

import (
	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/values"
)

// linear is the colour c, currentcolor in it standing for cur.
func linear(c Component, cur color.Color) color.Color {
	return linearWith(c, cur, nil)
}

// linearWith is linear, a channel's math worked out in units when given.
func linearWith(c Component, cur color.Color, units values.ElementUnits) color.Color {
	var s Color
	if c.Kind == Function {
		in := values.SRGBOf(cur)
		s, _ = colourIn(c, &in, units)
	} else {
		s, _ = parseColor(c)
	}

	return values.Colour{Ch: [3]float64{s.R, s.G, s.B}, Alpha: s.A}.Linear()
}

// fontRelative reports whether a length in unit measures the parent's font.
func fontRelative(unit string) bool {
	switch u, ok := relativeUnits[unit]; {
	case unit == "em":
		return true
	case !ok:
		return false
	default:
		return u == unitEx || u == unitCh || u == unitCap || u == unitIc || u == unitLh
	}
}
