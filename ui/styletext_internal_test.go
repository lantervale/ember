package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/styletext"
)

// Without the language an img's sizes and a source's media are ignored, as
// HTML without CSS: the slot is the viewport's width and every source's
// media holds. The language is the one css plugs in at its init, which
// the test binary has as ui's external tests import css. Not parallel:
// it takes the language out and puts it back.
func TestWithoutTheLanguageSizesAndMediaAreIgnored(t *testing.T) {
	plugged := styletext.Current()
	t.Cleanup(func() { styletext.Plug(plugged) })

	build := func() (*Node, *Node) {
		img := Img(Attr("srcset", "p100.png 100w, p200.png 200w, p400.png 400w"),
			Attr("sizes", "(max-width: 500px) 100px, 50vw"))
		sourced := Img(Attr("src", "p100.png"))
		pic := Picture(Source(Attr("srcset", "p400.png"), Attr("media", "(max-width: 10px)")), sourced)
		d := usualDocument(Images(sized(t, 100, 200, 400)))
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

// Without the language a copy writes no style attribute, and no empty
// span round a text beside the highest node. Not parallel: it takes the
// language out and puts it back.
func TestWithoutTheLanguageACopyWritesNoStyle(t *testing.T) {
	plugged := styletext.Current()
	t.Cleanup(func() { styletext.Plug(plugged) })

	copied := func() string {
		hot := Span(Class("hot"), Text("hot"))
		p := P(Text("plain "), hot, Text(" end"))
		d := usualDocument(sheetText("body { user-select: text } .hot { color: red }"))
		d.Body().Append(p)
		d.Layout(geom.V2(400, 300))
		d.Select(Position{Node: p.Children()[0], Offset: 2}, Position{Node: hot.Children()[0], Offset: 2})

		return d.SelectionHTML()
	}

	assert.Contains(t, copied(), `<span style="`, "with the language: the paragraph's text styles round its own text")

	styletext.Plug(nil)
	got := copied()
	assert.Equal(t, `ain <span class="hot">ho</span>`, got, "without: no style attribute, no span round the text")
}
