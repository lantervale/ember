//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/computed"

// row-gap and column-gap, written from the style they compute to, moving
// or still: normal, held as auto, written as normal, and a calculation of
// lengths as its px, never under 0.

var (
	_ = writes("row-gap", gapText(rowGapOf), always)
	_ = writes("column-gap", gapText(columnGapOf), always)
)

func rowGapOf(s *computed.Computed) computed.Length { return s.Gap.Height }

func columnGapOf(s *computed.Computed) computed.Length { return s.Gap.Width }

// gapText writes the gap get reads: normal, or its length.
func gapText(get func(s *computed.Computed) computed.Length) func(s *computed.Computed) string {
	return func(s *computed.Computed) string {
		gap := get(s)
		if gap.Kind == computed.Auto {
			return kwNormal
		}
		return nonNegativeLengthValue(gap)
	}
}
