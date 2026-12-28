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

// imageLayers parses a background-image value into its layers.
func imageLayers(t *testing.T, value string) [][]Component {
	t.Helper()
	decls, _ := ParseInline("background-image: "+value, Browser())
	require.Len(t, decls, 1, value)
	v := items(sourceOf(&decls[0]).value())

	return splitOn(v, func(c Component) bool { return c.Kind == Comma })
}

func mustImage(t *testing.T, value string) values.Image {
	t.Helper()
	s, ok := readImage(imageLayers(t, value)[0])
	require.True(t, ok, value)

	return s
}

// inTheMiddle is a gradient's centre where it says none.
func inTheMiddle() computed.BackgroundPosition {
	return computed.BackgroundPosition{X: pct(50), Y: pct(50)}
}

func fromRedToBlue(kind computed.GradientKind) *computed.Gradient {
	return &computed.Gradient{
		Kind: kind,
		At:   inTheMiddle(),
		Stops: []computed.Stop{
			{Color: hex("red")},
			{Color: hex("blue")},
		},
	}
}

func TestEveryKindOfImageIsResolvedOnTheElement(t *testing.T) {
	t.Parallel()
	line := func(angle float32) *computed.Gradient {
		g := fromRedToBlue(computed.LinearGradient)
		g.Angle = angle

		return g
	}
	placed := func(g *computed.Gradient, first, second computed.Length) *computed.Gradient {
		g.Stops[0].At, g.Stops[0].Placed = first, true
		g.Stops[1].At, g.Stops[1].Placed = second, true

		return g
	}
	turned := fromRedToBlue(computed.ConicGradient)
	turned.Angle = 180
	turned.At = computed.BackgroundPosition{X: pct(25), Y: pct(75)}
	circle := fromRedToBlue(computed.RadialGradient)
	circle.Circle = true
	round := fromRedToBlue(computed.RadialGradient)
	round.Circle = true
	round.Size = computed.ClosestSide
	round.At = computed.BackgroundPosition{X: computed.Px(20), Y: pct(20)}
	toTheCorner := placed(fromRedToBlue(computed.RadialGradient), pct(10), pct(90))
	toTheCorner.Size = computed.FarthestSide
	toTheCorner.At = computed.BackgroundPosition{X: pct(100), Y: pct(100)}
	sized := fromRedToBlue(computed.RadialGradient)
	sized.Sized = true
	sized.Radii = [2]computed.Length{computed.Px(20), computed.Px(30)}
	disc := fromRedToBlue(computed.RadialGradient)
	disc.Circle = true
	disc.Sized = true
	disc.Radii = [2]computed.Length{computed.Px(10), computed.Px(10)}
	oval := fromRedToBlue(computed.RadialGradient)
	oval.Sized = true
	oval.Radii = [2]computed.Length{pct(60), computed.Px(10)}
	hinted := line(0)
	hinted.Stops[0].At, hinted.Stops[0].Placed = pct(10), true
	hinted.Stops = []computed.Stop{hinted.Stops[0], {At: pct(50), Placed: true, Hint: true}, hinted.Stops[1]}
	clearBlue := hex("blue")
	clearBlue.A = 0.5
	ofTheElement := line(180)
	ofTheElement.Stops[0].Color = hex("#123456")

	for value, want := range map[string]computed.Image{
		"none":                               {},
		"url(a.png)":                         {Source: "a.png"},
		`url("b c.png")`:                     {Source: "b c.png"},
		"linear-gradient(red, blue)":         {Gradient: line(180)},
		"linear-gradient(0, red, blue)":      {Gradient: line(0)},
		"linear-gradient(red 2em, blue 10%)": {Gradient: placed(line(180), computed.Px(20), pct(10))},
		"linear-gradient(currentcolor, blue)": {
			Gradient: ofTheElement,
		},
		"conic-gradient(red, blue)":                                  {Gradient: fromRedToBlue(computed.ConicGradient)},
		"conic-gradient(from 0.5turn at 25% 75%, red, blue)":         {Gradient: turned},
		"radial-gradient(red, blue)":                                 {Gradient: fromRedToBlue(computed.RadialGradient)},
		"radial-gradient(circle, red, blue)":                         {Gradient: circle},
		"radial-gradient(circle closest-side at 2em 20%, red, blue)": {Gradient: round},
		"image(red)":                               {Gradient: computed.Solid(hex("red"))},
		"image(url(a.png), red)":                   {Source: "a.png", Fallback: computed.Solid(hex("red"))},
		"image(ltr url(a.png))":                    {Source: "a.png"},
		"-webkit-linear-gradient(left, red, blue)": {Gradient: line(90)},
		"-webkit-radial-gradient(center, circle cover, red, blue)":                  {Gradient: circle},
		"radial-gradient(ellipse farthest-side at right bottom, red 10%, blue 90%)": {Gradient: toTheCorner},
		"radial-gradient(20px 30px at center, red, blue)":                           {Gradient: sized},
		"radial-gradient(1em, red, blue)":                                           {Gradient: disc},
		"radial-gradient(ellipse 60% 1em, red, blue)":                               {Gradient: oval},
		// the hint at 50% is kept, for the paint to bend the blend
		"linear-gradient(to top in srgb, red 10%, 50%, blue)": {Gradient: hinted},
		"image(rtl url(a.png), rgb(0 0 255 / 50%))":           {Source: "a.png", Fallback: computed.Solid(clearBlue)},
	} {
		style := resolvedOn(t, cascade.Element{}, "font-size: 10px; color: #123456; background-image: "+value)
		require.Len(t, style.BackgroundImages, 1, value)
		got := style.BackgroundImages[0]
		got.Text = ""

		assert.Equal(t, want, got, value)
	}
}

