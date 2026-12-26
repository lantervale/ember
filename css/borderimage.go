//ember:token-free
package css

import "github.com/lantervale/ember/internal/computed"

// border-image-slice is written from its style, moving or still, as
// mask-border's is. border-image-width is written from its style while
// it moves, and as declared while still: its style keeps a calc() of a length and a
// percentage as the length alone. border-image-repeat is written from
// its style, moving or still, as mask-border's is (maskborder.go), and so
// is border-image-outset, lengths and numbers only.
var (
	_ = writes(computed.PropBorderImageSlice, borderImageSliceText, always)
	_ = writes(computed.PropBorderImageWidth, borderImageWidthText, whileMoving)
	_ = writes(computed.PropBorderImageRepeat, borderImageRepeatText, always)
	_ = writes(computed.PropBorderImageOutset, borderImageOutsetText, always)
)

func borderImageSliceText(s *computed.Computed) string { return imageSliceText(s.BorderImage) }

func borderImageWidthText(s *computed.Computed) string { return imageWidthsText(s.BorderImageWidth) }

func borderImageRepeatText(s *computed.Computed) string { return imageRepeatText(s.BorderImageRepeat) }

func borderImageOutsetText(s *computed.Computed) string { return imageWidthsText(s.BorderImageOutset) }
