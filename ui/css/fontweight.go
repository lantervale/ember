//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/computed"

var _ = writes("font-weight", fontWeightText, always)

// fontWeightText is font-weight as getComputedStyle writes it: a number,
// normal 400 and bold 700, bolder and lighter worked out of the parent's.
func fontWeightText(s *computed.Computed) string {
	return decimal(s.Font.Weight)
}
