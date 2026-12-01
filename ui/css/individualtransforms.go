package css

import "github.com/lantervale/ember/ui/internal/style"

var (
	_ = writes("translate", translateText, always)
	_ = writes("rotate", rotateText, always)
	_ = writes("scale", scaleText, always)
)

// translateText is translate as getComputedStyle writes it: its y left
// out when it is none.
func translateText(s *style.Computed) string {
	t := s.Translate
	if !t.Set {
		return kwNone
	}
	x := lengthValue(t.X)
	if t.Y == style.Px(0) {
		return x
	}
	return x + " " + lengthValue(t.Y)
}

// rotateText is rotate as getComputedStyle writes it, about z in degrees.
func rotateText(s *style.Computed) string {
	r := s.Rotate
	if !r.Set {
		return kwNone
	}
	return decimal(r.Deg) + "deg"
}

// scaleText is scale as getComputedStyle writes it: one factor when both
// are alike.
func scaleText(s *style.Computed) string {
	sc := s.Scale
	if !sc.Set {
		return kwNone
	}
	x := decimal(sc.X)
	if sc.Y == sc.X {
		return x
	}
	return x + " " + decimal(sc.Y)
}
