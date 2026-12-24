//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
)

var (
	_ = writes(computed.PropBackgroundImage, func(s *computed.Computed) string { return imagesText(s.BackgroundImages) },
		always)
	_ = writes(computed.PropMaskImage, func(s *computed.Computed) string { return imagesText(s.MaskImages) }, always)
	_ = writes("border-image-source", func(s *computed.Computed) string { return s.BorderImage.Text }, always)
	_ = writes(computed.PropMaskBorderSource, func(s *computed.Computed) string { return s.MaskBorder.Image.Text }, always)
)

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
