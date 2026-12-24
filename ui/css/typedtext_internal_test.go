package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/rules"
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

			text := sizeDeclared(value)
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

			text := colourDeclared(value)
			again, ok := read(componentsOf(text)[0])
			again.Modern = value.Modern

			assert.Equal(t, want, text)
			assert.True(t, ok)
			assert.Equal(t, value, again, "the same colour, whatever syntax the text took")
		})
	}
}

func TestAValueThePropertyDoesNotTakeHasNoText(t *testing.T) {
	t.Parallel()
	auto := rules.NewDeclaration(rules.Parts{Name: "padding-top", Specified: specifiedLength{}, Read: true})

	assert.Empty(t, typedValueText(&auto))
}

func TestAValueTheWriterCannotSayHasNoText(t *testing.T) {
	t.Parallel()
	mixed, ok := readColourValue(false)(componentsOf("color-mix(in srgb, currentcolor, red)")[0])
	require.True(t, ok)

	assert.Empty(t, colourDeclared(mixed))
}

func TestAFontFamilyWrittenFromItsValueReadsAsTheSame(t *testing.T) {
	t.Parallel()
	source := `Go, "Go Mono", "serif", serif, "2nd face", "inherit"`
	families := familiesOf(items(componentsOf(source)))

	text := familiesDeclared(families)

	assert.Equal(t, `Go, "Go Mono", "serif", serif, "2nd face", "inherit"`, text)
	assert.Equal(t, families, familiesOf(items(componentsOf(text))))
}

func TestAValueIsWrittenByItsType(t *testing.T) {
	t.Parallel()
	tests := map[string]string{
		"text-shadow: none":    "none",
		"text-shadow: 1px 2em": "1px 2em",
		"box-shadow: red 1px 2px 3px 4px inset, 0 0 currentcolor": "inset 1px 2px 3px 4px rgb(255, 0, 0), 0px 0px",
		"align-items: first baseline":                             "baseline",
		"align-self: safe self-end":                               "safe self-end",
		"justify-self: left":                                      "left",
		"justify-content: space-between":                          "space-between",
		"justify-content: right":                                  "right",
		"align-content: unsafe center":                            "unsafe center",
		"display: none":                                           "none",
		"display: inline-table":                                   "inline-table",
		"display: -webkit-box":                                    "-webkit-box",
		"text-transform: none":                                    "none",
		"text-transform: math-auto":                               "math-auto",
		"text-transform: full-width uppercase":                    "uppercase full-width",
		"color-scheme: normal":                                    "normal",
		"color-scheme: dark light":                                "light dark",
		"color-scheme: only dark":                                 "only dark",
		"font-variant-numeric: normal":                            "normal",
		"font-variant-numeric: tabular-nums":                      "tabular-nums",
		"font-variant-ligatures: none":                            "none",
		"font-size: 0.875em":                                      "0.875em",
		"font-size: 10px":                                         "10px",
		"font-size: 120%":                                         "120%",
		"font-size: calc(1em + 2px)":                              "calc(1em + 2px)",
		"font-size: SMALLER":                                      "smaller",
		"font-size: larger":                                       "larger",
		"font-size: xx-small":                                     "xx-small",
		"font-size: xxx-large":                                    "xxx-large",
		"grid-auto-rows: 112px":                                   "112px",
		"grid-auto-columns: 1fr auto minmax(0, 2fr)":              "1fr auto minmax(0px, 2fr)",
		"grid-auto-rows: fit-content(10%) min-content":            "fit-content(10%) min-content",
		"flex-grow: 2.5":                                          "2.5",
		"flex-shrink: calc(1 + 1)":                                "2",
		"font-weight: bolder":                                     "bolder",
		"font-weight: 650":                                        "650",
		"font-weight: calc(300 + 1)":                              "calc(301)",
		"font-stretch: condensed":                                 "75%",
		"font-stretch: calc(50% + 10%)":                           "calc(60%)",
		"outline-offset: 2px":                                     "2px",
		"text-decoration-thickness: from-font":                    "from-font",
		"border-top-left-radius: 4px 4px":                         "4px",
		"border-top-left-radius: 50% 1em":                         "50% 1em",
		"object-position: center":                                 "50% 50%",
		"object-position: right 10px top":                         "right 10px top 0%",
		"background-size: cover, contain":                         "cover, contain",
		"background-size: auto, 2em 50%":                          "auto auto, 2em 50%",
		"mask-size: 10px":                                         "10px auto",
		"background-repeat: repeat-x":                             "repeat no-repeat",
		"background-repeat: ROUND, space space":                   "round, space",
		"mask-repeat: repeat-y":                                   "no-repeat repeat",
		"letter-spacing: normal":                                  "normal",
		"word-spacing: 0.1em":                                     "0.1em",
		"line-height: normal":                                     "normal",
		"line-height: 1.4":                                        "1.4",
		"line-height: calc(1.2 * 1)":                              "calc(1.2)",
		"line-height: calc(1em + 4px)":                            "calc(1em + 4px)",
		"line-height: 20px":                                       "20px",
		"tab-size: 4":                                             "4",
		"tab-size: 12px":                                          "12px",
		"border-spacing: 2px":                                     "2px",
		"border-spacing: 2px 0.5em":                               "2px 0.5em",
		"z-index: 3":                                              "3",
		"z-index: auto":                                           "auto",
		"visibility: hidden":                                      "hidden",
		"visibility: collapse":                                    "collapse",
		"fit-tolerance: infinite":                                 "infinite",
		"-webkit-text-stroke-width: medium":                       "medium",
	}

	for text, want := range tests {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			decls := sheet(t, "p { "+text+" }").Rules[0].Declarations()
			require.Len(t, decls, 1)

			assert.Equal(t, want, typedValueText(&decls[0]))
		})
	}
}

func TestEveryDisplayIsWrittenAsItsOwnWord(t *testing.T) {
	t.Parallel()

	for name := range displays {
		display, read := readDisplay(word(name))
		require.True(t, read, name)

		assert.Equal(t, name, displayDeclared(display))
	}
}

func TestTheLinesOfATextWrittenFromTheirValueReadAsTheSame(t *testing.T) {
	t.Parallel()
	tests := map[string]string{
		"none":                            "none",
		"underline":                       "underline",
		"line-through":                    "line-through",
		"overline underline":              "underline overline",
		"line-through underline overline": "underline overline line-through",
	}

	for source, want := range tests {
		t.Run(source, func(t *testing.T) {
			t.Parallel()
			lines := decorationLine(componentsOf(source))

			text := languageProps["text-decoration-line"].write(lines)

			assert.Equal(t, want, text)
		})
	}
}
