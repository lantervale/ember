//ember:token-free
package css

import (
	"github.com/lantervale/ember/internal/computed"
)

var (
	_ = writes("transform-origin", transformOriginText, always)
	_ = writes("perspective", perspectiveText, always)
	_ = writes("perspective-origin", perspectiveOriginText, always)
)

// transformOriginText is transform-origin as computed: x and y, then z
// when it is not zero.
func transformOriginText(s *computed.Computed) string {
	text := originText(s.TransformOrigin)
	if s.TransformOriginZ == 0 {
		return text
	}
	return text + " " + decimal(s.TransformOriginZ) + "px"
}

func perspectiveOriginText(s *computed.Computed) string { return originText(s.PerspectiveOrigin) }

func originText(o computed.Size[computed.Length]) string {
	return lengthValue(o.Width) + " " + lengthValue(o.Height)
}

// perspectiveText is perspective: none, or its distance in pixels.
func perspectiveText(s *computed.Computed) string {
	if s.Perspective.Kind == computed.Auto {
		return kwNone
	}
	return lengthValue(s.Perspective)
}
