package agent

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/rules"
	"github.com/lantervale/ember/ui/style"
)

// Hints are the attributes that style their element, for html's defaults as the
// groups forHTML are. Their order counts: of two that set one property, the later
// wins.
func Hints() []rules.Hint {
	filled := []string{"body", "table", "thead", "tbody", "tfoot", "tr", "td", "th", "col", "colgroup"}

	return []rules.Hint{
		{Elements: filled, Attribute: "bgcolor", Declares: backgroundOf},
		{Elements: filled, Attribute: "background", Declares: pictureOf},
		{Elements: []string{"body"}, Attribute: "text", Declares: textColourOf},
		{Elements: []string{"font"}, Attribute: "color", Declares: textColourOf},
	}
}

func backgroundOf(value string) []rules.Declaration {
	colour, given := legacyColour(value)
	if !given {
		return nil
	}

	return []rules.Declaration{style.BackgroundColor(colour)}
}

func textColourOf(value string) []rules.Declaration {
	colour, given := legacyColour(value)
	if !given {
		return nil
	}

	return []rules.Declaration{style.Color(colour)}
}

func pictureOf(value string) []rules.Declaration {
	address := strings.TrimSpace(value)
	if address == "" {
		return nil
	}

	return []rules.Declaration{style.BackgroundImage(style.Picture(address))}
}

// legacyColour is LegacyColour as a colour of a rule.
func legacyColour(value string) (style.AnyColor, bool) {
	colour, given := LegacyColour(value)
	if !given {
		return style.AnyColor{}, false
	}

	red := uint8(colour >> 16 & 0xff)
	green := uint8(colour >> 8 & 0xff)
	blue := uint8(colour & 0xff)

	return style.RGB(red, green, blue), true
}
