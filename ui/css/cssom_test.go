package css_test

import (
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

	return decls[0].Longhands()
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
		{"margin: var(--M)  1px", []css.Longhand{{Name: "margin", Value: "var(--M) 1px"}}},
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
		"width: calc( 1px  +  2% )":           "calc(1px + 2%)",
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
		"color: var(--Main,  RED)":    "var(--Main, RED)",
		"--Main:  Red ":               "Red",
	}
	for declaration, want := range cases {
		decls, warns := css.ParseInline(declaration, css.Browser())
		require.Empty(t, warns, declaration)
		require.Len(t, decls, 1, declaration)
		assert.Equal(t, want, decls[0].Specified(), declaration)
	}
}
