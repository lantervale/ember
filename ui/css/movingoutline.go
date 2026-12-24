//ember:token-free
package css

import "github.com/lantervale/ember/internal/computed"

// An outline's width and offset are px held as numbers: they are written
// from their style while they move.
var (
	_ = writes(computed.PropOutlineWidth, outlineWidthText, whileMoving)
	_ = writes("outline-offset", outlineOffsetText, whileMoving)
)

func outlineWidthText(s *computed.Computed) string { return lengthValue(computed.Px(s.OutlineWidth)) }

func outlineOffsetText(s *computed.Computed) string { return lengthValue(computed.Px(s.OutlineOffset)) }
