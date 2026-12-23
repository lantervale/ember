package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestASizeWrittenFromItsValueReadsAsTheSame writes sizes with nothing but what
// was read of them, as a rule written in Go has them.
func TestASizeWrittenFromItsValueReadsAsTheSame(t *testing.T) {
	t.Parallel()
	tests := map[string]string{
		"auto":                              "auto",
		"none":                              "none",
		"min-content":                       "min-content",
		"max-content":                       "max-content",
		"fit-content":                       "fit-content",
		"stretch":                           "stretch",
		"0":                                 "0px",
		"12px":                              "12px",
		"-1.5em":                            "-1.5em",
		"2rem":                              "2rem",
		"0%":                                "0%",
		"33.3333333%":                       "33.3333333%",
		"50vw":                              "50vw",
		"1in":                               "96px",
		"calc(100% - 20px)":                 "calc(100% - 20px)",
		"calc(0% + 12px)":                   "calc(0% + 12px)",
		"calc(1em + 2px + 3rem)":            "calc(1em + 2px + 3rem)",
		"min(100%, 1234567px)":              "calc(min(100%, 1234567px))",
		"calc(2 * max(10vw, 50%))":          "calc((2 * max(10vw, 50%)))",
		"calc(infinity * 1px)":              "calc(infinity * 1px)",
		"fit-content(50%)":                  "fit-content(50%)",
		"calc-size(auto, size * 2 + 10px)":  "calc-size(auto, size * 2 + 10px)",
		"calc-size(any, 30px)":              "calc-size(any, 30px)",
		"calc-size(max-content, size)":      "calc-size(max-content, size * 1 + 0px)",
		"calc-size(fit-content, size - 5%)": "calc-size(fit-content, size * 1 + -5%)",
	}

	for source, want := range tests {
		t.Run(source, func(t *testing.T) {
			t.Parallel()
			value, ok := readLength(componentsOf(source)[0])
			require.True(t, ok)

			text := sizeText(value)
			again, ok := readLength(componentsOf(text)[0])

			assert.Equal(t, want, text)
			assert.True(t, ok)
			assert.Equal(t, value, again)
		})
	}
}

func TestAColourWrittenFromItsValueReadsAsTheSame(t *testing.T) {
	t.Parallel()
	tests := map[string]string{
		"currentcolor": "currentcolor",
		"auto":         "auto",
		"red":          "rgb(255, 0, 0)",
		"#12345678": "color(srgb 0.07058823529411765 0.20392156862745098 " +
			"0.33725490196078434 / 0.47058823529411764)",
		"rgba(16, 16, 16, 0.3)":      "rgba(16, 16, 16, 0.3)",
		"rgb(none 0 0)":              "color(srgb none 0 0)",
		"hsl(120 50% 25%)":           "hsl(120 50% 25%)",
		"hwb(120 10% none / 0.5)":    "hwb(120 10% none / 0.5)",
		"oklch(0.7123456789 0.1 9)":  "oklch(0.7123456789 0.1 9)",
		"color(display-p3 1 0 0)":    "color(display-p3 1 0 0)",
		"ButtonFace":                 "buttonface",
		"light-dark(#767676, Field)": "light-dark(rgb(118, 118, 118), field)",
		"light-dark(black, light-dark(currentcolor, white))": "light-dark(rgb(0, 0, 0), " +
			"light-dark(currentcolor, rgb(255, 255, 255)))",
	}

	for source, want := range tests {
		t.Run(source, func(t *testing.T) {
			t.Parallel()
			read := readColourValue(true)
			value, ok := read(componentsOf(source)[0])
			require.True(t, ok)

			text := colourValueText(value)
			again, ok := read(componentsOf(text)[0])

			assert.Equal(t, want, text)
			assert.True(t, ok)
			assert.Equal(t, value, again)
		})
	}
}

func TestAValueTheWriterCannotSayHasNoText(t *testing.T) {
	t.Parallel()
	mixed, ok := readColourValue(false)(componentsOf("color-mix(in srgb, currentcolor, red)")[0])
	require.True(t, ok)

	assert.Empty(t, colourValueText(mixed))
}

func TestAFontFamilyWrittenFromItsValueReadsAsTheSame(t *testing.T) {
	t.Parallel()
	source := `Go, "Go Mono", "serif", serif, "2nd face", "inherit"`
	families := familiesOf(items(componentsOf(source)))

	text := familiesText(families)

	assert.Equal(t, `Go, "Go Mono", "serif", serif, "2nd face", "inherit"`, text)
	assert.Equal(t, families, familiesOf(items(componentsOf(text))))
}
