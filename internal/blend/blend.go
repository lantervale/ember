// Package blend is CSS compositing's blend modes on one colour, for ui's
// colours. The svg package has its own copy (svg/blend.go), as svg
// imports nothing of ember.
package blend

import "math"

// Mode is a blend mode of CSS compositing.
type Mode uint8

// The blend modes of CSS compositing.
const (
	Normal Mode = iota
	Multiply
	Screen
	Overlay
	Darken
	Lighten
	ColorDodge
	ColorBurn
	HardLight
	SoftLight
	Difference
	Exclusion
	Hue
	Saturation
	Color
	Luminosity
	// PlusLighter adds the colours, each up to white.
	PlusLighter
)

// Pixel is the premultiplied colour s drawn over b by mode, as CSS
// compositing mixes them.
func Pixel(s, b [4]float32, mode Mode) [4]float32 {
	as, ab := s[3], b[3]
	if mode == PlusLighter {
		return [4]float32{min(s[0]+b[0], 1), min(s[1]+b[1], 1), min(s[2]+b[2], 1), min(as+ab, 1)}
	}
	var cs, cb [3]float64
	for k := range 3 {
		if as > 0 {
			cs[k] = float64(min(s[k]/as, 1))
		}
		if ab > 0 {
			cb[k] = float64(min(b[k]/ab, 1))
		}
	}
	mixed := mix(cb, cs, mode)
	var out [4]float32
	out[3] = as + ab - as*ab
	for k := range 3 {
		out[k] = s[k]*(1-ab) + b[k]*(1-as) + as*ab*float32(mixed[k])
	}
	return out
}

// mix is B(cb, cs) of CSS compositing: the colour of the backdrop cb
// and the source cs mixed by mode, neither premultiplied.
func mix(cb, cs [3]float64, mode Mode) [3]float64 {
	switch mode {
	case Hue:
		return setLum(setSat(cs, sat(cb)), lum(cb))
	case Saturation:
		return setLum(setSat(cb, sat(cs)), lum(cb))
	case Color:
		return setLum(cs, lum(cb))
	case Luminosity:
		return setLum(cb, lum(cs))
	case Normal, Multiply, Screen, Overlay, Darken, Lighten, ColorDodge,
		ColorBurn, HardLight, SoftLight, Difference, Exclusion, PlusLighter:
	}
	var out [3]float64
	for k := range 3 {
		out[k] = separable(cb[k], cs[k], mode)
	}
	return out
}

func separable(b, s float64, mode Mode) float64 {
	switch mode {
	case Multiply:
		return b * s
	case Screen:
		return b + s - b*s
	case Overlay:
		return hardLight(s, b)
	case Darken:
		return math.Min(b, s)
	case Lighten:
		return math.Max(b, s)
	case ColorDodge:
		switch {
		case b == 0:
			return 0
		case s >= 1:
			return 1
		}
		return math.Min(1, b/(1-s))
	case ColorBurn:
		switch {
		case b >= 1:
			return 1
		case s == 0:
			return 0
		}
		return 1 - math.Min(1, (1-b)/s)
	case HardLight:
		return hardLight(b, s)
	case SoftLight:
		if s <= 0.5 {
			return b - (1-2*s)*b*(1-b)
		}
		d := math.Sqrt(b)
		if b <= 0.25 {
			d = ((16*b-12)*b + 4) * b
		}
		return b + (2*s-1)*(d-b)
	case Difference:
		return math.Abs(b - s)
	case Exclusion:
		return b + s - 2*b*s
	case Normal, Hue, Saturation, Color, Luminosity, PlusLighter:
	}
	return s
}

func hardLight(b, s float64) float64 {
	if s <= 0.5 {
		return b * 2 * s
	}
	s = 2*s - 1
	return b + s - b*s
}

func lum(c [3]float64) float64 { return 0.3*c[0] + 0.59*c[1] + 0.11*c[2] }

func clipColor(c [3]float64) [3]float64 {
	l := lum(c)
	lo, hi := math.Min(c[0], math.Min(c[1], c[2])), math.Max(c[0], math.Max(c[1], c[2]))
	for k := range c {
		if lo < 0 && l != lo {
			c[k] = l + (c[k]-l)*l/(l-lo)
		}
		if hi > 1 && hi != l {
			c[k] = l + (c[k]-l)*(1-l)/(hi-l)
		}
	}
	return c
}

func setLum(c [3]float64, l float64) [3]float64 {
	d := l - lum(c)
	return clipColor([3]float64{c[0] + d, c[1] + d, c[2] + d})
}

func sat(c [3]float64) float64 {
	return math.Max(c[0], math.Max(c[1], c[2])) - math.Min(c[0], math.Min(c[1], c[2]))
}

func setSat(c [3]float64, s float64) [3]float64 {
	lo, mid, hi := 0, 1, 2
	if c[lo] > c[mid] {
		lo, mid = mid, lo
	}
	if c[mid] > c[hi] {
		mid, hi = hi, mid
	}
	if c[lo] > c[mid] {
		lo, mid = mid, lo
	}
	var out [3]float64
	if c[hi] > c[lo] {
		out[mid] = (c[mid] - c[lo]) * s / (c[hi] - c[lo])
		out[hi] = s
	}
	return out
}
