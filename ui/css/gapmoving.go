package css

import "github.com/lantervale/ember/ui/internal/style"

// row-gap and column-gap, written from the style they compute to, moving
// or still: normal, held as auto, written as normal, and a calculation of
// lengths as its px, never under 0.

var (
	_ = writes("row-gap", gapText(rowGapOf), always)
	_ = writes("column-gap", gapText(columnGapOf), always)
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
		return nonNegativeLengthValue(gap)
	}
}
