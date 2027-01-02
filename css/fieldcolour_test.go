package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestAColourFieldReadsAColourOfCSS gives a field each text. The answers are Chrome 158's.
func TestAColourFieldReadsAColourOfCSS(t *testing.T) {
	d := usual.Document()
	field := html.Input(ui.Type("color"))
	d.Body().Append(field)

	for given, want := range map[string]string{
		"red":                            "#ff0000",
		"RED":                            "#ff0000",
		" red ":                          "#000000",
		"#abc":                           "#aabbcc",
		"#ABCDEF":                        "#abcdef",
		"#abcd":                          "#aabbcc",
		"#11223344":                      "#112233",
		"abcdef":                         "#000000",
		"#12345":                         "#000000",
		"rgb(1,2,3)":                     "#010203",
		"rgb(1 2 3 / 50%)":               "#010203",
		"rgba(1,2,3,.5)":                 "#010203",
		"rgb(300,-5,2.6)":                "#ff0003",
		"hsl(120 100% 50%)":              "#00ff00",
		"hwb(0 0% 0%)":                   "#ff0000",
		"transparent":                    "#000000",
		"currentcolor":                   "#000000",
		"rebeccapurple":                  "#663399",
		"lab(50% 40 20)":                 "#b95857",
		"oklch(0.7 0.2 30)":              "#ff614d",
		"color(srgb 1 0.5 0)":            "#ff8000",
		"color(display-p3 1 0 0)":        "#ff0000",
		"color-mix(in srgb, red, blue)":  "#000000",
		"light-dark(red, blue)":          "#000000",
		"Canvas":                         "#ffffff",
		"CanvasText":                     "#000000",
		"LinkText":                       css.SystemHex("linktext"),
		"var(--x)":                       "#000000",
		"inherit":                        "#000000",
		"":                               "#000000",
		"x":                              "#000000",
		"rgb(from red r g b)":            "#000000",
		"rgb(none 5 5)":                  "#000505",
		"red;":                           "#000000",
		"#fff ":                          "#ffffff",
		" red":                           "#000000",
		"red ":                           "#000000",
		"\tred":                          "#000000",
		" #fff":                          "#ffffff",
		"  #ffffff  ":                    "#ffffff",
		" #abc ":                         "#aabbcc",
		" rgb(1,2,3)":                    "#010203",
		"rgb(1,2,3) ":                    "#010203",
		" Canvas":                        "#000000",
		"Canvas ":                        "#000000",
		" lab(50% 40 20) ":               "#b95857",
		"rgb(calc(1) 2 3)":               "#010203",
		"rgb(calc(1 + 1), 2, 3)":         "#020203",
		"red/**/":                        "#000000",
		"/**/red":                        "#000000",
		"rgb(1,2,3)/**/":                 "#010203",
		"color(xyz 0.4 0.2 0.1)":         "#f80053",
		"color(srgb 2 -1 0.5)":           "#ff0080",
		"color(foo 1 1 1)":               "#000000",
		"ButtonFace":                     css.SystemHex("buttonface"),
		"AccentColor":                    "#000000",
		"Highlight":                      css.SystemHex("highlight"),
		"ActiveText":                     css.SystemHex("activetext"),
		"-webkit-link":                   "#000000",
		"Mark":                           "#ffff00",
		"contrast-color(red)":            "#000000",
		"device-cmyk(0 1 0 0)":           "#000000",
		"alpha(from red / 0.5)":          "#000000",
		"rgb(1,2)":                       "#000000",
		"rgb(10% 20% 30%)":               "#1a334d",
		"hsl(120deg, 100%, 25%)":         "#008000",
		"hsla(0.5turn 100% 50% / 1)":     "#00ffff",
		"lch(50% 30 200)":                "#1d8487",
		"oklab(0.5 0.1 0.1)":             "#a14203",
		"rgb(127.5 0.5 1.5)":             "#800102",
		"hsl(33 77% 41%)":                "#b97118",
		"hwb(200 20% 30%)":               "#3388b3",
		"color(rec2020 0.5 0.3 0.2)":     "#a3533d",
		"color(srgb-linear 0.5 0.3 0.2)": "#bc957c",
		"rgb(calc(infinity) 0 0)":        "#ff0000",
		"rgb(sign(1em) 2 3)":             "#000000",
		"none":                           "#000000",
		"initial":                        "#000000",
		"unset":                          "#000000",
		"rebecca purple":                 "#000000",
		"red blue":                       "#000000",
	} {
		d.SetValue(field, given)

		assert.Equal(t, want, d.Value(field), "%q", given)
	}
}
