package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

func TestAFontStyleKeepsItsAngleUntilTheElement(t *testing.T) {
	t.Parallel()
	_, ok := readFontStyle(nil)
	assert.False(t, ok, "a value of no component reads as nothing")

	for text, want := range map[string]computed.Font{
		"normal":         {},
		"Italic":         {Italic: true},
		"oblique":        {Italic: true, Slant: computed.FontSlant{Oblique: true, Angle: 14}},
		"oblique 0deg":   {},
		"oblique -20deg": {Italic: true, Slant: computed.FontSlant{Oblique: true, Angle: -20, Given: true}},
		"oblique calc(1deg * 10em / 1px)": {
			Italic: true,
			Slant:  computed.FontSlant{Oblique: true, Angle: 90, Given: true},
		},
	} {
		style := resolvedOn(t, cascade.Element{}, "font-size: 10px; font-style: "+text)
		child := inheriting(t, style, "font-style")

		for _, font := range []computed.Font{style.Font, child.Font} {
			assert.Equal(t, want.Italic, font.Italic, text)
			assert.Equal(t, want.Slant, font.Slant, text)
		}
	}
}

func TestASynthesisLonghandSetsItsOwnBitsAlone(t *testing.T) {
	t.Parallel()
	parent := resolvedOn(t, cascade.Element{}, "font-synthesis-weight: none; font-synthesis-style: oblique-only")
	assert.Equal(t, computed.NoSyntheticBold|computed.ObliqueOnly, parent.Font.Synthesis)

	bold := resolvedOn(t, cascade.Element{Parent: parent}, "font-synthesis-weight: auto")
	assert.Equal(t, computed.ObliqueOnly, bold.Font.Synthesis)

	capitals := resolvedOn(t, cascade.Element{Parent: parent}, "font-synthesis-small-caps: none")
	assert.Equal(t, parent.Font.Synthesis|computed.NoSyntheticSmallCaps, capitals.Font.Synthesis)

	raised := resolvedOn(t, cascade.Element{Parent: parent},
		"font-synthesis-position: none; font-synthesis-style: auto; font-synthesis-weight: inherit")
	assert.Equal(t, computed.NoSyntheticBold|computed.NoSyntheticPosition, raised.Font.Synthesis)
}

func TestCurrentcolorLeavesTheGlyphsToColor(t *testing.T) {
	t.Parallel()
	red, green := color.RGB(1, 0, 0), color.RGB(0, 1, 0)
	parent := resolvedOn(t, cascade.Element{}, "-webkit-text-fill-color: red")
	assert.True(t, parent.TextFilled)
	assert.Equal(t, red, parent.TextFill)
	assert.True(t, inheriting(t, parent, "-webkit-text-fill-color").TextFilled)

	own := resolvedOn(t, cascade.Element{Parent: parent}, "-webkit-text-fill-color: currentcolor")
	assert.False(t, own.TextFilled)
	assert.Equal(t, red, own.TextFill, "the colour it had stays, unused")

	unset := resolvedOn(t, cascade.Element{Parent: parent}, "-webkit-text-fill-color: initial")
	assert.False(t, unset.TextFilled, "its initial value is currentcolor")

	mixed := resolvedOn(t, cascade.Element{Parent: parent},
		"color: #0f0; -webkit-text-fill-color: light-dark(currentcolor, red)")
	assert.True(t, mixed.TextFilled, "a function of currentcolor is a colour of its own")
	assert.Equal(t, green, mixed.TextFill)
}

func TestALineClampIsItsLinesAndTheWordsBesideThem(t *testing.T) {
	t.Parallel()

	for text, want := range map[string]values.LineClamp{
		"none":                {},
		"3":                   {Lines: 3},
		"auto":                {Auto: true},
		"2 no-ellipsis":       {Lines: 2, NoEllipsis: true},
		"auto -webkit-legacy": {Auto: true, Legacy: true},
	} {
		style := resolvedOn(t, cascade.Element{}, "line-clamp: "+text)

		for _, c := range []*computed.Computed{style, inheriting(t, style, "line-clamp")} {
			assert.Equal(t, want.Lines, c.LineClamp, text)
			assert.Equal(t, want.NoEllipsis, c.NoEllipsis, text)
			assert.Equal(t, want.Auto, c.ClampAuto, text)
			assert.Equal(t, want.Legacy, c.ClampLegacy, text)
		}
	}
}

