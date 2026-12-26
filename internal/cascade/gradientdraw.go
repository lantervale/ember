package cascade

import (
	"slices"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// mixedSteps is how many even stretches the line of a gradient
// interpolating in a space of its own is cut into: a stop mixed in that
// space at each cut, the GPU blending the rest in sRGB. The cuts fall on
// the whole line, not between each two stops, so a stop added on the
// gradient's path leaves the others' colours as they were, as Chrome's
// own blend does.
const mixedSteps = 64

// pairSteps is how many stops are put between two stops whose positions
// are not of one unit, where the line has no single length to cut.
const pairSteps = 16

// mixedStops are stops as a gradient interpolating by method draws them,
// written their colours as written, one a stop, mixed unclipped, the
// transition hints bending the mix and then left out. With no method,
// legacy colours blend in sRGB and stops are left as they are, hints
// included, for the paint to bend; others mix in Oklab, CSS's default for
// them.
func mixedStops(
	stops []computed.Stop,
	written []values.Colour,
	method *values.Interpolation,
	legacy bool,
) []computed.Stop {
	if method == nil && !legacy {
		method = &values.Interpolation{Space: values.SpaceOklab}
	}
	sp, ok := methodSpace(method)
	if !ok || len(stops) < 2 {
		return stops
	}

	colours, writtenColours, hints := withoutHints(placeStops(stops), written)
	m := stopMixer{
		placed:  colours,
		written: writtenColours,
		hints:   hints,
		sp:      sp,
		hue:     max(slices.Index(values.HueMethodNames[:], method.Hue), 0),
	}
	if !oneUnit(m.placed) {
		return m.betweenPairs()
	}
	return m.onGrid()
}

// stopMixer mixes the colours of placed stops, as written, in a space by
// a hue method.
type stopMixer struct {
	placed  []computed.Stop
	written []values.Colour
	// hints are the transition hints, by the stop each follows.
	hints map[int]computed.Length
	sp    values.Space
	hue   int
}

// at is the colour t of the way from stop i to stop j, mixed in the space,
// the way bent by the hint between them where there is one.
func (m stopMixer) at(i, j int, t float32) computed.Stop {
	a := m.placed[i]
	b := m.placed[j]
	bent := hintedWay(m.hints, i, a.At, b.At, t)
	mixed := values.MixPair(m.written[i], m.written[j], float64(bent), m.sp, m.hue)

	return computed.Stop{
		Color:  mixed.Linear(),
		At:     lerpStopAt(a.At, b.At, t),
		Placed: true,
	}
}

// onGrid is the stops with the line's mixedSteps cuts put between them,
// each cut that falls on no stop mixed from the two stops round it.
func (m stopMixer) onGrid() []computed.Stop {
	first := m.placed[0]
	last := m.placed[len(m.placed)-1]
	start := scalar(first.At)
	end := scalar(last.At)
	if end <= start {
		return m.placed
	}

	out := make([]computed.Stop, 0, len(m.placed)+mixedSteps)
	next := 0
	for step := 1; step < mixedSteps; step++ {
		u := float32(step) / mixedSteps
		pos := start + (end-start)*u
		for next < len(m.placed) && scalar(m.placed[next].At) <= pos {
			out = append(out, m.placed[next])
			next++
		}
		if scalar(m.placed[next-1].At) == pos {
			continue
		}
		a := scalar(m.placed[next-1].At)
		b := scalar(m.placed[next].At)
		t := (pos - a) / (b - a)
		out = append(out, m.at(next-1, next, t))
	}
	out = append(out, m.placed[next:]...)

	return out
}

// betweenPairs is the stops with pairSteps stops mixed between each two.
func (m stopMixer) betweenPairs() []computed.Stop {
	out := []computed.Stop{m.placed[0]}
	for i := 1; i < len(m.placed); i++ {
		for step := 1; step < pairSteps; step++ {
			t := float32(step) / pairSteps
			out = append(out, m.at(i-1, i, t))
		}
		out = append(out, m.placed[i])
	}

	return out
}

// oneUnit reports whether every stop is placed in percentages alone or
// in pixels alone, so that their positions compare.
func oneUnit(stops []computed.Stop) bool {
	percentages := stops[0].At.IsPercent
	for _, s := range stops {
		if s.At.IsPercent != percentages {
			return false
		}
		if percentages && s.At.Px != 0 {
			return false
		}
	}
	return true
}

// scalar is a stop's position in its one unit.
func scalar(at computed.Length) float32 {
	if at.IsPercent {
		return at.Percent
	}
	return at.Px
}

// methodSpace is the space a method mixes in, false for none and for
// sRGB, which the GPU's own blend is.
func methodSpace(method *values.Interpolation) (values.Space, bool) {
	if method == nil {
		return 0, false
	}
	if sp, ok := values.PredefinedSpaces[method.Space]; ok {
		return sp, sp != values.SRGB
	}
	sp, ok := values.FunctionSpaces[method.Space]
	return sp, ok
}

// lerpStopAt is t of the way from a to b, two stop positions: their
// pixels and percentages each, which resolve against the box alike.
func lerpStopAt(a, b computed.Length, t float32) computed.Length {
	return computed.Length{
		Kind:      computed.Fixed,
		Px:        lerpf(a.Px, b.Px, t),
		Percent:   lerpf(a.Percent, b.Percent, t),
		IsPercent: a.IsPercent || b.IsPercent,
	}
}

// placeStops gives every stop its position as CSS places them: the
// first at 0% and the last at 100% unless placed, each no earlier than
// the one before where both are percentages or both pixels, those left
// unplaced spread evenly between their neighbours.
func placeStops(stops []computed.Stop) []computed.Stop {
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
func earlier(a, b computed.Length) bool {
	if a.Px == 0 && b.Px == 0 {
		return a.Percent < b.Percent
	}
	if !a.IsPercent && !b.IsPercent {
		return a.Px < b.Px
	}
	return false
}

func percentLength(p float32) computed.Length {
	return computed.Length{Kind: computed.Fixed, Percent: p, IsPercent: true}
}

// colourOfLinear is c, a colour of ember's, as a colour in sRGB.
func colourOfLinear(c color.Color) values.Colour {
	encoded := c.SRGB()
	channels := [3]float64{float64(encoded[0]), float64(encoded[1]), float64(encoded[2])}
	return values.Colour{Space: values.SRGB, Ch: channels, Alpha: float64(c.A)}
}
