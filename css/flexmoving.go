//ember:token-free
package css

import (
	"strconv"

	"github.com/lantervale/ember/internal/computed"
)

// The numbers of flex items and multi-column containers, written from
// the style they show while a transition or an animation moves them.

var (
	_ = writes("flex-grow", flexGrowText, whileMoving)
	_ = writes("flex-shrink", flexShrinkText, whileMoving)
	_ = writes(computed.PropOrder, orderText, whileMoving)
	_ = writes(computed.PropColumnCount, columnCountText, always)
)

func flexGrowText(s *computed.Computed) string { return decimal(s.Grow) }

func flexShrinkText(s *computed.Computed) string { return decimal(s.Shrink) }

func orderText(s *computed.Computed) string { return strconv.Itoa(s.Order) }

// columnCountText is column-count, 0 standing for auto.
func columnCountText(s *computed.Computed) string {
	if s.ColumnCount == 0 {
		return kwAuto
	}
	return strconv.Itoa(s.ColumnCount)
}
