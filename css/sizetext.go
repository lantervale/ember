//ember:token-free
package css

import "github.com/lantervale/ember/internal/computed"

// column-width and flex-basis, written from the style they compute to,
// moving or still: a calculation of lengths as its px, as Chrome computes
// it, never under 0.

var (
	_ = writes("column-width", columnWidthText, always)
	_ = writes("flex-basis", flexBasisText, always)
)

// nonNegativeLengthValue is lengthValue for a length that is never under 0.
func nonNegativeLengthValue(l computed.Length) string {
	if l.Kind == computed.Fixed && !l.IsPercent && l.Px < 0 {
		l.Px = 0
	}
	return lengthValue(l)
}

func columnWidthText(s *computed.Computed) string { return nonNegativeLengthValue(s.ColumnWidth) }

// flexBasisText writes flex-basis's length or keyword, but max-content as
// it is declared: the style holds content as max-content too.
func flexBasisText(s *computed.Computed) string {
	if s.Basis.Kind == computed.MaxContent {
		return ""
	}
	return nonNegativeLengthValue(s.Basis)
}
