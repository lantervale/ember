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

// A width keyword computes to its length: thin 1px, medium 3px, thick
// 5px. A border side is 0px where its style is none, an outline and a
// column rule keep their width whatever their style, as Chrome 158
// writes them.
func TestAWidthKeywordComputesToItsLength(t *testing.T) {
	cases := []struct {
		style   string
		widths  [3]string
		because string
	}{
		{"", [3]string{"0px", "3px", "3px"}, "initial, no border style"},
		{"border: thick", [3]string{"0px", "3px", "3px"}, "a thick border of no style"},
		{"border: solid thick", [3]string{"5px", "3px", "3px"}, "a thick solid border"},
		{
			"border-top: medium dotted; outline: thin solid; column-rule: thick solid",
			[3]string{"3px", "1px", "5px"},
			"each keyword",
		},
		{"outline-width: thick; column-rule-width: thin", [3]string{"0px", "5px", "1px"}, "outline and rule with no style"},
	}
	doc := usual.Document(ui.BrowserSheets())
	nodes := make([]*ui.Node, len(cases))
	for i, c := range cases {
		nodes[i] = html.Div(css.Style(c.style))
		doc.Body().Append(nodes[i])
	}

	doc.Layout(geom.V2(800, 600))

	for i, c := range cases {
		var got [3]string
		for j, name := range []string{"border-top-width", "outline-width", "column-rule-width"} {
			got[j], _ = css.ComputedValue(doc, nodes[i], name)
		}
		assert.Equal(t, c.widths, got, c.because)
	}
	thin := html.Div(css.Style("scrollbar-width: thin"))
	doc.Body().Append(thin)
	doc.Layout(geom.V2(800, 600))
	scrollbar, _ := css.ComputedValue(doc, thin, "scrollbar-width")
	assert.Equal(t, "thin", scrollbar, "scrollbar-width is no line width")
}
