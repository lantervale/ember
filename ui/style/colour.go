package style

import (
	"fmt"
	"math"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// AnyColor is what a property such as Color takes: a colour as it is, or one that
// waits for the element, such as CurrentColor. RGB, RGBA and Hex make one; the zero
// value is as clear as Transparent.
type AnyColor = values.ColourValue

// The colours with a name.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	// CurrentColor is the colour of the element's text; for Color itself, its
	// parent's.
	CurrentColor = AnyColor{Kind: values.ColourCurrent}
	// Transparent lets what is behind show through.
	Transparent = AnyColor{Name: "transparent"}
)

// The system colours: each is a colour of the light scheme and one of the dark,
// the one of the scheme the element is drawn in where it is declared, as Chrome
// resolves them. What the element holds inherits the colour, not its name.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	// SystemCanvas is the background of a page.
	SystemCanvas = system("canvas")
	// SystemCanvasText is the text on SystemCanvas.
	SystemCanvasText = system("canvastext")
	// SystemField is the background of a field.
	SystemField = system("field")
	// SystemFieldText is the text of a field.
	SystemFieldText = system("fieldtext")
	// SystemButtonFace is the background of a button.
	SystemButtonFace = system("buttonface")
	// SystemButtonText is the text of a button.
	SystemButtonText = system("buttontext")
	// SystemButtonBorder is the border of a button.
	SystemButtonBorder = system("buttonborder")
	// SystemLinkText is the text of a link not yet visited.
	SystemLinkText = system("linktext")
	// SystemVisitedText is the text of a link visited.
	SystemVisitedText = system("visitedtext")
	// SystemActiveText is the text of a link pressed.
	SystemActiveText = system("activetext")
	// SystemGrayText is the text of what is disabled.
	SystemGrayText = system("graytext")
	// SystemHighlight is the background of a selected text.
	SystemHighlight = system("highlight")
	// SystemHighlightText is a selected text.
	SystemHighlightText = system("highlighttext")
	// SystemMark is the background of a text marked, as a mark element is.
	SystemMark = system("mark")
	// SystemMarkText is the text on SystemMark.
	SystemMarkText = system("marktext")
	// SystemSelectedItem is the background of an item chosen, as an option.
	SystemSelectedItem = system("selecteditem")
	// SystemSelectedItemText is the text on SystemSelectedItem.
	SystemSelectedItemText = system("selecteditemtext")
	// SystemAccentColor is the background of a control marked by its accent,
	// as a check.
	SystemAccentColor = system("accentcolor")
	// SystemAccentColorText is the text on SystemAccentColor.
	SystemAccentColorText = system("accentcolortext")
)

// system is the system colour of that name, in lower case.
func system(name string) AnyColor {
	named, known := values.SystemColour(name)
	if !known {
		panic("style: no system colour is named " + name)
	}

	return AnyColor{
		Kind: values.ColourWritten,
		Expr: named,
	}
}

// RGB is an opaque colour by its red, green and blue in sRGB, each 0 to 255.
//
//go:noinline
func RGB(red, green, blue uint8) AnyColor {
	return RGBA(red, green, blue, 1)
}

// RGBA is RGB with its alpha, from 0, clear, to 1, opaque; beyond either it is
// held to it, and an alpha that is no number is 0.
//
//go:noinline
func RGBA(red, green, blue uint8, alpha float64) AnyColor {
	if math.IsNaN(alpha) {
		alpha = 0
	}

	return inSRGB(SRGB{
		R: float64(red) / values.RGBScale,
		G: float64(green) / values.RGBScale,
		B: float64(blue) / values.RGBScale,
		A: min(max(alpha, 0), 1),
	})
}

