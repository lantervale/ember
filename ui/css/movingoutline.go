package css

import "github.com/lantervale/ember/ui/internal/style"

// An outline's width and offset are px held as numbers: they are written
// from their style while they move.
var (
	_ = writes(propOutlineWidth, outlineWidthText, whileMoving)
	_ = writes("outline-offset", outlineOffsetText, whileMoving)
)

func outlineWidthText(s *style.Computed) string { return lengthValue(style.Px(s.OutlineWidth)) }

func outlineOffsetText(s *style.Computed) string { return lengthValue(style.Px(s.OutlineOffset)) }
