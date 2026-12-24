package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
)

// A longhand of one image writes its text as its language says: of the
// reading in the element's scheme where the engine's half is schemed, of
// the one written where it is not.
func TestAnImageSourcesTextIsWrittenByItsLanguage(t *testing.T) {
	t.Parallel()
	var got computed.Image
	store := func(_ *computed.Computed, img computed.Image) { got = img }
	resolve := func(_ *ctx, s specifiedImage) computed.Image { return computed.Image{Source: s.Address} }
	writing := func(x *ctx, s specifiedImage) string {
		if x.c.Dark {
			return "dark: " + s.Address
		}

		return "written: " + s.Address
	}
	own := imageLanguage{image: reads(readImage), text: writing}
	x := &ctx{c: computed.Blank()}
	x.c.Dark = true
	tokens := items(componentsOf("url(a.png)"))

	asWritten := sourceImage{resolve: resolve, store: store}.lateProp(own)
	value, ok := asWritten.read(tokens)
	require.True(t, ok)
	asWritten.place(x, value)
	assert.Equal(t, computed.Image{Source: "a.png", Text: "dark: a.png"}, got)
	assert.Equal(t, discrete, asWritten.anim.kind)

	schemed := sourceImage{schemed: true, resolve: resolve, store: store}.lateProp(own)
	value, ok = schemed.read(items(componentsOf("image(light-dark(red, blue))")))
	require.True(t, ok)
	schemed.place(x, value)
	read, isImage := value.(specifiedImage)
	require.True(t, isImage)
	dark := read.Dark
	require.NotNil(t, dark, "read in both schemes")
	assert.Equal(t, "dark: "+dark.Address, got.Text, "the dark reading's")
}

// The border image, mask border and -webkit-mask-box-image longhands are
// the family's rows, each in the table with a reader: what the table places
// from the value read is what the row sets from the tokens.
func TestTheBorderImageLonghandsAreDescribed(t *testing.T) {
	t.Parallel()
	values := map[string]string{
		propBorderImageSource: "linear-gradient(red, blue)",
		propBorderImageSlice:  "10 20% fill",
		propBorderImageWidth:  "1 2px auto 10%",
		propBorderImageOutset: "1 2px",
		propBorderImageRepeat: "round space",
		propMaskBorderSource:  "url(a.png)",
		propMaskBorderSlice:   "30%",
		propMaskBorderWidth:   "auto",
		propMaskBorderOutset:  "3",
		propMaskBorderRepeat:  "stretch",
		propMaskBorderMode:    "luminance",
		propMaskBoxSource:     "url(b.png)",
		propMaskBoxSlice:      "1 2 3 4",
		propMaskBoxWidth:      "2em",
		propMaskBoxOutset:     "1px 2px 3px",
		propMaskBoxRepeat:     "repeat",
	}
	rows := borderImageProps()
	require.Len(t, rows, len(values), "list-style-image aside, the family's longhands")

	for name, text := range values {
		row, inRows := rows[name]
		require.True(t, inRows, name)
		p := props[name]
		require.NotNil(t, p.read, name)
		tokens := items(componentsOf(text))
		set, placed := imageContext(), imageContext()
		row.readAndPlace(set, tokens)
		value, ok := p.read(tokens)
		require.True(t, ok, name)
		p.place(placed, value)
		assert.Equal(t, set.c.OwnRare(), placed.c.OwnRare(), name)
	}
}
