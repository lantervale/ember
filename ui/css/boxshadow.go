//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

var _ = writes("box-shadow", boxShadowText, always)

// boxShadowText is box-shadow as getComputedStyle writes it: each
// shadow's colour first, then its offsets, blur radius and spread in
// pixels, and inset last where it is one.
func boxShadowText(s *computed.Computed) string {
	if len(s.Shadows) == 0 {
		return kwNone
	}
	written := make([]string, len(s.Shadows))
	for i, sh := range s.Shadows {
		parts := []string{
			dropShadowArgs(sh),
			decimal(sh.Spread) + "px",
		}
		if sh.Inset {
			parts = append(parts, kwInset)
		}
		written[i] = strings.Join(parts, " ")
	}

	return strings.Join(written, ", ")
}
