package css //nolint:testpackage // reads the parser and the test helpers (computedOf, componentsOf)

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/fontfaces"
)

func TestFontPaletteValuesAreReadAndWrittenBack(t *testing.T) {
	sh, warns := Parse("p.css", `
@font-palette-values --blue { font-family: Layered, "Two Words"; base-palette: 2; override-colors: 0 #00f, 3 red; }
@font-palette-values --dark { font-family: Layered; base-palette: dark; }
@font-palette-values nameless { font-family: Layered; }
@font-palette-values --odd { font-family: Layered; override-colors: 1 currentcolor; }
p { font-palette: --blue; }`)
	require.Len(t, sh.FontPaletteValues(), 3)
	blue := sh.FontPaletteValues()[0]
	assert.Equal(t, "--blue", blue.Name)
	assert.True(t, blue.For("layered"))
	assert.True(t, blue.For("Two Words"))
	assert.False(t, blue.For("Other"))
	assert.Equal(t, 2, blue.Base)
	assert.Equal(t, []fontfaces.PaletteOverride{
		{Index: 0, Color: Color{B: 1, A: 1}},
		{Index: 3, Color: Color{R: 1, A: 1}},
	}, blue.Overrides)
	assert.True(t, sh.FontPaletteValues()[1].Dark)
	assert.Empty(t, sh.FontPaletteValues()[2].Overrides, "currentcolor is refused")
	assert.Len(t, warns, 3, "a rule without a --name, and the override")
	want := `@font-palette-values --blue { font-family: "Layered", "Two Words"; base-palette: 2; ` +
		`override-colors: 0 rgb(0, 0, 255), 3 rgb(255, 0, 0); }`
	assert.Contains(t, SheetText(sh), want)
}

func TestFontPaletteIsInheritedAndTakesItsWords(t *testing.T) {
	assert.Equal(t, "dark", computedOf(t, "font-palette: Dark").Font.Palette)
	assert.Equal(t, "--blue", computedOf(t, "font-palette: --blue").Font.Palette)
	assert.Empty(t, computedOf(t, "font-palette: normal").Font.Palette)
	_, warns := Parse("p.css", "p { font-palette: blue; }")
	assert.NotEmpty(t, warns)
}

func TestColourTechsAreReadButSVGs(t *testing.T) {
	for tech, reads := range map[string]bool{"color-COLRv0": true, "color-colrv1": true, "color-sbix": true,
		"color-CBDT": true, "color-SVG": false} {
		assert.Equal(t, reads, fontfaces.Reads(fontfaces.Source{URL: "f.ttf", Tech: []string{tech}}), tech)
		assert.Equal(t, reads, undeclared().supported(componentsOf("font-tech("+tech+")")), tech)
	}
}
