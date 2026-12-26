package paint

import (
	"math"
	"slices"
)

// periodWindow is one period of a repeating gradient's stops, the window
// from the start of its line to a period's length, as the GPU reads it
// round and round: the first stop's place taken modulo the period is
// the seam, where the last colour meets the first again as a hard stop,
// and the stops past the window's end come round to its start. Where
// the window cuts a blend, a stop at each edge holds its colour, the same
// at both, so the texels meet without a step. A transition hint whose
// two stops the cut parts is left out. Stops standing at one place, a
// period of nothing, give the window the mean of their colours.
func periodWindow(stops []placed) []placed {
	first, last := stops[0].at, stops[len(stops)-1].at
	period := last - first
	if period <= 0 {
		return []placed{{at: 0, rgba: meanColour(stops)}}
	}
	seam := float32(math.Mod(float64(first), float64(period)))
	if seam < 0 {
		seam += period
	}
	comesRound := func(i int) bool {
		return stops[i].at-first+seam > period
	}

	var before, after []placed
	for i, s := range stops {
		if s.hint && comesRound(i-1) != comesRound(i+1) {
			continue
		}
		moved := placed{at: s.at - first + seam, rgba: s.rgba, hint: s.hint}
		if comesRound(i) {
			moved.at -= period
			before = append(before, moved)
		} else {
			after = append(after, moved)
		}
	}
	window := slices.Concat(before, after)

	edge := colourAt(stops, last-seam)
	if window[0].at > 0 {
		window = slices.Insert(window, 0, placed{at: 0, rgba: edge})
	}
	if window[len(window)-1].at < period {
		window = append(window, placed{at: period, rgba: edge})
	}

	return window
}

// meanColour is the mean of the colour stops, what a repeating gradient
// of a period of nothing shows.
func meanColour(stops []placed) [4]float32 {
	var sum [4]float32
	n := float32(0)
	for _, s := range stops {
		if s.hint {
			continue
		}
		for k, v := range s.rgba {
			sum[k] += v
		}
		n++
	}
	for k := range sum {
		sum[k] /= max(n, 1)
	}

	return sum
}
