package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
)

// imageValues are the image values the tests of the package draw, each a
// layer or a list of them, every kind of image among them.
//
//nolint:gochecknoglobals // a test corpus
var imageValues = []string{
	"none",
	"url(a.png)",
	`url("b c.png")`,
	"url(ember:logo), none, url(data:image/png;base64,AAAA)",
	"linear-gradient(red, blue)",
	"linear-gradient(to right, red, blue)",
	"linear-gradient(to bottom left, red, blue)",
	"linear-gradient(45deg, red, blue)",
	"linear-gradient(0.25turn, red, blue)",
	"linear-gradient(-90deg, #fff, #000 50%)",
	"LINEAR-GRADIENT(TO RIGHT, RED, BLUE)",
	"linear-gradient(red, #0f0 20px 40%, blue 90%, white)",
	"linear-gradient(#000 0 0)",
	"linear-gradient(red 2em, blue calc(1em + 10%))",
	"linear-gradient(currentcolor, rgb(from currentcolor r g b / 50%))",
	"linear-gradient(in oklch longer hue, red, blue)",
	"linear-gradient(to top in srgb, red 10%, 50%, blue)",
	"linear-gradient(rgb(255 0 0 / 0.5), hsl(120 100% 50%))",
	"linear-gradient(red, lab(50 20 -30), color(display-p3 0 1 0))",
	"linear-gradient(light-dark(red, blue), Canvas)",
	"conic-gradient(red, blue)",
	"conic-gradient(from 90deg, red, blue)",
	"conic-gradient(from 0.5turn at 25% 75%, red 0deg, blue 50%, red 360deg)",
	"conic-gradient(at left top, red, blue)",
	"radial-gradient(red, blue)",
	"radial-gradient(circle, red, blue)",
	"radial-gradient(circle closest-side at 10px 20%, red, blue)",
	"radial-gradient(ellipse farthest-side at right bottom, red 10%, blue 90%)",
	"radial-gradient(20px 30px at center, red, blue)",
	"radial-gradient(closest-corner, red, blue)",
	"cross-fade(red 50%, green)",
	"cross-fade(url(a.png) 30%, white)",
	"cross-fade(red, linear-gradient(red, blue), blue)",
	"cross-fade(currentcolor 30%, color-mix(in srgb, red, blue))",
	"cross-fade(calc(20% + 29%) red, green)",
	"cross-fade(image(red) 50%, image(url(a.png)))",
	"image(red)",
	"image(url(a.png), red)",
	`image("a.png")`,
	"image(ltr url(a.png))",
	"image(rtl url(a.png), rgb(0 0 255 / 50%))",
	"linear-gradient(red, blue), url(a.png), radial-gradient(circle, red, blue)",
	"-webkit-linear-gradient(left, red, blue)",
	"-webkit-radial-gradient(center, circle cover, red, blue)",
}

// imageLayers parses a background-image value into its layers.
func imageLayers(t *testing.T, value string) [][]Component {
	t.Helper()
	decls, _ := ParseInline("background-image: "+value, Browser())
	require.Len(t, decls, 1, value)
	v := items(sourceOf(&decls[0]).value)

	return splitOn(v, func(c Component) bool { return c.Kind == Comma })
}

// A linear gradient written with a 0 as its angle, a number, points up,
// not to the default bottom.
func TestAGradientAngleWrittenAsZeroIsZero(t *testing.T) {
	t.Parallel()

	x := &ctx{c: computed.Blank()}
	s, ok := readImage(imageLayers(t, "linear-gradient(0, red, blue)")[0])
	require.True(t, ok)

	assert.Equal(t, float32(0), x.resolveImage(s).Gradient.Angle)
	assert.Equal(t, float32(180), x.resolveImage(mustImage(t, "linear-gradient(red, blue)")).Gradient.Angle)
}

func mustImage(t *testing.T, value string) specifiedImage {
	t.Helper()
	s, ok := readImage(imageLayers(t, value)[0])
	require.True(t, ok, value)

	return s
}

// A background image read then resolved is the image the one-walk reader
// read on the element, of the value rewritten in the element's scheme as
// applyAs rewrote a coloured longhand's: its address, its gradient, its
// fades, its fallback and its text, on every kind of image, in both
// schemes; the text is written from the tree alone, and has its own table
// (imagetext_internal_test.go).
func TestAnImageReadThenResolvedIsTheImageReadOnTheElement(t *testing.T) {
	t.Parallel()

	for _, dark := range []bool{false, true} {
		for _, value := range imageValues {
			x := &ctx{c: computed.Blank(), em: 10, rem: 16}
			x.c.Color = hex("#123456")
			x.c.Dark = dark
			for _, layer := range imageLayers(t, value) {
				want := oneWalkImage(x, inScheme(layer, dark))
				s, ok := readImage(layer)
				require.True(t, ok, value)
				got := x.resolveImage(s)
				want.Text, got.Text = "", ""
				assert.Equal(t, want, got, value)
			}
		}
	}
}

// background-image and mask-image are described: their layers read once,
// at parse, then placed on each element.
func TestBackgroundAndMaskImagesAreDescribed(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"background-image", "mask-image"} {
		p := bothHalves[name]
		require.NotNil(t, p.read, name)
		d := declaration(t, name+": linear-gradient(red, blue), url(a.png)")
		v := items(sourceOf(&d).value)
		set, placed := &ctx{c: computed.Blank()}, &ctx{c: computed.Blank()}
		p.readAndPlace(set, v)
		s, ok := p.read(v)
		require.True(t, ok, name)
		p.place(placed, s)
		layers, isLayers := s.([]specifiedImage)
		require.True(t, isLayers, name)
		assert.Len(t, layers, 2, name)
		assert.Equal(t, set.c.BackgroundImages, placed.c.BackgroundImages, name)
		assert.Equal(t, set.c.OwnRare().MaskImages, placed.c.OwnRare().MaskImages, name)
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

	for _, dark := range []bool{false, true} {
		x := &ctx{c: computed.Blank()}
		x.c.Dark = dark
		g := x.resolveImage(s).Gradient
		want := hex("red")
		if dark {
			want = hex("blue")
		}
		assert.Equal(t, want, g.Stops[0].Color, "dark=%v: the element's scheme", dark)
	}
}

// oneWalkImage reads and works an image out in one walk on the element, as
// backgroundImage did before the images were described, its cross-fade
// through the typed reader and no text: the oracle of the parity test.
func oneWalkImage(x *ctx, v []Component) computed.Image {
	var img computed.Image
	if len(v) > 0 {
		if _, ok := gradientKind(v[0]); ok {
			img.Gradient = x.gradient(v[0])
		}
		if x != nil && isCrossFade(v[0]) {
			img.Fades = x.resolveFades(readFades(v[0]))
		}
		if x != nil && isImageFunction(v[0]) {
			x.imageOf(v[0], &img)
		}
	}
	if img.Gradient == nil && img.Source == "" {
		img.Source = imageSource(x, v)
	}
	return img
}
