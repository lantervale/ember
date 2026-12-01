package css

import "github.com/lantervale/ember/ui/internal/style"

// border-image-slice is written from its style, moving or still, as
// mask-border's is. border-image-width is written from its style while
// it moves, and as declared while still: its style keeps a calc() of a length and a
// percentage as the length alone. border-image-repeat is written from
// its style, moving or still, as mask-border's is (maskborder.go).
var (
	_ = writes("border-image-slice", borderImageSliceText, always)
	_ = writes("border-image-width", borderImageWidthText, whileMoving)
	_ = writes("border-image-repeat", borderImageRepeatText, always)
)

func borderImageSliceText(s *style.Computed) string { return imageSliceText(s.BorderImage) }

func borderImageWidthText(s *style.Computed) string { return imageWidthsText(s.BorderImageWidth) }

func borderImageRepeatText(s *style.Computed) string { return imageRepeatText(s.BorderImageRepeat) }