// Hex is a colour in "#rgb", "#rgba", "#rrggbb" or "#rrggbbaa", for constants in
// code: it panics on a string that is no hex colour.
//
//go:noinline
func Hex(text string) AnyColor {
	digits, marked := strings.CutPrefix(text, "#")
	if !marked {
		panic("style: " + text + " is no hex colour: it starts with #")
	}
	colour, err := parseHex(digits)
	if err != nil {
		panic(err.Error())
	}

	return colour
}

// ParseColor is the colour text names, for text that comes from data: a hex colour as
// Hex takes it, a colour name of CSS such as "tomato", "transparent" or "currentcolor",
// in either case. It reads no function, such as rgb(), and no space around the colour.
//
//go:noinline
func ParseColor(text string) (AnyColor, error) {
	if digits, marked := strings.CutPrefix(text, "#"); marked {
		return parseHex(digits)
	}

	name := strings.ToLower(text)
	switch name {
	case "transparent":
		return Transparent, nil
	case "currentcolor":
		return CurrentColor, nil
	}

	rgb, known := values.NamedColour(name)
	if !known {
		return AnyColor{}, fmt.Errorf("style: %q is no colour", text)
	}

	red := uint8(rgb >> 16 & 0xff)
	green := uint8(rgb >> 8 & 0xff)
	blue := uint8(rgb & 0xff)
	colour := RGB(red, green, blue)
	colour.Name = name

	return colour, nil
}

func parseHex(digits string) (AnyColor, error) {
	read, err := values.ParseHex(digits)
	if err != nil {
		return AnyColor{}, fmt.Errorf("style: %w", err)
	}

	return inSRGB(read), nil
}

func inSRGB(c SRGB) AnyColor {
	return AnyColor{
		Kind: values.ColourPlain,
		Plain: values.Colour{
			Ch:    [3]float64{c.R, c.G, c.B},
			Alpha: c.A,
		},
	}
}

// ColorValue is what a property that takes a colour is given: the colour, a keyword
// of the cascade, or a late value.
type ColorValue interface {
	AnyColor | Keyword | *Late[AnyColor]
}

// Color is the colour of an element's text, which what it holds inherits.
//
//go:noinline
func Color[V ColorValue](value V) Declaration {
	return declare[AnyColor]("color", value)
}

// BackgroundColor is the colour behind an element, under its background images.
//
//go:noinline
func BackgroundColor[V ColorValue](value V) Declaration {
	return declare[AnyColor]("background-color", value)
}

// AccentColor is the colour a control marks its state with: a check, the part done
// of a slider or of a progress bar. Initial leaves it to the control.
//
//go:noinline
func AccentColor[V ColorValue](value V) Declaration {
	return declare[AnyColor]("accent-color", value)
}

// CaretColor is the colour of the bar that marks where a text is typed. Initial
// leaves it to the text's colour.
//
//go:noinline
func CaretColor[V ColorValue](value V) Declaration {
	return declare[AnyColor]("caret-color", value)
}

// ColorSchemeSet is what ColorScheme takes: the schemes an element can be drawn in,
// joined with |.
type ColorSchemeSet = computed.ColorScheme

// The schemes of an element.
const (
	// ColorSchemeNormal is the light one, and says nothing of the element.
	ColorSchemeNormal ColorSchemeSet = 0
	ColorSchemeLight                 = computed.SchemeLight
	ColorSchemeDark                  = computed.SchemeDark
	// ColorSchemeOnly, joined to another, keeps the person's setting from changing it.
	ColorSchemeOnly = computed.SchemeOnly
)

// ColorSchemeValue is what ColorScheme is given: a ColorSchemeSet, a keyword of the
// cascade, or a late value.
type ColorSchemeValue interface {
	ColorSchemeSet | Keyword | *Late[ColorSchemeSet]
}

// ColorScheme is which schemes an element's own parts, such as its scrollbars and
// its controls, can be drawn in: the one the Document prefers where it has both.
//
//go:noinline
func ColorScheme[V ColorSchemeValue](value V) Declaration {
	return declare[ColorSchemeSet]("color-scheme", value)
}
