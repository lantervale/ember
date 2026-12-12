package css

import (
	"github.com/lantervale/ember/ui/internal/style"
)

var (
	_ = writes(propFontSize, fontSizeText, whileMoving)
	_ = writes(propFontStyle, fontStyleText, whileMoving)
	_ = writes(propLineHeight, lineHeightText, whileMoving)
	_ = writes(propFontFamily, fontFamilyText, whileMoving)
	_ = writes(propCaps, fontCapsText, whileMoving)
)

func fontSizeText(s *style.Computed) string {
	return decimal(s.Font.Size) + "px"
}

// fontStyleText is font-style while it moves: italic or normal, the two
// a flip between them shows.
func fontStyleText(s *style.Computed) string {
	if s.Font.Italic {
		return "italic"
	}

	return kwNormal
}

// lineHeightText is line-height while it moves: normal, a number, or
// pixels.
func lineHeightText(s *style.Computed) string {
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
func fontFamilyText(s *style.Computed) string {
	return FontFamily(s.Font.Family)
}

// fontCapsText is font-variant-caps while it moves: its keyword.
func fontCapsText(s *style.Computed) string {
	for name, caps := range capsWords {
		if caps == s.Font.Caps {
			return name
		}
	}

	return ""
}
