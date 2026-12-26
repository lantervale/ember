//ember:token-free
package css

import (
	"github.com/lantervale/ember/internal/computed"
)

var _ = writes(computed.PropFontStretch, fontStretchText, always)

// fontStretchText is font-stretch as getComputedStyle writes it: a
// percentage of the normal width, keywords worked out.
func fontStretchText(s *computed.Computed) string {
	return decimal(s.Font.Stretch) + "%"
}
