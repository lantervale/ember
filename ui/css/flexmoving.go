package css

import (
	"strconv"

	"github.com/lantervale/ember/ui/internal/style"
)

// The numbers of flex items and multi-column containers, written from
// the style they show while a transition or an animation moves them.

var (
	_ = writes("flex-grow", flexGrowText, whileMoving)
	_ = writes("flex-shrink", flexShrinkText, whileMoving)
	_ = writes("order", orderText, whileMoving)
	_ = writes("column-count", columnCountText, whileMoving)
	_ = writes("column-rule-width", columnRuleWidthText, whileMoving)
)

func flexGrowText(s *style.Computed) string { return decimal(s.Grow) }

func flexShrinkText(s *style.Computed) string { return decimal(s.Shrink) }

func orderText(s *style.Computed) string { return strconv.Itoa(s.Order) }

// columnCountText is column-count, 0 standing for auto.
func columnCountText(s *style.Computed) string {
	if s.ColumnCount == 0 {
		return kwAuto
	}
	return strconv.Itoa(s.ColumnCount)
}

func columnRuleWidthText(s *style.Computed) string { return decimal(s.ColumnRuleWidth) + "px" }
