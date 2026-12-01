package css

import "github.com/lantervale/ember/ui/internal/style"

var _ = writes("font-weight", fontWeightText, always)

// fontWeightText is font-weight as getComputedStyle writes it: a number,
// normal 400 and bold 700, bolder and lighter worked out of the parent's.
func fontWeightText(s *style.Computed) string {
	return decimal(s.Font.Weight)
}
