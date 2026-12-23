//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/computed"

var (
	_ = writes("letter-spacing", letterSpacingText, whileMoving)
	_ = writes("word-spacing", wordSpacingText, whileMoving)
)

// letterSpacingText is letter-spacing as getComputedStyle writes it
// while it moves: normal for no spacing, as Chrome writes it.
func letterSpacingText(s *computed.Computed) string {
	spacing := s.LetterSpacing
	if spacing.Px == 0 && spacing.Percent == 0 {
		return kwNormal
	}

	return spacingText(spacing)
}

// wordSpacingText is word-spacing as getComputedStyle writes it while
// it moves: 0px for no spacing, as Chrome writes it.
func wordSpacingText(s *computed.Computed) string {
	return spacingText(s.WordSpacing)
}

func spacingText(spacing computed.Spacing) string {
	return lengthPercentValue(spacing.Px, spacing.Percent, spacing.Percent != 0)
}
