package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/styletext"
	"github.com/lantervale/ember/ui/css"
)

// testStyleText is the language plugged into ui's own tests, until the cut
// makes ember/css do it for them: the readers of ui/css.
type testStyleText struct{}

//nolint:gochecknoinits // plugs the language in for the test binary, as css does for a program
func init() {
	styletext.Plug(testStyleText{})
}

func (testStyleText) SlotWidth(sizes string, m conditions.Media, auto float32) float32 {
	return css.ParseSizes(sizes).Width(m, auto)
}

func (testStyleText) MediaHolds(media string, m conditions.Media) bool {
	return css.ParseMediaQueries(media).Hold(m)
}

// Without the language an img's sizes and a source's media are ignored, as
// HTML without CSS: the slot is the viewport's width and every source's
// media holds. Not parallel: it takes the language out and puts it back.
func TestWithoutTheLanguageSizesAndMediaAreIgnored(t *testing.T) {
	plugged := styletext.Current()
	t.Cleanup(func() { styletext.Plug(plugged) })

	build := func() (*Node, *Node) {
		img := Img(Attr("srcset", "p100.png 100w, p200.png 200w, p400.png 400w"),
			Attr("sizes", "(max-width: 500px) 100px, 50vw"))
		sourced := Img(Attr("src", "p100.png"))
		pic := Picture(Source(Attr("srcset", "p400.png"), Attr("media", "(max-width: 10px)")), sourced)
		d := NewDocument(Images(sized(t, 100, 200, 400)))
		d.Body().Append(img, pic)
		d.Layout(geom.V2(400, 300))

		return img, sourced
	}

	img, sourced := build()
	src, _ := shownAs(t, img)
	assert.Equal(t, "p100.png", src, "with the language: the slot sizes gives, 100px")
	src, _ = shownAs(t, sourced)
	assert.Equal(t, "p100.png", src, "with the language: the source's media does not hold")

	styletext.Plug(nil)
	img, sourced = build()
	src, _ = shownAs(t, img)
	assert.Equal(t, "p400.png", src, "without: the slot is the viewport, 400px")
	src, _ = shownAs(t, sourced)
	assert.Equal(t, "p400.png", src, "without: the source's media holds")
}
