package css

import "github.com/lantervale/ember/ui/internal/computed"

const kwFill = "fill"

// specifiedImageSlice is border-image-slice read: its slices side by side
// and whether the middle is drawn too.
type specifiedImageSlice struct {
	Sides computed.Sides[computed.ImageSlice]
	Fill  bool
}

// readImageSlice reads a slice longhand: one to four numbers or
// percentages, side by side as the sides go, and fill first or last.
func readImageSlice(v []Component) (specifiedImageSlice, bool) {
	var s specifiedImageSlice
	var n []computed.ImageSlice
	for _, c := range v {
		if isWord(c, kwFill) {
			s.Fill = true
			continue
		}
		n = append(n, computed.ImageSlice{V: float32(c.Num), Pct: c.Kind == Percentage})
	}
	if len(n) == 0 || len(n) > 4 {
		return specifiedImageSlice{}, false
	}
	pick := [4][4]int{{0, 0, 0, 0}, {0, 1, 0, 1}, {0, 1, 2, 1}, {0, 1, 2, 3}}[len(n)-1]
	s.Sides = computed.Sides[computed.ImageSlice]{Top: n[pick[0]], Right: n[pick[1]], Bottom: n[pick[2]], Left: n[pick[3]]}

	return s, true
}

// readSourceImage reads a coloured single-image longhand's value,
// border-image-source's: none or one image, in the element's scheme as
// readImage reads it.
func readSourceImage(v []Component) (specifiedImage, bool) {
	return readImage(v)
}

// settingSourceInScheme is the set of a coloured single-image longhand on
// the element: its value read in the element's scheme alone, as the token
// path rewrote it before it was set, then given to apply.
func settingSourceInScheme(apply func(x *ctx, s specifiedImage)) func(x *ctx, v []Component) {
	return func(x *ctx, v []Component) {
		s, _ := readImageAsWritten(inScheme(v, x.c.Dark))
		apply(x, s)
	}
}

// readSourceAsWritten reads a single-image longhand the token path never
// rewrote in the element's scheme, mask-border-source and list-style-image:
// none or one image as written, its light-dark() and system colours left.
// A gradient keeps its first word as its address too, which
// mask-border-source takes for one, as imageSource did
// (docs/05-ui/10-missing.md).
func readSourceAsWritten(v []Component) (specifiedImage, bool) {
	s, ok := readImageAsWritten(v)
	if ok && s.Kind == imgGradient {
		s.Address = addressOf(v[0])
	}

	return s, ok
}
