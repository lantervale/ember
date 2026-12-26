package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// An aspect-ratio sizes the box box-sizing names, and under auto the
// content box whatever box-sizing says: a block with padding keeps its
// ratio inside it, as Chrome 158 lays it out. From WPT's
// block-aspect-ratio-005.
func TestAnAspectRatioSizesTheBoxBoxSizingNames(t *testing.T) {
	cases := []struct {
		style string
		want  geom.Vec2
	}{
		{"aspect-ratio: 1/1", geom.V2(100, 50)},
		{"aspect-ratio: auto 1/1", geom.V2(100, 50)},
		{"aspect-ratio: 1/1; box-sizing: border-box", geom.V2(50, 50)},
		{"aspect-ratio: auto 1/1; box-sizing: border-box", geom.V2(50, 0)},
	}
	doc := usual.Document(ui.BrowserSheets())
	leaves := make([]*ui.Node, len(cases))
	blocks := make([]*ui.Node, len(cases))
	for i, c := range cases {
		leaves[i] = html.Div(css.Style("width: 50px; padding-left: 50px; " + c.style))
		blocks[i] = html.Div(css.Style("width: 50px; padding-left: 50px; "+c.style), html.Div())
		doc.Body().Append(leaves[i], blocks[i])
	}

	doc.Layout(geom.V2(800, 600))

	for i, c := range cases {
		leaf, _ := ui.TransformedBox(doc, leaves[i])
		block, _ := ui.TransformedBox(doc, blocks[i])
		assert.Equal(t, c.want, geom.V2(leaf.W, leaf.H), "empty: %s", c.style)
		assert.Equal(t, c.want, geom.V2(block.W, block.H), "holding a block: %s", c.style)
	}
}

// A ratio's height is a floor for a block whose min-height is auto: its
// content grows it past. From WPT's block-aspect-ratio-050.
func TestContentGrowsABlockPastItsRatio(t *testing.T) {
	doc := usual.Document(ui.BrowserSheets())
	box := html.Div(
		css.Style("width: 100px; aspect-ratio: auto 1/1; box-sizing: border-box; padding-top: 10px; padding-left: 50px"),
		html.Div(css.Style("height: 90px")),
	)
	scroller := html.Div(
		css.Style("width: 100px; aspect-ratio: 1/1; overflow: hidden"),
		html.Div(css.Style("height: 300px")),
	)
	doc.Body().Append(box, scroller)

	doc.Layout(geom.V2(800, 600))

	grown, _ := ui.TransformedBox(doc, box)
	kept, _ := ui.TransformedBox(doc, scroller)
	assert.Equal(t, geom.V2(100, 100), geom.V2(grown.W, grown.H), "grown by its content")
	assert.Equal(t, geom.V2(100, 100), geom.V2(kept.W, kept.H), "a scroll container keeps its ratio")
}
