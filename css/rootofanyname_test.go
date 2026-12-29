package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/dom"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestARootThatIsNoHTMLSaysWhatItInherits asks the font of a page whose root a script replaced
// by a div, of which no sheet says anything: the initial values, as a browser computes them.
func TestARootThatIsNoHTMLSaysWhatItInherits(t *testing.T) {
	page := dom.NewOfKind(dom.KindDocument, "", "")
	root, inside := dom.NewElement("div"), dom.NewElement("p")
	root.Append(inside)
	page.Append(root)
	d := usual.Document(ui.BrowserSheets(), ui.ScrollingViewport(), ui.Page(page))
	d.Layout(geom.V2(300, 200))

	for property, want := range map[string]string{
		"font-size":    "16px",
		"font-weight":  "400",
		"font-style":   "normal",
		"font-stretch": "100%",
		"line-height":  "normal",
		"text-indent":  "0px",
		"tab-size":     "8",
	} {
		assert.Equal(t, want, valueOf(d, root, property), "%s of the root", property)
		assert.Equal(t, want, valueOf(d, inside, property), "%s in it", property)
	}
}

// TestAFontNobodySaysIsWrittenInNumbers asks a paragraph of a plain page, as scripts do to
// reckon with its weight.
func TestAFontNobodySaysIsWrittenInNumbers(t *testing.T) {
	for _, sheet := range []string{
		"",
		"p { font-weight: initial; font-stretch: initial; font-size: initial }",
		"p { font: initial }",
	} {
		d := usual.Document(ui.BrowserSheets(), css.CSS(sheet))
		p := html.P(ui.Text("words"))
		d.Body().Append(p)
		d.Layout(geom.V2(300, 200))

		assert.Equal(t, "400", valueOf(d, p, "font-weight"), sheet)
		assert.Equal(t, "100%", valueOf(d, p, "font-stretch"), sheet)
		assert.Equal(t, "16px", valueOf(d, p, "font-size"), sheet)
	}
}
