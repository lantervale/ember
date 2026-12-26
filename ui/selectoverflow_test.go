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

// A select shows its option inside its own box: text wider than it is
// clipped there, and a scroller round it has nothing to scroll. From
// WPT's select-as-flex-item-child-with-overflow.
func TestASelectsTextDoesNotOverflowItsScroller(t *testing.T) {
	sheet := `.scroller {
	display: flex;
	flex-direction: column;
	overflow: scroll;
	width: 100px;
}

select {
	width: 100%;
}`
	doc := usual.Document(ui.BrowserSheets(), css.CSS(sheet))
	text := "this is a long long long long text this is a long long long long text"
	scroller := html.Div(ui.Class("scroller"), html.Div(html.Select(html.Option(ui.Text(text)))))
	doc.Body().Append(scroller)

	doc.Layout(geom.V2(800, 600))

	box, _ := doc.BoxesOf(scroller)
	assert.LessOrEqual(t, box.Scrollable.X, float32(100), "nothing past the scroller's width")
}
