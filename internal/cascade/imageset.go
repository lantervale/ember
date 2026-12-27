package cascade

import (
	"cmp"
	"math"
	"slices"

	"github.com/lantervale/ember/internal/values"
)

// ReadsPictureType reports whether the program reads pictures of a media
// type, "" for any: an image-set() leaves out the pictures whose type() it
// does not. ui, which has the decoders, gives its own.
//
//nolint:gochecknoglobals // ui plugs its decoders in once, as the program starts
var ReadsPictureType = func(string) bool { return true }

// candidate is a picture an image-set() may show and its density.
type candidate struct {
	picture values.Image
	density float64
}

// pictured is the picture s shows on the element and how many of its pixels
// make one point: s itself, and 0, which stands for 1, but for an
// image-set(), whose picture is chosen for the screen as Chrome chooses it.
// Of the pictures of a type the program reads, it is the first of the least
// density that covers the screen's, else the first of the greatest; none
// where that one is of 0, whose size has no end.
func (x *ctx) pictured(s values.Image) (values.Image, float32) {
	if s.Kind != values.ImageSet {
		return s, 0
	}

	candidates := x.candidates(s.Choices)
	if len(candidates) == 0 {
		return values.Image{}, 0
	}
	byDensity := func(a, b candidate) int { return cmp.Compare(a.density, b.density) }
	screen := float64(max(x.env.dppx, 1))
	covers := func(c candidate) bool { return c.density >= screen }

	chosen := slices.MaxFunc(candidates, byDensity)
	if covering := slices.DeleteFunc(candidates, func(c candidate) bool { return !covers(c) }); len(covering) > 0 {
		chosen = slices.MinFunc(covering, byDensity)
	}
	if chosen.density <= 0 {
		return values.Image{}, 0
	}

	return chosen.picture, float32(min(chosen.density, math.MaxFloat32))
}

// candidates are the pictures of an image-set() of a type the program reads,
// each with its density on the element.
func (x *ctx) candidates(choices []values.ImageChoice) []candidate {
	var out []candidate
	for _, choice := range choices {
		if choice.Typed && !ReadsPictureType(choice.Type) {
			continue
		}
		out = append(out, candidate{
			picture: choice.Picture,
			density: choice.Density(x),
		})
	}

	return out
}
