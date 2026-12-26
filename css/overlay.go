//ember:token-free
package css

import "github.com/lantervale/ember/internal/computed"

var _ = writes(computed.PropOverlay, overlayText, always)

// overlayText is overlay as getComputedStyle writes it.
func overlayText(s *computed.Computed) string {
	if s.Overlay == "" {
		return kwNone
	}
	return s.Overlay
}
