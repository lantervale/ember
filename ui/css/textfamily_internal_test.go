package css

import (
	"testing"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAFontStyleKeepsItsAngleUntilTheElement(t *testing.T) {
	t.Parallel()
	x := &ctx{c: computed.Blank(), em: 10}

	_, ok := readFontStyle(nil)
	assert.False(t, ok, "a value of no component reads as nothing")

	for text, want := range map[string]computedFontStyle{
		"normal":         {},
		"Italic":         {italic: true},
		"oblique":        {italic: true, slant: computed.FontSlant{Oblique: true, Angle: 14}},
		"oblique 0deg":   {},
		"oblique -20deg": {italic: true, slant: computed.FontSlant{Oblique: true, Angle: -20, Given: true}},
		"oblique calc(1deg * 10em / 1px)": {
			italic: true,
			slant:  computed.FontSlant{Oblique: true, Angle: 90, Given: true},
		},
	} {
		specified, read := readFontStyle(namesValue(t, "font-style: "+text))
		assert.True(t, read, text)
		assert.Equal(t, want, x.resolveFontStyle(specified), text)
	}
}

func TestASynthesisLonghandSetsItsOwnBitsAlone(t *testing.T) {
	t.Parallel()
	c := computed.Blank()
	x := &ctx{c: c}
	set := func(name, value string) {
		p := bothHalves[name]
		specified, ok := p.read(namesValue(t, name+": "+value))
		require.True(t, ok)
		p.place(x, specified)
	}

	set(propSynthWeight, "none")
	set(propSynthStyle, "oblique-only")
	assert.Equal(t, computed.NoSyntheticBold|computed.ObliqueOnly, c.Font.Synthesis)

	set(propSynthWeight, "auto")
	assert.Equal(t, computed.ObliqueOnly, c.Font.Synthesis)

	child := computed.Blank()
	child.Font.Synthesis = computed.NoSyntheticPosition
	bothHalves[propSynthStyle].inherit(child, c)
	assert.Equal(t, computed.ObliqueOnly|computed.NoSyntheticPosition, child.Font.Synthesis)
}

func TestCurrentcolorLeavesTheGlyphsToColor(t *testing.T) {
	t.Parallel()
	red, green := color.RGB(1, 0, 0), color.RGB(0, 1, 0)
	x := &ctx{c: computed.Blank()}
	x.c.Color = green
	x.c.TextFill = red
	p := bothHalves["-webkit-text-fill-color"]
	place := func(value string) {
		specified, ok := p.read(namesValue(t, "-webkit-text-fill-color: "+value))
		require.True(t, ok)
		p.place(x, specified)
	}

	place("currentcolor")
	assert.False(t, x.c.TextFilled)
	assert.Equal(t, red, x.c.TextFill, "the colour it had stays, unused")

	place("light-dark(currentcolor, red)")
	assert.True(t, x.c.TextFilled, "a function of currentcolor is a colour of its own")
	assert.Equal(t, green, x.c.TextFill)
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
		got, ok := readLineClamp(namesValue(t, "line-clamp: "+text))
		assert.True(t, ok, text)
		assert.Equal(t, want, got, text)
	}
}

func TestAVerticalLengthIsResolvedOnTheElement(t *testing.T) {
	t.Parallel()
	d := describedVerticalAlign()

	raised, ok := readVerticalAlign(namesValue(t, "vertical-align: 2em")[0])
	assert.True(t, ok)
	assert.Equal(t, 2.0, raised.Shift.Em(), "read with nothing of the element")
	middle, _ := readVerticalAlign(namesValue(t, "vertical-align: MIDDLE")[0])

	x := &ctx{c: computed.Blank(), em: 10}
	assert.Equal(t, computedVertical{
		align: computed.AlignLength,
		shift: computed.Length{Kind: computed.Fixed, Px: 20},
	}, d.resolve(x, raised))
	assert.Equal(t, computedVertical{align: computed.AlignMiddle}, d.resolve(x, middle))
}

// What the table's entries read at parse and place on the element is what their
// set gives, and a child inherits it whole.
func TestATextValuePlacedIsTheValueSet(t *testing.T) {
	t.Parallel()
	forms := map[string][]string{
		"font-style":              {"normal", "italic", "oblique", "oblique 20deg"},
		propSynthWeight:           {"auto", "none"},
		propSynthStyle:            {"auto", "none", "oblique-only"},
		propSynthSmallCaps:        {"auto", "none"},
		propSynthPosition:         {"auto", "none"},
		"-webkit-font-smoothing":  {"auto", "none", "antialiased", "subpixel-antialiased"},
		"-webkit-text-fill-color": {"red", "currentcolor", "light-dark(red, blue)", "color-mix(in srgb, currentcolor, red)"},
		"line-clamp":              {"none", "3", "auto", "2 no-ellipsis"},
		"overflow-wrap":           {"normal", "break-word", "anywhere"},
		"text-box-edge":           {"auto", "text", "cap alphabetic"},
		"text-indent":             {"0", "2em", "calc(1em + 10%) hanging", "each-line 3px"},
		"vertical-align":          {"baseline", "super", "10%", "calc(1em + 2px)"},
	}

	for name, values := range forms {
		p := bothHalves[name]
		require.NotNil(t, p.read, "%s is read once, at parse", name)
		for _, value := range values {
			written := namesValue(t, name+": "+value)
			set := &ctx{c: computed.Blank(), em: 10}
			p.readAndPlace(set, written)

			specified, ok := p.read(written)
			require.True(t, ok, "%s: %s", name, value)
			placed := &ctx{c: computed.Blank(), em: 10}
			p.place(placed, specified)
			child := computed.Blank()
			p.inherit(child, placed.c)

			assert.Equal(t, set.c, placed.c, "%s: %s", name, value)
			assert.Equal(t, placed.c, child, "%s: %s", name, value)
		}
	}
}
