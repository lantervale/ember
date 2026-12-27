//ember:token-free
package css

import "github.com/lantervale/ember/internal/computed"

var (
	_ = writes("letter-spacing", letterSpacingText, whileMoving)
	_ = writes("word-spacing", wordSpacingText, whileMoving)
)

// unspacedText is c, a letter-spacing or a word-spacing that adds nothing, as Chrome's
// computed value has it: normal between letters, 0px between words, whichever its author
// wrote; false for any other value.
func unspacedText(name string, c Component) (string, bool) {
	unset := isWord(c, kwNormal)
	nothing := (c.Kind == Number || c.Kind == Dimension) && c.Num == 0
	if !unset && !nothing {
		return "", false
	}

	switch name {
	case cssLetterSpacing:
		return kwNormal, true
	case cssWordSpacing:
		return zeroPx, true
	}

	return "", false
}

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
