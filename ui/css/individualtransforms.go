//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

var (
	_ = writes("translate", translateText, always)
	_ = writes("rotate", rotateText, always)
	_ = writes("scale", scaleText, always)
)

// translateText is translate as getComputedStyle writes it: its z left
// out when it is none, then its y too.
func translateText(s *computed.Computed) string {
	t := s.Translate
	if !t.Set {
		return kwNone
	}
	x := lengthValue(t.X)
	y := lengthValue(t.Y)
	switch {
	case t.Z != 0:
		return x + " " + y + " " + decimal(t.Z) + "px"
	case t.Y == computed.Px(0):
		return x
	}
	return x + " " + y
}

// rotateText is rotate as getComputedStyle writes it: an axis along x, y
// or z named, z left out, a negative one turning the angle the other
// way; any other axis as written.
func rotateText(s *computed.Computed) string {
	r := s.Rotate
	if !r.Set {
		return kwNone
	}
	x, y, z := r.Axis[0], r.Axis[1], r.Axis[2]
	switch {
	case x == 0 && y == 0 && z != 0:
		return degrees(sign(z) * r.Deg)
	case y == 0 && z == 0 && x != 0:
		return "x " + degrees(sign(x)*r.Deg)
	case x == 0 && z == 0 && y != 0:
		return "y " + degrees(sign(y)*r.Deg)
	}
	axis := []string{decimal(x), decimal(y), decimal(z), degrees(r.Deg)}
	return strings.Join(axis, " ")
}

func degrees(v float32) string { return decimal(v) + "deg" }

func sign(v float32) float32 {
	if v < 0 {
		return -1
	}
	return 1
}

// scaleText is scale as getComputedStyle writes it: its z left out when
// it is one, then its y too when it is x's.
func scaleText(s *computed.Computed) string {
	sc := s.Scale
	if !sc.Set {
		return kwNone
	}
	x := decimal(sc.X)
	y := decimal(sc.Y)
	switch {
	case sc.Z != 1:
		return x + " " + y + " " + decimal(sc.Z)
	case sc.Y == sc.X:
		return x
	}
	return x + " " + y
}
