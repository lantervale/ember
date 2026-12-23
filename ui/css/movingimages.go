package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

var (
	_ = writes(propBackgroundImage, func(s *computed.Computed) string { return imagesText(s.BackgroundImages) }, always)
	_ = writes(propMaskImage, func(s *computed.Computed) string { return imagesText(s.MaskImages) }, always)
	_ = writes("border-image-source", func(s *computed.Computed) string { return s.BorderImage.Text }, always)
	_ = writes(propMaskBorderSource, func(s *computed.Computed) string { return s.MaskBorder.Image.Text }, always)
)

// imageText is an image or a list of them as getComputedStyle writes
// it: its colours computed in the element's scheme, currentColor its
// colour, then its gradients written as computedImages does.
func (x *ctx) imageText(v []Component) string {
	current := currentColourOf(x.c)
	inItsScheme := inScheme(v, x.c.Dark)
	resolved := computedColours(withCurrentColour(inItsScheme, current))
	return x.computedImages(resolved)
}

// imagesText is background-image's or mask-image's layers as their
// cascade wrote them: none with no layer, the initial value, and ""
// where one has no text.
func imagesText(images []computed.Image) string {
	if len(images) == 0 {
		return kwNone
	}
	texts := make([]string, len(images))
	for i, img := range images {
		if img.Text == "" {
			return ""
		}
		texts[i] = img.Text
	}
	return strings.Join(texts, ", ")
}

// fadeGradientText is a gradient of a cross-fade() as computed, which
// names it in the cross-fade's own address.
func (x *ctx) fadeGradientText(v []Component) string {
	return canonicalGradient(v[0], x.computedWords)
}
