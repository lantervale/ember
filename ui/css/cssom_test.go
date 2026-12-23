package css_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/css"
)

func longhandsOf(t *testing.T, declaration string) []css.Longhand {
	t.Helper()
	decls, warns := css.ParseInline(declaration, css.Browser())
	require.Empty(t, warns)
	require.Len(t, decls, 1)

	return css.DeclaredLonghands(decls[0])
}

func TestAShorthandsWideKeywordReachesEachLonghandAsWritten(t *testing.T) {
	for _, keyword := range []string{"revert", "revert-layer", "inherit", "Initial"} {
		for _, longhand := range longhandsOf(t, "font-variant: "+keyword) {
			assert.Equal(t, strings.ToLower(keyword), longhand.Value, longhand.Name)
		}
	}
}

func TestASystemFontGivesItsLonghandsNoValue(t *testing.T) {
	for _, longhand := range longhandsOf(t, "font: menu") {
		assert.Equal(t, "", longhand.Value, longhand.Name)
	}
	size := longhandsOf(t, "font: 12px serif")[3]

	assert.Equal(t, css.Longhand{Name: "font-size", Value: "12px"}, size)
}

func TestAShorthandIsWrittenFromItsLonghands(t *testing.T) {
	variant := css.LonghandsOf("font-variant")
	normal := make([]string, len(variant))
	for i := range normal {
		normal[i] = "normal"
	}
	none := append([]string{"none"}, normal[1:]...)
	noneAndCaps := append([]string{"none", "small-caps"}, normal[2:]...)
	caps := append([]string{"normal", "small-caps"}, normal[2:]...)

	assert.Equal(t, "normal", css.ShorthandOf("font-variant", normal))
	assert.Equal(t, "none", css.ShorthandOf("font-variant", none))
	assert.Equal(t, "", css.ShorthandOf("font-variant", noneAndCaps), "none joins no other longhand")
	assert.Equal(t, "small-caps", css.ShorthandOf("font-variant", caps))
	revertOne := append([]string{"revert"}, normal[1:]...)
	revertAll := []string{"revert", "revert", "revert", "revert", "revert", "revert"}
	assert.Equal(t, "", css.ShorthandOf("font-variant", revertOne), "a wide keyword alone")
	assert.Equal(t, "revert", css.ShorthandOf("font-variant", revertAll))
	assert.Equal(t, "2px 1px 1px", css.ShorthandOf("margin", []string{"2px", "1px", "1px", "1px"}))
	assert.Equal(t, "", css.ShorthandOf("margin", []string{"2px"}), "a value short")
	assert.Equal(t, "", css.ShorthandOf("width", []string{"2px"}), "a longhand")
}

func TestADeclarationSetsItsLonghandsAsAScriptReadsThem(t *testing.T) {
	cases := []struct {
		declaration string
		want        []css.Longhand
	}{
		{"width: 10px", []css.Longhand{{Name: "width", Value: "10px"}}},
		{"place-items: normal left", []css.Longhand{
			{Name: "align-items", Value: "normal"},
			{Name: "justify-items", Value: "left"},
		}},
		{"margin: 1px 2px", []css.Longhand{
			{Name: "margin-top", Value: "1px"},
			{Name: "margin-right", Value: "2px"},
			{Name: "margin-bottom", Value: "1px"},
			{Name: "margin-left", Value: "2px"},
		}},
		{"margin-inline: 1px 2px", []css.Longhand{
			{Name: "margin-inline-start", Value: "1px"},
			{Name: "margin-inline-end", Value: "2px"},
		}},
		{"inset-block-start: 3px", []css.Longhand{{Name: "inset-block-start", Value: "3px"}}},
		{"overflow: inherit", []css.Longhand{
			{Name: "overflow-x", Value: "inherit"},
			{Name: "overflow-y", Value: "inherit"},
		}},
		{"--Accent:  { 1 }", []css.Longhand{{Name: "--Accent", Value: "{ 1 }"}}},
		{"margin: var(--M)  1px", []css.Longhand{{Name: "margin", Value: "var(--M)  1px"}}},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, longhandsOf(t, c.declaration), c.declaration)
	}
}

func TestAShorthandNamesItsLonghands(t *testing.T) {
	assert.Equal(t, []string{"align-items", "justify-items"}, css.LonghandsOf("place-items"))
	assert.Equal(t, []string{"padding-block-start", "padding-block-end"}, css.LonghandsOf("padding-block"))
	assert.Nil(t, css.LonghandsOf("width"))
	assert.Nil(t, css.LonghandsOf("no-such-property"))
}

func TestASpecifiedValueIsSerializedWithItsSpacesNormalized(t *testing.T) {
	cases := map[string]string{
		"color:  rgb( 0 ,0,255 )":             "rgb(0, 0, 255)",
		"width: calc( 1px  +  2% )":           "calc(2% + 1px)",
		"font-family: Arial ,\"Times New\"":   `Arial, "Times New"`,
		"grid-template-columns: [a]  1fr [b]": "[a] 1fr [b]",
	}
	for declaration, want := range cases {
		longhands := longhandsOf(t, declaration)
		require.Len(t, longhands, 1, declaration)
		assert.Equal(t, want, longhands[0].Value, declaration)
	}
}

func TestADeclarationIsSerializedAsTheCSSOMReadsIt(t *testing.T) {
	cases := map[string]string{
		"place-items:  Normal   LEFT": "normal left",
		"margin-inline: 0":            "0px",
		"color: var(--Main,  RED)":    "var(--Main,  RED)",
		"--Main:  Red ":               "Red",
	}
	for declaration, want := range cases {
		decls, warns := css.ParseInline(declaration, css.Browser())
		require.Empty(t, warns, declaration)
		require.Len(t, decls, 1, declaration)
		assert.Equal(t, want, css.SpecifiedOf(decls[0]), declaration)
	}
}

