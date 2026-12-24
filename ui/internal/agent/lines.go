package agent

import (
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/style"
)

const noshadeAttribute = "noshade"

// lineColourOf is what a horizontal line says of its colour: flat where it has one
// or, without, where it is not shaded.
func lineColourOf(written []rules.Attribute) []rules.Declaration {
	for _, attribute := range written {
		if attribute.Name != colorAttribute {
			continue
		}
		colour, given := legacyColour(attribute.Value)
		if given {
			return flatLine(colour)
		}
	}

	for _, attribute := range written {
		if attribute.Name == noshadeAttribute {
			return flatLine(style.RGB(0x80, 0x80, 0x80))
		}
	}

	return nil
}

func flatLine(colour style.AnyColor) []rules.Declaration {
	var declared []rules.Declaration
	declared = append(declared, style.BorderStyle(style.BorderSolid)...)
	declared = append(declared, style.BorderColor(colour)...)

	return append(declared, style.BackgroundColor(colour))
}

// lineSizeOf is how thick a horizontal line is, its two borders of a pixel within;
// one of a pixel or less has its top border alone.
func lineSizeOf(value string) []rules.Declaration {
	const borders = 2

	thickness, _ := LeadingInteger(value)
	if thickness < borders {
		return []rules.Declaration{style.BorderBottomWidth(style.Px(0))}
	}
	between := style.Px(float64(thickness - borders))

	return []rules.Declaration{style.Height(between)}
}

// pictureBorderOf is the border of a picture.
func pictureBorderOf(value string) []rules.Declaration {
	pixels, given := LeadingInteger(value)
	if !given {
		return nil
	}
	width := style.BorderWidth(style.Px(float64(pixels)))

	return append(width, style.BorderStyle(style.BorderSolid)...)
}
