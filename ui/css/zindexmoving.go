//ember:token-free
package css

import (
	"strconv"

	"github.com/lantervale/ember/ui/internal/computed"
)

var _ = writes(propZIndex, zIndexText, whileMoving)

// zIndexText is z-index while it moves: auto, or its integer.
func zIndexText(s *computed.Computed) string {
	if s.ZAuto {
		return kwAuto
	}

	return strconv.Itoa(s.ZIndex)
}
