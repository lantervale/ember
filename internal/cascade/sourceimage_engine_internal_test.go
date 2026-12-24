package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// A longhand of one image writes its text by the writer it is given: of the
// reading in the element's scheme where the engine's half is schemed, of the
// one written where it is not.
func TestAnImageSourcesTextIsWrittenByItsWriter(t *testing.T) {
	t.Parallel()
	var got computed.Image
	store := func(_ *computed.Computed, img computed.Image) { got = img }
	resolve := func(_ *ctx, s values.Image) computed.Image { return computed.Image{Source: s.Address} }
	writing := func(x ImageElement, s values.Image) string {
		if x.Dark() {
			return "dark: " + s.Address
		}

		return "written: " + s.Address
	}
	x := &ctx{c: computed.Blank()}
	x.c.Dark = true
	light := values.Image{Kind: values.ImageAddress, Address: "a.png"}
	both := values.Image{Kind: values.ImageAddress, Address: "light.png"}
	both.Dark = &values.Image{Kind: values.ImageAddress, Address: "dark.png"}

	asWritten := sourceImage{resolve: resolve, store: store}.engine(writing)
	asWritten.place(x, light)
	assert.Equal(t, computed.Image{Source: "a.png", Text: "dark: a.png"}, got)
	assert.Equal(t, discrete, asWritten.anim.kind)

	schemed := sourceImage{schemed: true, resolve: resolve, store: store}.engine(writing)
	schemed.place(x, both)
	assert.Equal(t, computed.Image{Source: "dark.png", Text: "dark: dark.png"}, got, "the dark reading's")
}