func TestTheFadesOfAnImageAreResolvedOnTheElement(t *testing.T) {
	t.Parallel()
	coloured := func(c color.Color) computed.Fade { return computed.Fade{Color: c, Colored: true} }
	sharing := func(share float32, fade computed.Fade) computed.Fade {
		fade.Share, fade.Shared = share, true

		return fade
	}
	half := color.SRGBToLinear(0.5)
	purple := color.RGB(half, 0, half)

	for value, want := range map[string][]computed.Fade{
		"cross-fade(calc(20% + 29%) red, green)": {
			sharing(0.49, coloured(hex("red"))),
			coloured(hex("green")),
		},
		"cross-fade(image(red) 50%, image(url(a.png)))": {
			sharing(0.5, coloured(hex("red"))),
			{Source: "a.png"},
		},
		"cross-fade(currentcolor 30%, color-mix(in srgb, red, blue))": {
			sharing(0.3, coloured(hex("#123456"))),
			coloured(purple),
		},
	} {
		style := resolvedOn(t, cascade.Element{}, "color: #123456; background-image: "+value)
		require.Len(t, style.BackgroundImages, 1, value)
		got := style.BackgroundImages[0]

		assert.Equal(t, want, got.Fades, value)
		assert.Equal(t, computed.FadeAddress(want), got.Source, value)
	}
}

func TestTheLayersOfAnImageAreStoredAndInherited(t *testing.T) {
	t.Parallel()

	for property, stored := range map[string]func(*computed.Computed) []computed.Image{
		computed.PropBackgroundImage: func(c *computed.Computed) []computed.Image { return c.BackgroundImages },
		computed.PropMaskImage:       func(c *computed.Computed) []computed.Image { return c.OwnRare().MaskImages },
	} {
		require.NotNil(t, languageProps[property].read, "%s is read once, at parse", property)
		style := resolvedOn(t, cascade.Element{}, property+": url(a.png), none, url(b.png)")

		assert.Equal(t, []computed.Image{
			{Source: "a.png", Text: `url("a.png")`},
			{Text: "none"},
			{Source: "b.png", Text: `url("b.png")`},
		}, stored(style), property)
		assert.Equal(t, stored(style), stored(inheriting(t, style, property)), property)
	}
}

// A value that is no image reads as nothing; the grammar never passes one.
func TestWhatIsNoImageReadsAsNothing(t *testing.T) {
	t.Parallel()

	_, ok := readImage(nil)
	assert.False(t, ok)
	_, ok = readImage([]Component{component(t, "width: 12px")})
	assert.False(t, ok)
}

// An image whose scheme changes its colours is read twice, the dark
// reading beside the light one, and the element takes its scheme's; one
// the scheme changes nothing of is read once.
func TestAnImageIsReadInBothSchemesWhereTheyDiffer(t *testing.T) {
	t.Parallel()

	s, ok := readImage(imageLayers(t, "linear-gradient(light-dark(red, blue), Canvas)")[0])
	require.True(t, ok)
	require.NotNil(t, s.Dark, "light-dark() and Canvas make another image in the dark scheme")
	assert.NotEqual(t, s.Gradient.Stops[0].Colour, s.Dark.Gradient.Stops[0].Colour, "two readings of the first stop")
	assert.Nil(t, s.Dark.Dark, "read in two schemes, no further")

	plain, ok := readImage(imageLayers(t, "linear-gradient(red, blue)")[0])
	require.True(t, ok)
	assert.Nil(t, plain.Dark, "the scheme changes nothing: read once")

	for scheme, want := range map[string]string{"light": "red", "dark": "blue"} {
		style := resolvedOn(t, cascade.Element{},
			"color-scheme: "+scheme+"; background-image: linear-gradient(light-dark(red, blue), Canvas)")

		assert.Equal(t, hex(want), style.BackgroundImages[0].Gradient.Stops[0].Color, "the element's scheme, %s", scheme)
	}
}
