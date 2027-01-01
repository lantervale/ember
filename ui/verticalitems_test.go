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

// A vertical item of a grid or a flex column is as long as all its words where its container
// has no height, past the window's, and shares the room of one that has: its words wrap there,
// down to the longest.
func TestVerticalItemsShareTheRoomOfTheirContainer(t *testing.T) {
	t.Parallel()

	const grid, column = "display: grid", "display: flex; flex-direction: column"
	for _, c := range []struct {
		container, bound, item string
		height                 float32
	}{
		{container: grid, height: 130},
		{container: grid, bound: "height: 100px", height: 100},
		{container: grid, bound: "max-height: 100px", height: 100},
		{container: column, height: 130},
		{container: column, item: "height: fit-content", height: 120},
		{container: column, bound: "height: 100px", height: 100},
		{container: column, bound: "height: 50px", height: 70},
		{container: column, bound: "height: 100px", item: "flex-shrink: 0", height: 130},
		{container: column, bound: "height: 100px", item: "height: max-content", height: 100},
		{container: column, item: "max-height: 75%", height: 90},
		{container: "display: block", item: "max-height: 75%", height: 90},
	} {
		doc := usual.Document(css.CSS(`
			body { margin: 0; }
			p { margin: 0; writing-mode: vertical-rl; font-size: 0; line-height: 0; }
			b { display: inline-block; vertical-align: top; width: 10px; height: 60px; }
			b + b { height: 70px; }
		`))
		text := html.P(css.Style(c.item), html.B(), html.B())
		doc.Body().Append(html.Section(css.Style(c.container+"; "+c.bound), text))
		doc.Layout(geom.V2(400, 120))

		assert.InDelta(t, c.height, doc.BorderBox(text).H, 0.01, "%s; %s: %s", c.container, c.bound, c.item)
	}
}

// A page already laid out is as a new one when only the height of a box further out changes:
// no width stays that the old height gave.
func TestVerticalTextFollowsTheHeightOfABoxFurtherOut(t *testing.T) {
	t.Parallel()

	page := func(height string) (*ui.Document, *ui.Node) {
		doc := usual.Document(css.CSS(`
			body { margin: 0; }
			section { display: grid; width: min-content; }
			div { height: 50%; }
			p { margin: 0; writing-mode: vertical-rl; font: 16px/20px Go; }
		`))
		grid := html.Section(css.Style("height: "+height), html.Div(html.P(ui.Text("words that go on for so long"))))
		doc.Body().Append(grid)
		doc.Layout(geom.V2(400, 400))

		return doc, grid
	}
	changed, grid := page("300px")
	fresh, asNew := page("160px")

	grid.SetAttr("style", "height: 160px")
	changed.Layout(geom.V2(400, 400))

	assert.Equal(t, fresh.BorderBox(asNew), changed.BorderBox(grid))
}
