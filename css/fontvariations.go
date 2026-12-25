//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
)

var _ = writes(computed.PropFontVariations, fontVariationsText, always)

// fontVariationsText is font-variation-settings as getComputedStyle
// writes it.
func fontVariationsText(s *computed.Computed) string {
	axes := s.Font.Variations
	if len(axes) == 0 {
		return kwNormal
	}
	parts := make([]string, len(axes))
	for i, axis := range axes {
		parts[i] = cssString(axis.Tag) + " " + decimal(axis.Value)
	}

	return strings.Join(parts, ", ")
}