func TestASpecifiedColourOfAnotherSpaceIsWrittenInIt(t *testing.T) {
	cases := map[string]string{
		"color: color(srgb 20% 0 50%/50%)":            "color(srgb 0.2 0 0.5 / 0.5)",
		"color: color(srgb 0 0 0 / 110%)":             "color(srgb 0 0 0)",
		"color: color(xyz 0.1 0.2 0.3)":               "color(xyz-d65 0.1 0.2 0.3)",
		"color: LAB(400 0 10 / 1)":                    "lab(100 0 10)",
		"color: oklch(none 0.2 -20deg)":               "oklch(none 0.2 340)",
		"background-color: lch(10 20 1.28rad)":        "lch(10 20 73.3386)",
		"color: lab(from red l a b)":                  "lab(from red l a b)",
		"border-color: color(srgb 1 0 0) lab(50 0 0)": "color(srgb 1 0 0) lab(50 0 0)",
	}
	for declaration, want := range cases {
		decls, warns := css.ParseInline(declaration, css.Browser())
		require.Empty(t, warns, declaration)
		require.Len(t, decls, 1, declaration)

		got := css.SpecifiedOf(decls[0])

		assert.Equal(t, want, got, declaration)
	}
}

func TestASpecifiedColourKeepsEachMathChannelSimplified(t *testing.T) {
	cases := []struct{ colour, want string }{
		{
			colour: "lab(calc(50 * 3) calc(0.5 - 1) calc(1.5) / calc(-0.5 + 1))",
			want:   "lab(calc(150) calc(-0.5) calc(1.5) / calc(0.5))",
		},
		{
			colour: "lab(calc(NaN) 0 0)",
			want:   "lab(calc(NaN) 0 0)",
		},
		{
			colour: "lab(calc(50%) 50% 0.5)",
			want:   "lab(calc(50%) 62.5 0.5)",
		},
		{
			colour: "lch(calc(-50 * 3) calc(0.5 + 1) calc(-20deg * 2) / calc(-0.5 * 2))",
			want:   "lch(calc(-150) calc(1.5) calc(-40deg) / calc(-1))",
		},
		{
			colour: "color(srgb calc(50% * 3) 0 calc(infinity))",
			want:   "color(srgb calc(150%) 0 calc(infinity))",
		},
		{
			colour: "oklab(0.5 calc(-infinity) 0)",
			want:   "oklab(0.5 calc(-infinity) 0)",
		},
		{
			colour: "oklch(200 calc(0.1) 30)",
			want:   "oklch(1 calc(0.1) 30)",
		},
	}
	for _, c := range cases {
		declaration := "color: " + c.colour
		decls, warns := css.ParseInline(declaration, css.Browser())
		require.Empty(t, warns, declaration)
		require.Len(t, decls, 1, declaration)

		got := css.SpecifiedOf(decls[0])

		assert.Equal(t, c.want, got, declaration)
	}
}

func TestNaNKeepsItsCaseInASpecifiedValue(t *testing.T) {
	cases := map[string]string{
		"opacity: calc(nan)":          "calc(NaN)",
		"opacity: calc(NAN)":          "calc(NaN)",
		"width: calc(1px * InFiNiTy)": "calc(infinity * 1px)",
	}
	for declaration, want := range cases {
		longhands := longhandsOf(t, declaration)
		require.Len(t, longhands, 1, declaration)
		assert.Equal(t, want, longhands[0].Value, declaration)
	}
}

func TestAValueWithAVariableKeepsItsWhitespaceAsWritten(t *testing.T) {
	cases := map[string]string{
		"color:   var(--a,   fallback   )  ": "var(--a,   fallback   )",
		"width: calc( var(--w)  +  1px )":    "calc( var(--w)  +  1px )",
		"--x:  a \t  b ":                     "a \t  b",
	}
	for declaration, want := range cases {
		decls, warns := css.ParseInline(declaration, css.Browser())
		require.Empty(t, warns, declaration)
		require.Len(t, decls, 1, declaration)
		assert.Equal(t, want, css.SpecifiedOf(decls[0]), declaration)
	}
}

func TestASpecifiedColourMixPutsEachPercentageAfterItsColour(t *testing.T) {
	cases := []struct{ mix, want string }{
		{"color-mix(in srgb, 70% red, 50% blue)", "color-mix(in srgb, red 70%, blue 50%)"},
		{"color-mix(in hsl, red 50%, blue)", "color-mix(in hsl, red, blue)"},
		{"color-mix(in hsl, red, 50% blue)", "color-mix(in hsl, red, blue)"},
		{"color-mix(in hsl, 25% red, blue)", "color-mix(in hsl, red 25%, blue 75%)"},
		{"color-mix(in hsl, red, blue 25%)", "color-mix(in hsl, red 75%, blue 25%)"},
		{"color-mix(in hsl, red 0%, blue)", "color-mix(in hsl, red 0%, blue 100%)"},
		{"color-mix(in srgb, red 50%, blue 50%)", "color-mix(in srgb, red, blue)"},
		{"color-mix(in srgb, red, blue, 20% lime)", "color-mix(in srgb, red, blue, lime 20%)"},
	}
	for _, c := range cases {
		declaration := "color: " + c.mix
		decls, warns := css.ParseInline(declaration, css.Browser())
		require.Empty(t, warns, declaration)
		require.Len(t, decls, 1, declaration)

		got := css.SpecifiedOf(decls[0])

		assert.Equal(t, c.want, got, declaration)
	}
}
