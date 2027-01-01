package ui_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// The columns of a textarea end on a whole pixel, as the characters of an input do.
func TestTheColumnsOfATextareaEndOnAWholePixel(t *testing.T) {
	t.Parallel()

	for _, cols := range []string{"1", "3", "20", "41"} {
		doc := usual.Document(css.CSS(`textarea { font: 13.3333px Go; padding: 0; border: 0; overflow: hidden; }`))
		area := html.Textarea(ui.Attr("cols", cols))
		doc.Body().Append(area)
		doc.Layout(geom.V2(800, 400))

		width := float64(doc.BorderBox(area).W)
		assert.InDelta(t, math.Round(width), width, 0, "%s columns", cols)
	}
}

// The figures are Chrome 158's on a Mac, asked with its overlay bars and with its classic ones: what a textarea
// is wider and taller than its columns and rows.
func TestATextareaLeavesRoomForTheBarsItsDocumentDraws(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		name    string
		css     string
		classic room
		overlay room
	}{
		{"nothing said", "", room{15, 0}, room{16, 0}},
		{"hidden", "overflow: hidden", room{}, room{}},
		{"clipped", "overflow: clip", room{}, room{}},
		{"both bars", "overflow: scroll", room{15, 15}, room{16, 16}},
		{"the vertical bar", "overflow-y: scroll; overflow-x: hidden", room{15, 0}, room{16, 0}},
		{"the horizontal bar", "overflow-x: scroll; overflow-y: hidden", room{0, 15}, room{0, 16}},
		{"thin", "scrollbar-width: thin", room{11, 0}, room{14, 0}},
		{"thin, both", "scrollbar-width: thin; overflow: scroll", room{11, 11}, room{14, 14}},
		{"none", "scrollbar-width: none", room{}, room{}},
		{"none, both", "scrollbar-width: none; overflow: scroll", room{}, room{}},
		{"coloured", "scrollbar-color: red blue", room{15, 0}, room{16, 0}},
		{"coloured, both", "scrollbar-color: red blue; overflow: scroll", room{15, 15}, room{16, 16}},
		{"a stable gutter", "scrollbar-gutter: stable", room{15, 0}, room{16, 0}},
		{"a gutter on both edges", "scrollbar-gutter: stable both-edges", room{15, 0}, room{16, 0}},
		{"a stable gutter, hidden", "scrollbar-gutter: stable; overflow: hidden", room{}, room{}},
		{"right to left", "direction: rtl", room{15, 0}, room{16, 0}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, c.classic, roomOf(c.css), "classic bars")
			assert.Equal(t, c.overlay, roomOf(c.css, ui.OverlayScrollbars()), "overlay bars")
		})
	}
}

// room is what a textarea is wider and taller than its columns and its rows.
type room struct {
	wide float32
	high float32
}

func roomOf(declared string, opts ...ui.DocumentOption) room {
	sheet := css.CSS(`textarea { display: block; font: 14px Go; padding: 0; border: 0; }`)
	doc := usual.Document(append(opts, sheet)...)

	bare := html.Textarea(css.Style("overflow: hidden"))
	area := html.Textarea(css.Style(declared))
	doc.Body().Append(bare, area)
	doc.Layout(geom.V2(800, 400))

	without := doc.BorderBox(bare)
	with := doc.BorderBox(area)

	return room{
		wide: with.W - without.W,
		high: with.H - without.H,
	}
}

func TestATextareaInAVerticalWritingModeLeavesRoomBelowItsColumns(t *testing.T) {
	t.Parallel()

	sheet := css.CSS(`textarea { display: block; font: 14px Go; padding: 0; border: 0; writing-mode: vertical-rl; }`)
	doc := usual.Document(sheet)

	bare := html.Textarea(css.Style("overflow: hidden"))
	area := html.Textarea()
	doc.Body().Append(bare, area)
	doc.Layout(geom.V2(800, 800))

	assert.InDelta(t, 15, doc.BorderBox(area).H-doc.BorderBox(bare).H, 0)
	assert.InDelta(t, doc.BorderBox(bare).W, doc.BorderBox(area).W, 0)
}
