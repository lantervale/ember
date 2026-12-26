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

// A transformed box adds to its scroller's overflow where its transform
// puts it, not where it is laid out with its margins. From WPT's
// overflow-abpos-transform.
func TestATransformedBoxOverflowsWhereItIsDrawn(t *testing.T) {
	sheet := `body {
	margin: 0;
}

.scroller {
	position: relative;
	overflow: auto;
	width: 200px;
	height: 200px;
}

.moved {
	position: absolute;
	width: 150px;
	height: 150px;
	margin-left: 100px;
	transform: translateX(-100px);
}`
	doc := usual.Document(ui.BrowserSheets(), css.CSS(sheet))
	scroller := html.Div(ui.Class("scroller"), html.Div(ui.Class("moved")))
	doc.Body().Append(scroller)

	doc.Layout(geom.V2(800, 600))

	scrolled := ui.ScrollSize(doc, scroller).X
	port := ui.ClientSize(doc, scroller).X
	assert.LessOrEqual(t, scrolled, port, "nothing past the scroller's 200px to scroll to")
}
