package css

import (
	"slices"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/ui/internal/style"
)

// mixedSteps is how many stops are put between two stops of a gradient
// interpolating in a space of its own, so that the blend in sRGB between
// them stays close to the space's.
const mixedSteps = 16

// mixedStops are stops as a gradient interpolating by method draws them:
// stops mixed in its space put between each two, the GPU blending the
// rest in sRGB. With no method, legacy colours blend in sRGB and stops
// left as they are; others mix in Oklab, CSS's default for them.
func mixedStops(stops []style.Stop, method *interpolation, legacy bool) []style.Stop {
	if method == nil && !legacy {
		method = &interpolation{space: fnOklab}
	}
	sp, ok := methodSpace(method)
	if !ok || len(stops) < 2 {
		return stops
	}
	placed := placeStops(stops)
	hue := max(slices.Index(hueMethods, method.hue), 0)

	out := []style.Stop{placed[0]}
	for i := 1; i < len(placed); i++ {
		from, to := placed[i-1], placed[i]
		for step := 1; step < mixedSteps; step++ {
			t := float64(step) / mixedSteps
			mixed := mixPair(colourOfLinear(from.Color), colourOfLinear(to.Color), t, sp, hue)
			at := lerpStopAt(from.At, to.At, float32(t))
			out = append(out, style.Stop{Color: linearOf(mixed), At: at, Placed: true})
		}
		out = append(out, to)
	}
	return out
}

// methodSpace is the space a method mixes in, false for none and for
// sRGB, which the GPU's own blend is.
func methodSpace(method *interpolation) (space, bool) {
	if method == nil {
		return 0, false
	}
	if sp, ok := predefinedSpaces[method.space]; ok {
		return sp, sp != spaceSRGB
	}
	sp, ok := functionSpaces[method.space]
	return sp, ok
}

// lerpStopAt is t of the way from a to b, two stop positions: their
// pixels and percentages each, which resolve against the box alike.
func lerpStopAt(a, b style.Length, t float32) style.Length {
	return style.Length{
		Kind:      style.Fixed,
		Px:        lerpf(a.Px, b.Px, t),
		Percent:   lerpf(a.Percent, b.Percent, t),
		IsPercent: a.IsPercent || b.IsPercent,
	}
}

// placeStops gives every stop its position as CSS places them: the
// first at 0% and the last at 100% unless placed, each no earlier than
// the one before where both are percentages or both pixels, those left
// unplaced spread evenly between their neighbours.
func placeStops(stops []style.Stop) []style.Stop {
	out := slices.Clone(stops)
	last := len(out) - 1
	if !out[0].Placed {
		out[0].At, out[0].Placed = percentLength(0), true
	}
	if !out[last].Placed {
		out[last].At, out[last].Placed = percentLength(100), true
	}
	for i := 1; i <= last; i++ {
		if out[i].Placed && earlier(out[i].At, out[i-1].At) {
			out[i].At = out[i-1].At
		}
	}

	start := 0
	for i := 1; i <= last; i++ {
		if !out[i].Placed {
			continue
		}
		gap := i - start
		from, to := out[start].At, out[i].At
		for j := start + 1; j < i; j++ {
			share := float32(j-start) / float32(gap)
			out[j].At, out[j].Placed = lerpStopAt(from, to, share), true
		}
		start = i
	}
	return out
}

// earlier reports whether a is before b, two positions of one unit; one
// of pixels and one of percentages are not compared, only the box would.
func earlier(a, b style.Length) bool {
	if a.Px == 0 && b.Px == 0 {
		return a.Percent < b.Percent
	}
	if !a.IsPercent && !b.IsPercent {
		return a.Px < b.Px
	}
	return false
}

func percentLength(p float32) style.Length {
	return style.Length{Kind: style.Fixed, Percent: p, IsPercent: true}
}

// colourOfLinear is c, a colour of ember's, as a colour in sRGB.
func colourOfLinear(c color.Color) colour {
	encoded := c.SRGB()
	channels := [3]float64{float64(encoded[0]), float64(encoded[1]), float64(encoded[2])}
	return colour{sp: spaceSRGB, ch: channels, alpha: float64(c.A)}
}

// linearOf is c as a colour of ember's.
func linearOf(c colour) color.Color {
	s := c.sRGB()
	encoded := [3]float32{float32(s.R), float32(s.G), float32(s.B)}
	out := color.FromSRGB(encoded)
	out.A = float32(s.A)
	return out
}
