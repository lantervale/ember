//ember:token-free
package css

import (
	"github.com/lantervale/ember/internal/computed"
)

var (
	_ = writes(computed.PropFontSize, fontSizeText, whileMoving)
	_ = writes(computed.PropLineHeight, lineHeightText, whileMoving)
	_ = writes(computed.PropFontFamily, fontFamilyText, whileMoving)
	_ = writes(computed.PropCaps, fontCapsText, whileMoving)
	_ = writes(computed.PropEmoji, fontEmojiText, whileMoving)
)

func fontSizeText(s *computed.Computed) string {
	return decimal(s.Font.Size) + "px"
}

// lineHeightText is line-height while it moves: normal, a number, or
// pixels.
func lineHeightText(s *computed.Computed) string {
	height := s.LineHeight
	switch {
	case height.Normal:
		return kwNormal
	case height.Factor != 0:
		return decimal(height.Factor)
	}

	return decimal(height.Px) + "px"
}

// fontFamilyText is font-family while it moves: each name bare where it
// is one identifier, quoted otherwise.
func fontFamilyText(s *computed.Computed) string {
	return FontFamily(s.Font.Family)
}

// fontCapsText is font-variant-caps while it moves: its keyword.
func fontCapsText(s *computed.Computed) string {
	for name, caps := range capsWords {
		if caps == s.Font.Caps {
			return name
		}
	}

	return ""
}

// fontEmojiText is font-variant-emoji while it moves: its keyword.
func fontEmojiText(s *computed.Computed) string {
	for name, emoji := range emojiWords {
		if emoji == s.Font.Emoji {
			return name
		}
	}

	return ""
}
