package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// gradientDeclarations are pictures that go from colour to colour, by the text of each.
func gradientDeclarations() map[string]style.Declaration {
	red, blue := style.RGB(255, 0, 0), style.RGB(0, 0, 255)
	half := style.RGBA(0, 0, 0, 0.5)
	dot, quarter := style.Px(1), style.Percent(25)
	across := style.Along(style.Deg(90))
	aslant := style.Along(style.Deg(45))

	lines := style.LinearGradient(style.ToBottom, style.StopAt(red, dot), style.StopAt(style.Transparent, dot))
	checker := style.LinearGradient(aslant, style.StopAt(half, quarter), style.StopAt(style.Transparent, quarter))

	return map[string]style.Declaration{
		"background-image: linear-gradient(rgb(255, 0, 0), rgb(0, 0, 255))": style.BackgroundImage(
			style.LinearGradient(style.ToBottom, style.Stop(red), style.Stop(blue)),
		),
		"background-image: linear-gradient(rgb(255, 0, 0) 1px, transparent 1px)": style.BackgroundImage(lines),
		"background-image: linear-gradient(90deg, currentcolor -2px, rgb(0, 0, 255) 50%)": style.BackgroundImage(
			style.LinearGradient(across,
				style.StopAt(style.CurrentColor, style.Px(-2)),
				style.StopAt(blue, style.Percent(50)),
			),
		),
		"background-image: linear-gradient(-22.5deg, rgb(255, 0, 0), rgb(0, 0, 255))": style.BackgroundImage(
			style.LinearGradient(style.Along(style.Deg(-22.5)), style.Stop(red), style.Stop(blue)),
		),
		"background-image: linear-gradient(45deg, rgba(0, 0, 0, 0.5) 25%, transparent 25%), " +
			"linear-gradient(rgb(255, 0, 0) 1px, transparent 1px)": style.BackgroundImage(style.Layers(checker, lines)),
		"background-image: radial-gradient(rgb(255, 0, 0) 1px, transparent 1px)": style.BackgroundImage(
			style.RadialGradient(style.Ellipse, style.StopAt(red, dot), style.StopAt(style.Transparent, dot)),
		),
		"border-image-source: linear-gradient(rgb(255, 0, 0), rgb(0, 0, 255))": style.BorderImageSource(
			style.LinearGradient(style.ToBottom, style.Stop(red), style.Stop(blue)),
		),
	}
}

func TestAGradientWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, gradientDeclarations())
}

// refusedGradients are gradients CSS has no value for, by what their text would be.
func refusedGradients() map[string]style.Declaration {
	red := style.RGB(255, 0, 0)
	alone := style.LinearGradient(style.ToBottom, style.Stop(red))
	empty := style.RadialGradient(style.Ellipse)
	layered := style.Layers(style.NoImage, alone)
	unplaced := style.LinearGradient(style.ToBottom, style.StopAt(red, style.Auto), style.Stop(red))

	return map[string]style.Declaration{
		"background-image: linear-gradient(rgb(255, 0, 0))":                      style.BackgroundImage(alone),
		"background-image: radial-gradient()":                                    style.BackgroundImage(empty),
		"background-image: linear-gradient(rgb(255, 0, 0) auto, rgb(255, 0, 0))": style.BackgroundImage(unplaced),
		"border-image-source: linear-gradient(rgb(255, 0, 0))":                   style.BorderImageSource(alone),
		"background-image: none, linear-gradient(rgb(255, 0, 0))":                style.BackgroundImage(layered),
	}
}

func TestASheetDropsFromGoTheGradientsATextDoesNotTake(t *testing.T) {
	t.Parallel()

	for text, declaration := range refusedGradients() {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			assertKeptAsWritten(t, text, declaration)
		})
	}
}

// A colour of a modern space has the whole gradient mixed in Oklab, as in a text.
func TestAGradientWithAModernColourIsMixedAsItsTextIs(t *testing.T) {
	t.Parallel()
	text := "background-image: linear-gradient(oklch(0.7 0.1 200), rgb(255, 0, 0))"
	written, warns := css.ParseInline(text)
	require.Empty(t, warns)
	coloured, warns := css.ParseInline("color: oklch(0.7 0.1 200)")
	require.Empty(t, warns)
	specifiedColour, _ := coloured[0].Specified()
	modern, isColour := specifiedColour.(style.AnyColor)
	require.True(t, isColour)

	declaration := style.BackgroundImage(style.LinearGradient(style.ToBottom,
		style.Stop(modern),
		style.Stop(style.RGB(255, 0, 0)),
	))

	specified, _ := declaration.Specified()
	fromText, _ := written[0].Specified()
	assert.Equal(t, fromText, specified)
}

// A gradient made of a variable is written with it, in each of its places.
func TestAGradientOfAVariableIsWrittenWithIt(t *testing.T) {
	t.Parallel()
	line := style.Custom("gradient-line", style.RGB(1, 2, 3))

	declaration := style.BackgroundImage(style.VarInto(line, func(colour style.AnyColor) []style.Image {
		grid := style.LinearGradient(style.ToBottom,
			style.StopAt(colour, style.Px(1)),
			style.StopAt(style.Transparent, style.Px(1)),
		)

		return style.Layers(grid)
	}))

	said, err := css.RuleText(style.Rule(selector.Any(), declaration))
	require.NoError(t, err)
	assert.Equal(t, "* { background-image: linear-gradient(var(--gradient-line) 1px, transparent 1px); }", said)
}
