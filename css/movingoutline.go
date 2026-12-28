//ember:token-free
package css

import "github.com/lantervale/ember/internal/computed"

const propOutlineOffset = "outline-offset"

// An outline's width and offset are px held as numbers: they are written
// from their style while they move.
var (
	_ = writes(computed.PropOutlineWidth, outlineWidthText, whileMoving)
	_ = writes(propOutlineOffset, outlineOffsetText, whileMoving)
)

// outlineLength is the width of c's outline, or its offset, as name says.
func outlineLength(name string, c *computed.Computed) float32 {
	if name == propOutlineOffset {
		return c.OutlineOffset
	}

	return c.OutlineWidth
}

func outlineWidthText(s *computed.Computed) string { return lengthValue(computed.Px(s.OutlineWidth)) }

func outlineOffsetText(s *computed.Computed) string { return lengthValue(computed.Px(s.OutlineOffset)) }
