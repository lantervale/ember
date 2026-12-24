package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// The engine works an image out with no text of its own: the text is the
// language's, written as its half says and stored beside the image.
func TestAnImageLayersTextIsWrittenByItsLanguage(t *testing.T) {
	t.Parallel()
	s := mustImage(t, "linear-gradient(light-dark(red, blue), Canvas)")
	x := &ctx{c: computed.Blank()}
	x.c.Dark = true

	assert.Empty(t, x.resolveImage(s).Text, "the engine alone")

	get := func(c *computed.Computed) *[]computed.Image { return &c.BackgroundImages }
	own := func(_ imageElement, s values.Image) string { return "written: " + s.Address }
	images := layersOf(readImage).language().prop()
	p := met(imageLayersProp(get, own), images)
	value, ok := p.read(items(componentsOf("url(a.png), url(b.png)")))
	require.True(t, ok)
	p.place(x, value)
	require.Len(t, x.c.BackgroundImages, 2)
	assert.Equal(t, "written: a.png", x.c.BackgroundImages[0].Text)
	assert.Equal(t, "written: b.png", x.c.BackgroundImages[1].Text)

	p = met(imageLayersProp(get, imageTextOf), images)
	value, ok = p.read(items(componentsOf("linear-gradient(light-dark(red, blue), Canvas)")))
	require.True(t, ok)
	p.place(x, value)
	require.Len(t, x.c.BackgroundImages, 1)
	assert.Equal(t, imageTextOf(x, x.schemed(s)), x.c.BackgroundImages[0].Text, "the dark reading's text")
}
