package css

import (
	"github.com/lantervale/ember/internal/computed"

	"github.com/lantervale/ember/internal/values"
)

const kwFill = "fill"

// readImageSlice reads a slice longhand: one to four numbers or
// percentages, side by side as the sides go, and fill first or last.
func readImageSlice(v []Component) (values.ImageSlice, bool) {
	var s values.ImageSlice
	var n []computed.ImageSlice
	for _, c := range v {
		if isWord(c, kwFill) {
			s.Fill = true
			continue
		}
		side, _ := sliceSide(c)
		n = append(n, side)
	}
	if len(n) == 0 || len(n) > 4 {
		return values.ImageSlice{}, false
	}
	pick := [4][4]int{{0, 0, 0, 0}, {0, 1, 0, 1}, {0, 1, 2, 1}, {0, 1, 2, 3}}[len(n)-1]
	s.Sides = computed.Sides[computed.ImageSlice]{Top: n[pick[0]], Right: n[pick[1]], Bottom: n[pick[2]], Left: n[pick[3]]}

	return s, true
}

// sliceSide is one side of a slice, a number or a percentage.
func sliceSide(c Component) (computed.ImageSlice, bool) {
	if pixels, ok := knownNumber(c); ok {
		return computed.ImageSlice{V: float32(pixels)}, true
	}
	percent, ok := knownPercentage(c)

	return computed.ImageSlice{V: float32(percent), Pct: true}, ok
}

// readSourceImage reads a coloured single-image longhand's value,
// border-image-source's: none or one image, in the element's scheme as
// readImage reads it.
func readSourceImage(v []Component) (values.Image, bool) {
	return readImage(v)
}

// readSourceAsWritten reads a single-image longhand the token path never
// rewrote in the element's scheme, mask-border-source and list-style-image:
// none or one image as written, its light-dark() and system colours left.
// A gradient keeps its first word as its address too, which
// mask-border-source takes for one, as imageSource did
// (docs/05-ui/10-missing.md).
func readSourceAsWritten(v []Component) (values.Image, bool) {
	s, ok := readImageAsWritten(v)
	if ok && s.Kind == values.ImageGradient {
		s.Address = addressOf(v[0])
	}

	return s, ok
}
