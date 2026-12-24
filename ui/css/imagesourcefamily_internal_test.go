package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
)

// singleImageValues are the values a single-image longhand takes, every
// kind among them.
//
//nolint:gochecknoglobals // a test corpus
var singleImageValues = []string{
	"none",
	"url(a.png)",
	"linear-gradient(red, blue)",
	"radial-gradient(circle at 10px 20%, red, blue 2em)",
	"cross-fade(red 50%, green)",
	"cross-fade(url(a.png) 30%, linear-gradient(red, blue))",
	"image(red)",
	"image(url(a.png), red)",
	`image("a.png")`,
	"linear-gradient(light-dark(red, blue), Canvas)",
	"image(light-dark(red, blue))",
}

// singleImage parses one declaration of name into its components.
func singleImage(t *testing.T, name, value string) []Component {
	t.Helper()
	decls, _ := ParseInline(name+": "+value, Browser())
	require.Len(t, decls, 1, name+": "+value)

	return items(sourceOf(&decls[0]).value)
}

// imageContext is an element with a colour and a sheet's base.
func imageContext() *ctx {
	x := &ctx{c: computed.Blank(), em: 10, rem: 16}
	x.c.Color = hex("#123456")

	return x
}

// border-image-source keeps the image's address, gradient and text, an
// image() of a colour as the address of its composed picture, as the
// one-walk reader did; a declaration set or placed is one.
// border-image-source is a coloured longhand: the token path rewrote its
// value in the element's scheme before it was set, so it reads as
// background-image does, the dark reading beside the light one.
func TestBorderImageSourceIsDescribed(t *testing.T) {
	t.Parallel()

	p := bothHalves[propBorderImageSource]
	require.NotNil(t, p.read)
	for _, dark := range []bool{false, true} {
		for _, value := range singleImageValues {
			v := singleImage(t, "border-image-source", value)
			x := imageContext()
			x.c.Dark = dark
			schemed := inScheme(v, dark)
			s, ok := readImageAsWritten(schemed)
			require.True(t, ok, value)
			want := x.resolveImage(s)
			want.Text = imageTextOf(x, s)
			if isImageFunction(v[0]) {
				want.Source, want.Gradient = x.imageFunctionSource(schemed[0]), nil
			}

			set, placed := imageContext(), imageContext()
			set.c.Dark, placed.c.Dark = dark, dark
			p.readAndPlace(set, v)
			read, ok := p.read(v)
			require.True(t, ok, value)
			p.place(placed, read)

			for _, c := range []*computed.Computed{set.c, placed.c} {
				got := c.BorderImage
				assert.Equal(t, want.Source, got.Source, "dark=%v %s", dark, value)
				assert.Equal(t, want.Gradient, got.Gradient, "dark=%v %s", dark, value)
				assert.Equal(t, want.Text, got.Text, "dark=%v %s", dark, value)
				assert.Zero(t, got.Slice, "the slice is another longhand's")
			}
		}
	}
}

func TestMaskBoxImageSourceIsDescribed(t *testing.T) {
	t.Parallel()

	p := bothHalves[propMaskBoxSource]
	require.NotNil(t, p.read)
	for _, value := range []string{"none", "url(a.png)", `url("dir/b.png")`} {
		v := singleImage(t, propMaskBoxSource, value)
		x := imageContext()
		want := imageSource(x, v)

		set, placed := imageContext(), imageContext()
		p.readAndPlace(set, v)
		read, ok := p.read(v)
		require.True(t, ok, value)
		p.place(placed, read)

		assert.Equal(t, want, set.c.MaskBoxImage.Image.Source, value)
		assert.Equal(t, want, placed.c.MaskBoxImage.Image.Source, value)
	}
}

