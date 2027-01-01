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

// TestAnElementIsCountedAmongThoseOfItsNameAndNamespace counts custom elements and elements of
// SVG among their like: two elements that HTML has no tag for are of two types where their names
// or their namespaces differ, as in Chrome.
func TestAnElementIsCountedAmongThoseOfItsNameAndNamespace(t *testing.T) {
	const page, svg = "http://www.w3.org/1999/xhtml", "http://www.w3.org/2000/svg"
	d := usual.Document(css.CSS(`
		.row > :first-of-type { font-weight: 800; }
		.row > :last-of-type { font-style: italic; }
		.row > :nth-of-type(2) { font-size: 30px; }
		.row > :only-of-type { letter-spacing: 3px; }
	`))
	row := html.Div(ui.Class("row"))
	for _, of := range [][2]string{
		{page, "x-tab"}, {page, "x-panel"}, {page, "x-tab"}, {svg, "g"}, {svg, "a"}, {page, "a"},
	} {
		row.Append(dom.NewElementNS(of[0], of[1]))
	}
	d.Body().Append(row)
	d.Layout(geom.V2(300, 200))

	alone := []string{"800", "italic", "16px", "3px"}
	for i, want := range [][]string{
		{"800", "normal", "16px", "normal"}, // the first x-tab
		alone,                               // the x-panel
		{"400", "italic", "30px", "normal"}, // the second x-tab
		alone,                               // the g
		alone,                               // the a of SVG
		alone,                               // the a of HTML
	} {
		n := row.Children()[i]
		var got []string
		for _, property := range []string{"font-weight", "font-style", "font-size", "letter-spacing"} {
			value, _ := css.ComputedValue(d, n, property)
			got = append(got, value)
		}
		assert.Equal(t, want, got, "%d: %s", i, n.TagName())
	}
}
