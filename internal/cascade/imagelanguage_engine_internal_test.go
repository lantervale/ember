package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// The engine works an image out with no text of its own: the text is the
// writer's it is given, stored beside each layer.
func TestAnImageLayersTextIsWrittenByItsWriter(t *testing.T) {
	t.Parallel()
	x := &ctx{c: computed.Blank()}
	a := values.Image{Kind: values.ImageAddress, Address: "a.png"}
	b := values.Image{Kind: values.ImageAddress, Address: "b.png"}

	assert.Empty(t, x.resolveImage(a).Text, "the engine alone")

	get := func(c *computed.Computed) *[]computed.Image { return &c.BackgroundImages }
	own := func(_ ImageElement, s values.Image) string { return "written: " + s.Address }
	imageLayersProp(get, own).place(x, []values.Image{a, b})

	require.Len(t, x.c.BackgroundImages, 2)
	assert.Equal(t, "written: a.png", x.c.BackgroundImages[0].Text)
	assert.Equal(t, "written: b.png", x.c.BackgroundImages[1].Text)
}

// On a dark element a layer's text is the dark reading's, chosen by the
// engine before the writer sees it.
func TestAnImageLayersTextOnADarkElementIsTheDarkReadings(t *testing.T) {
	t.Parallel()
	x := &ctx{c: computed.Blank()}
	x.c.Dark = true
	light := values.Image{Kind: values.ImageAddress, Address: "light.png"}
	light.Dark = &values.Image{Kind: values.ImageAddress, Address: "dark.png"}

	get := func(c *computed.Computed) *[]computed.Image { return &c.BackgroundImages }
	own := func(_ ImageElement, s values.Image) string { return "written: " + s.Address }
	imageLayersProp(get, own).place(x, []values.Image{light})

	require.Len(t, x.c.BackgroundImages, 1)
	assert.Equal(t, "dark.png", x.c.BackgroundImages[0].Source)
	assert.Equal(t, "written: dark.png", x.c.BackgroundImages[0].Text)
}
