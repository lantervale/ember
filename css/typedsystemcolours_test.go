package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// systemColours are CSS's system colours, but for the deprecated ones, by their
// names as a declaration writes them.
func systemColours() map[string]style.AnyColor {
	return map[string]style.AnyColor{
		"canvas":           style.SystemCanvas,
		"canvastext":       style.SystemCanvasText,
		"field":            style.SystemField,
		"fieldtext":        style.SystemFieldText,
		"buttonface":       style.SystemButtonFace,
		"buttontext":       style.SystemButtonText,
		"buttonborder":     style.SystemButtonBorder,
		"linktext":         style.SystemLinkText,
		"visitedtext":      style.SystemVisitedText,
		"activetext":       style.SystemActiveText,
		"graytext":         style.SystemGrayText,
		"highlight":        style.SystemHighlight,
		"highlighttext":    style.SystemHighlightText,
		"mark":             style.SystemMark,
		"marktext":         style.SystemMarkText,
		"selecteditem":     style.SystemSelectedItem,
		"selecteditemtext": style.SystemSelectedItemText,
		"accentcolor":      style.SystemAccentColor,
		"accentcolortext":  style.SystemAccentColorText,
	}
}

// systemColourDeclarations are the system colours written in Go, by the text of
// each: each one as a text's colour, and some as the other colours.
func systemColourDeclarations() map[string]style.Declaration {
	declarations := map[string]style.Declaration{
		"background-color: field":      style.BackgroundColor(style.SystemField),
		"background-color: buttonface": style.BackgroundColor(style.SystemButtonFace),
		"accent-color: accentcolor":    style.AccentColor(style.SystemAccentColor),
		"caret-color: canvastext":      style.CaretColor(style.SystemCanvasText),
		"border-top-color: graytext":   style.BorderTopColor(style.SystemGrayText),
	}
	for name, colour := range systemColours() {
		declarations["color: "+name] = style.Color(colour)
	}

	return declarations
}

func TestASystemColourWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, systemColourDeclarations())
}

// A system colour from Go is resolved in the scheme of the element it is declared
// on, as its text is: a page in the dark scheme has light text in its fields.
func TestASystemColourInGoIsResolvedInTheSchemeOfItsElement(t *testing.T) {
	t.Parallel()

	for name, colour := range systemColours() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			inText, warns := css.Parse("item", "p { color-scheme: dark; color: "+name+"; }")
			require.Empty(t, warns)
			dark, warns := cascade.SheetOf("item", style.Rule(selector.Tag("p"),
				style.ColorScheme(style.ColorSchemeDark),
				style.Color(colour),
			))
			require.Empty(t, warns)
			light, _ := cascade.SheetOf("item", style.Rule(selector.Tag("p"), style.Color(colour)))

			assert.Equal(t, computedUnder(inText, "color"), computedUnder(dark, "color"))
			if name == "canvas" || name == "fieldtext" {
				assert.NotEqual(t, computedUnder(light, "color"), computedUnder(dark, "color"))
			}
		})
	}
}
