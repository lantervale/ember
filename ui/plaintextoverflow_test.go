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

// unicode-bidi: plaintext sets a right-to-left paragraph from the right
// edge of a left-to-right scroller: what overflows lies past its left
// edge, where it does not scroll to. dir="auto" makes the scroller
// right-to-left, which does. From WPT's
// unicode-bidi-plaintext-scroll-direction.
func TestAPlaintextParagraphOverflowsWhereItsScrollerDoesNotScroll(t *testing.T) {
	sheet := `body {
	margin: 0;
}

.scroller {
	width: 200px;
	font: 30px sans-serif;
	overflow-x: auto;
	white-space: nowrap;
}`
	text := "اسماء.شبكة/%20/test/"
	doc := usual.Document(ui.BrowserSheets(), css.CSS(sheet))
	plaintext := html.Div(ui.Class("scroller"), css.Style("unicode-bidi: plaintext"), ui.Text(text))
	auto := html.Div(ui.Class("scroller"), ui.Attr("dir", "auto"), ui.Text(text))
	doc.Body().Append(plaintext, auto)

	doc.Layout(geom.V2(800, 600))

	port := ui.ClientSize(doc, plaintext).X
	assert.LessOrEqual(t, ui.ScrollSize(doc, plaintext).X, port, "plaintext: nothing to scroll to")
	assert.Greater(t, ui.ScrollSize(doc, auto).X, ui.ClientSize(doc, auto).X, "dir=auto: scrolls")
}
