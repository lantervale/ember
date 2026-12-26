package ui

import (
	"strconv"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// A cross-fade() whose address the engine's table has forgotten draws no
// picture, and the Document keeps nothing of it; the element's next
// restyle names it again, and it is composed. What a Document composed
// before the forgetting, it keeps. Not parallel: it fills the table.
func TestAForgottenCrossFadeIsComposedAgainAfterARestyle(t *testing.T) {
	sheet := fstest.MapFS{"page.css": {Data: []byte("div { background-image: cross-fade(#ff0000 50%, #0000ff 50%) }")}}
	faded := func() *Document { return usualDocument(sheetFile(sheet, "page.css")) }
	styled := func(d *Document) string {
		box := Div()
		d.Body().Append(box)
		d.Layout(geom.V2(100, 100))

		return dom.Data(box).Style.BackgroundLayer(0).Image.Source
	}
	first := faded()
	address := styled(first)
	require.True(t, computed.IsFadeAddress(address), address)
	require.NotNil(t, first.image(address), "composed")

	for i := range 1024 {
		computed.FadeAddress([]computed.Fade{{Source: "forgetting " + strconv.Itoa(i)}})
	}
	_, held := computed.FadesAt(address)
	require.False(t, held, "forgotten")

	assert.NotNil(t, first.image(address), "what a Document composed, it keeps")
	fresh := faded()
	assert.Nil(t, fresh.image(address), "forgotten: no picture")
	_, kept := fresh.images[address]
	assert.False(t, kept, "nothing kept, so the next restyle is heard")
	assert.Empty(t, fresh.Warnings())

	assert.Equal(t, address, styled(fresh), "the restyle names the same address")
	assert.NotNil(t, fresh.image(address), "composed again")
}