func TestAVerticalLengthIsResolvedOnTheElement(t *testing.T) {
	t.Parallel()
	raised, ok := readVerticalAlign(namesValue(t, "vertical-align: 2em")[0])
	assert.True(t, ok)
	assert.InDelta(t, 2, raised.Shift.Em(), 0, "read with nothing of the element")

	type vertical struct {
		align computed.VerticalAlign
		shift computed.Length
	}
	for text, want := range map[string]vertical{
		"baseline":        {align: computed.AlignBaselineText},
		"MIDDLE":          {align: computed.AlignMiddle},
		"2em":             {align: computed.AlignLength, shift: computed.Px(20)},
		"calc(1em + 2px)": {align: computed.AlignLength, shift: computed.Px(12)},
	} {
		style := resolvedOn(t, cascade.Element{}, "font-size: 10px; vertical-align: "+text)

		for _, c := range []*computed.Computed{style, inheriting(t, style, "vertical-align")} {
			assert.Equal(t, want.align, c.VerticalAlign, text)
			assert.Equal(t, want.shift, c.VerticalShift, text)
		}
	}
}

func TestAnIndentIsItsLengthAndTheWordsBesideIt(t *testing.T) {
	t.Parallel()

	type indent struct {
		length            computed.Length
		hanging, eachLine bool
	}
	for text, want := range map[string]indent{
		"0":                     {length: computed.Px(0)},
		"2em":                   {length: computed.Px(20)},
		"calc(1em * 2) hanging": {length: computed.Px(20), hanging: true},
		"each-line 3px":         {length: computed.Px(3), eachLine: true},
		"each-line 1em hanging": {length: computed.Px(10), hanging: true, eachLine: true},
	} {
		style := resolvedOn(t, cascade.Element{}, "font-size: 10px; text-indent: "+text)

		for _, c := range []*computed.Computed{style, inheriting(t, style, "text-indent")} {
			assert.Equal(t, want.length, c.TextIndent, text)
			assert.Equal(t, want.hanging, c.IndentHanging, text)
			assert.Equal(t, want.eachLine, c.IndentEachLine, text)
		}
	}
}

func TestSmoothingWrappingAndTheTextBoxAreStoredAndInheritedWhole(t *testing.T) {
	t.Parallel()
	type kept struct {
		pixel, exact, subpixel bool
		word, anywhere         bool
		edge                   computed.TextBoxEdge
	}
	keptOf := func(c *computed.Computed) kept {
		return kept{
			pixel:    c.PixelText,
			exact:    c.ExactText,
			subpixel: c.SubpixelText,
			word:     c.BreakWord,
			anywhere: c.BreakAnywhere,
			edge:     c.TextBoxEdge,
		}
	}

	for property, forms := range map[string]map[string]kept{
		"-webkit-font-smoothing": {
			"auto":                 {},
			"none":                 {pixel: true},
			"antialiased":          {exact: true},
			"subpixel-antialiased": {subpixel: true},
		},
		"overflow-wrap": {
			"normal":     {},
			"break-word": {word: true},
			"anywhere":   {word: true, anywhere: true},
		},
		"text-box-edge": {
			"auto": {},
			"text": {edge: computed.TextBoxEdge{Named: true}},
			"cap alphabetic": {edge: computed.TextBoxEdge{
				Over:  computed.EdgeCap,
				Under: computed.EdgeAlphabetic,
				Named: true,
			}},
		},
	} {
		for value, want := range forms {
			style := resolvedOn(t, cascade.Element{}, property+": "+value)

			assert.Equal(t, want, keptOf(style), "%s: %s", property, value)
			assert.Equal(t, want, keptOf(inheriting(t, style, property)), "%s: %s, inherited", property, value)
		}
	}
}

func TestTheTextLonghandsAreReadOnceAtParse(t *testing.T) {
	t.Parallel()

	for _, name := range []string{
		"font-style", computed.PropSynthWeight, computed.PropSynthStyle, computed.PropSynthSmallCaps,
		computed.PropSynthPosition,
		"-webkit-font-smoothing", "-webkit-text-fill-color", "line-clamp", "overflow-wrap", "text-box-edge",
		"text-indent", "vertical-align",
	} {
		require.NotNil(t, languageProps[name].read, name)
	}
}
