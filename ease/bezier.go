package ease

import "math"

// CubicBezier is the easing that follows a curve from (0, 0) to (1, 1)
// bent by its two control points, (x1, y1) and (x2, y2): the curve's y
// where its x is the progress, as CSS's cubic-bezier(). x1 and x2 are
// from 0 to 1; y1 and y2 past them overshoot.
func CubicBezier(x1, y1, x2, y2 float64) Func {
	bez := func(p1, p2, s float64) float64 {
		return 3*(1-s)*(1-s)*s*p1 + 3*(1-s)*s*s*p2 + s*s*s
	}
	slope := func(p1, p2, s float64) float64 {
		return 3*(1-s)*(1-s)*p1 + 6*(1-s)*s*(p2-p1) + 3*s*s*(1-p2)
	}
	return func(t float32) float32 {
		x := float64(t)
		if x <= 0 || x >= 1 {
			return t
		}
		s := x
		for range 8 {
			d := slope(x1, x2, s)
			if math.Abs(d) < 1e-7 {
				break
			}
			s -= (bez(x1, x2, s) - x) / d
		}
		if math.Abs(bez(x1, x2, s)-x) > 1e-6 {
			lo, hi := 0.0, 1.0
			s = x
			for range 40 {
				if bez(x1, x2, s) < x {
					lo = s
				} else {
					hi = s
				}
				s = (lo + hi) / 2
			}
		}
		return float32(bez(y1, y2, s))
	}
}