// mask-border-source keeps the image's address and text, as imageSource
// read them: a cross-fade() by its own address, an image() by its
// picture's or its colour's, and a gradient by its first word, a gap held
// (docs/05-ui/10-missing.md).
func TestMaskBorderSourceIsDescribed(t *testing.T) {
	t.Parallel()

	p := bothHalves[propMaskBorderSource]
	require.NotNil(t, p.read)
	for _, value := range singleImageValues {
		v := singleImage(t, propMaskBorderSource, value)
		x := imageContext()
		set, placed := imageContext(), imageContext()
		p.readAndPlace(set, v)
		read, ok := p.read(v)
		require.True(t, ok, value)
		p.place(placed, read)
		readImage, isImage := read.(specifiedImage)
		require.True(t, isImage, value)
		wantSource, wantText := imageSource(x, v), imageTextOf(x, readImage)

		for _, c := range []*computed.Computed{set.c, placed.c} {
			assert.Equal(t, wantSource, c.MaskBorder.Image.Source, value)
			assert.Equal(t, wantText, c.MaskBorder.Image.Text, value)
		}
	}
	gradient := imageContext()
	p.readAndPlace(gradient, singleImage(t, propMaskBorderSource, "linear-gradient(red, blue)"))
	assert.Equal(t, "red", gradient.c.MaskBorder.Image.Source, "a gradient's first word for an address: a gap")

	schemed := imageContext()
	schemed.c.Dark = true
	v := singleImage(t, propMaskBorderSource, "image(light-dark(red, blue))")
	p.readAndPlace(schemed, v)
	assert.Equal(t, imageSource(schemed, v), schemed.c.MaskBorder.Image.Source,
		"never rewritten in the element's scheme, as the token path left it")
	fades, isFade := computed.FadesAt(schemed.c.MaskBorder.Image.Source)
	require.True(t, isFade, "the composed picture of the one colour")
	require.Len(t, fades, 1)
	assert.Equal(t, hex("#ff0000"), fades[0].Color, "the light side, in a dark scheme")
}

// list-style-image keeps a gradient as the marker's gradient and any other
// image as the marker's address, none as neither.
func TestListStyleImageIsDescribed(t *testing.T) {
	t.Parallel()

	p := bothHalves["list-style-image"]
	require.NotNil(t, p.read)
	for _, value := range singleImageValues {
		v := singleImage(t, "list-style-image", value)
		x := imageContext()
		wantImage, wantGradient := "", (*computed.Gradient)(nil)
		switch {
		case isWord(v[0], kwNone):
		case gradientTerm(v[0]) == nil:
			wantGradient = x.gradient(v[0])
		default:
			wantImage = imageSource(x, v)
		}

		set, placed := imageContext(), imageContext()
		p.readAndPlace(set, v)
		read, ok := p.read(v)
		require.True(t, ok, value)
		p.place(placed, read)

		for _, c := range []*computed.Computed{set.c, placed.c} {
			assert.Equal(t, wantImage, c.ListImage, value)
			assert.Equal(t, wantGradient, c.ListGradient, value)
		}
	}
	child := computed.Blank()
	parent := computed.Blank()
	parent.ListImage = "a.png"
	p.inherit(child, parent)
	assert.Equal(t, "a.png", child.ListImage, "list-style-image is inherited")
}

// The three slice longhands read their numbers and percentages side by
// side, one to four, with fill where it is written, which flips with them.
func TestTheImageSlicesAreDescribed(t *testing.T) {
	t.Parallel()

	pct := func(v float32) computed.ImageSlice { return computed.ImageSlice{V: v, Pct: true} }
	num := func(v float32) computed.ImageSlice { return computed.ImageSlice{V: v} }
	cases := []struct {
		value string
		sides computed.Sides[computed.ImageSlice]
		fill  bool
	}{
		{"30%", computed.Sides[computed.ImageSlice]{Top: pct(30), Right: pct(30), Bottom: pct(30), Left: pct(30)}, false},
		{"10 20%", computed.Sides[computed.ImageSlice]{Top: num(10), Right: pct(20), Bottom: num(10), Left: pct(20)}, false},
		{"1 2 3 fill", computed.Sides[computed.ImageSlice]{Top: num(1), Right: num(2), Bottom: num(3), Left: num(2)}, true},
		{"fill 1 2 3 4", computed.Sides[computed.ImageSlice]{Top: num(1), Right: num(2), Bottom: num(3), Left: num(4)}, true},
	}
	slices := map[string]func(*computed.Computed) *computed.Image{
		propBorderImageSlice: func(c *computed.Computed) *computed.Image { return &c.OwnRare().BorderImage },
		propMaskBorderSlice:  func(c *computed.Computed) *computed.Image { return &c.OwnRare().MaskBorder.Image },
		propMaskBoxSlice:     func(c *computed.Computed) *computed.Image { return &c.OwnRare().MaskBoxImage.Image },
	}
	for name, get := range slices {
		p := bothHalves[name]
		require.NotNil(t, p.read, name)
		for _, c := range cases {
			v := singleImage(t, name, c.value)
			set, placed := imageContext(), imageContext()
			p.readAndPlace(set, v)
			read, ok := p.read(v)
			require.True(t, ok, c.value)
			p.place(placed, read)
			for _, s := range []*computed.Computed{set.c, placed.c} {
				assert.Equal(t, c.sides, get(s).Slice, name+": "+c.value)
				assert.Equal(t, c.fill, get(s).Fill, name+": "+c.value)
			}
		}
		assert.True(t, p.anim.moves(), name)
	}
}
