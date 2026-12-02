package css

import "github.com/lantervale/ember/ui/internal/style"

// row-gap and column-gap, written from the style they show while a
// transition or an animation moves or flips them: normal, held as auto,
// written as normal.

var (
	_ = writes("row-gap", gapText(rowGapOf), whileMoving)
	_ = writes("column-gap", gapText(columnGapOf), whileMoving)
)

func rowGapOf(s *style.Computed) style.Length { return s.Gap.Height }

func columnGapOf(s *style.Computed) style.Length { return s.Gap.Width }

// gapText writes the gap get reads: normal, or its length.
func gapText(get func(s *style.Computed) style.Length) func(s *style.Computed) string {
	return func(s *style.Computed) string {
		gap := get(s)
		if gap.Kind == style.Auto {
			return kwNormal
		}
		return lengthValue(gap)
	}
}
