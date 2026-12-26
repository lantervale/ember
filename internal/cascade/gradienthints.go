package cascade

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// withoutHints are the placed stops and their written colours without the
// transition hints, and the hints by the index of the colour stop each
// follows; of two hints between the same stops the last counts, as Chrome.
func withoutHints(
	stops []computed.Stop,
	written []values.Colour,
) ([]computed.Stop, []values.Colour, map[int]computed.Length) {
	colours := make([]computed.Stop, 0, len(stops))
	colourWritten := make([]values.Colour, 0, len(written))
	var hints map[int]computed.Length
	for i, stop := range stops {
		if !stop.Hint {
			colours = append(colours, stop)
			colourWritten = append(colourWritten, written[i])

			continue
		}
		if len(colours) == 0 {
			continue
		}
		if hints == nil {
			hints = map[int]computed.Length{}
		}
		hints[len(colours)-1] = stop.At
	}

	return colours, colourWritten, hints
}

// hintedWay is t of the way from the stop i at a to the next at b, bent by
// the hint after i where there is one: where the hint stands, the blend is
// halfway. A hint in another unit than its stops stands nowhere known until
// the box is, so it bends nothing (docs/05-ui/10-missing.md).
func hintedWay(hints map[int]computed.Length, i int, a, b computed.Length, t float32) float32 {
	hint, hinted := hints[i]
	if !hinted || !oneUnit([]computed.Stop{{At: a}, {At: hint}, {At: b}}) {
		return t
	}
	span := scalar(b) - scalar(a)
	if span <= 0 {
		return t
	}
	where := (scalar(hint) - scalar(a)) / span

	return computed.HintWeight(t, where)
}
