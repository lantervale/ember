package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func computedPalette(t *testing.T, sheet string) string {
	t.Helper()
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "font-palette")

	return value
}

func TestAPaletteMixComputesAsChromeWritesIt(t *testing.T) {
	for _, c := range []struct{ declared, want string }{
		{
			"palette-mix(in oklab, 30% light, dark)",
			"palette-mix(light 30%, dark 70%)",
		},
		{
			"palette-mix(in xyz, light 10%, dark)",
			"palette-mix(in xyz-d65, light 10%, dark 90%)",
		},
		{
			"palette-mix(in hsl shorter hue, light 10%, dark)",
			"palette-mix(in hsl, light 10%, dark 90%)",
		},
		{
			"palette-mix(in hsl longer hue, light 10%, dark)",
			"palette-mix(in hsl longer hue, light 10%, dark 90%)",
		},
		{
			"palette-mix(in srgb, dark calc(50%), light)",
			"palette-mix(in srgb, dark, light)",
		},
		{
			"palette-mix(in srgb, dark 50%, light, --foo)",
			"palette-mix(in srgb, dark 50%, light 25%, --foo 25%)",
		},
		{
			"palette-mix(in srgb, dark 100%)",
			"palette-mix(in srgb, dark)",
		},
		{
			"palette-mix(palette-mix(in srgb, light 30%, normal) 20%, dark)",
			"palette-mix(palette-mix(in srgb, light 30%, normal 70%) 20%, dark 80%)",
		},
	} {
		sheet := "div { font-palette: " + c.declared + " }"

		assert.Equal(t, c.want, computedPalette(t, sheet), c.declared)
	}
}

func TestAPaletteMixRefusesWhatColorMixWould(t *testing.T) {
	for _, declared := range []string{
		"palette-mix(in oklab, dark -10%, light 40%)",
		"palette-mix(in oklab dark 60%, light 40%)",
		"palette-mix(dark 60%, light 40%, in oklab)",
		"palette-mix(in oklch hue, dark 60%, light 40%)",
		"palette-mix(in oklab, dark 60%, , light 40%)",
	} {
		sheet := "div { font-palette: dark; font-palette: " + declared + " }"

		assert.Equal(t, "dark", computedPalette(t, sheet), declared)
	}
}

func TestPalettesMoveThroughAPaletteMix(t *testing.T) {
	sheet := "@keyframes p { from { font-palette: light } to { font-palette: dark } }\n" +
		"div { animation: p 100s linear -30s }"

	assert.Equal(t, "palette-mix(light 70%, dark 30%)", computedPalette(t, sheet))
}
