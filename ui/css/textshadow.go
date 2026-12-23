//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

var _ = writes("text-shadow", textShadowText, always)

// textShadowText is text-shadow as getComputedStyle writes it: each
// shadow's colour first, then its offsets and blur radius in pixels.
func textShadowText(s *computed.Computed) string {
	if len(s.TextShadows) == 0 {
		return kwNone
	}
	written := make([]string, len(s.TextShadows))
	for i, sh := range s.TextShadows {
		written[i] = dropShadowArgs(sh)
	}

	return strings.Join(written, ", ")
}
