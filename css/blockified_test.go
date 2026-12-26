package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// blockifiedPage is a page of boxes CSS Display 3 blockifies, out of the flow, floated
// or items of a flex or grid container, and of boxes it leaves as declared, with a
// ::before on each; the class names what each is.
func blockifiedPage() (*ui.Document, map[string]*ui.Node) {
	d := usual.Document(css.CSS(`
.abs { position: absolute; }
.fixed { position: fixed; display: inline-block; }
.float { float: left; display: inline-flex; }
.flex, .grid { display: flex; }
.grid { display: grid; }
.item-inline { display: inline; }
.item-inline-grid { display: inline-grid; }
.item-cell { display: table-cell; }
.item-inline-table { display: inline-table; }
.relative { position: relative; }
.cell { display: table-cell; }
.pseudo-abs::before { content: "a"; position: absolute; }
.pseudo-float::before { content: "b"; float: right; display: inline-block; }
.flex::before { content: "c"; }
.grid::before { content: "d"; display: inline-flex; }
.relative::before { content: "e"; }
`))
	flexItems := []*ui.Node{
		html.Span(ui.Class("item-inline")), html.Span(ui.Class("item-cell")), html.Span(ui.Class("item-inline-table")),
	}
	gridItem := html.Span(ui.Class("item-inline-grid"))
	named := map[string]*ui.Node{
		"abs":      html.Span(ui.Class("abs")),
		"fixed":    html.Span(ui.Class("fixed")),
		"float":    html.Span(ui.Class("float")),
		"flex":     html.Div(ui.Class("flex"), flexItems[0], flexItems[1], flexItems[2]),
		"grid":     html.Div(ui.Class("grid"), gridItem),
		"relative": html.Span(ui.Class("relative")),
		"table":    html.Div(css.Style("display: table"), html.Div(ui.Class("cell"))),
		"pseudos":  html.Div(html.Span(ui.Class("pseudo-abs")), html.Span(ui.Class("pseudo-float"))),
	}
	named["item-inline"], named["item-cell"], named["item-inline-table"] = flexItems[0], flexItems[1], flexItems[2]
	named["item-inline-grid"] = gridItem
	named["cell"] = named["table"].Children()[0]
	named["pseudo-abs"], named["pseudo-float"] = named["pseudos"].Children()[0], named["pseudos"].Children()[1]
	for _, key := range []string{"abs", "fixed", "float", "flex", "grid", "relative", "table", "pseudos"} {
		d.Body().Append(named[key])
	}
	d.Layout(geom.V2(400, 300))

	return d, named
}

// getComputedStyle(el).display is the display the box took, blockified where CSS
// Display 3 has it: an absolutely or fixed positioned box, a float and a flex or grid
// item of an inline-level display compute to its block-level form, a table part that
// is an item to block. What is not blockified reads as declared.
func TestABlockifiedDisplayReadsAsItComputes(t *testing.T) {
	d, named := blockifiedPage()

	for key, want := range map[string]string{
		"abs": "block", "fixed": "block", "float": "flex",
		"item-inline": "block", "item-inline-grid": "grid", "item-cell": "block", "item-inline-table": "table",
		"relative": "inline", "cell": "table-cell", "flex": "flex",
	} {
		got, _ := css.ComputedValue(d, named[key], "display")
		assert.Equal(t, want, got, key)
	}
	for key, want := range map[string]string{
		"pseudo-abs": "block", "pseudo-float": "block", "flex": "block", "grid": "flex", "relative": "inline",
	} {
		got, _ := css.ComputedPseudoValue(d, named[key], "before", "display")
		assert.Equal(t, want, got, key+"::before")
	}
	for name, want := range map[string]string{"border-top-width": "0px", "opacity": "1", "display": "inline"} {
		got, _ := css.ComputedPseudoValue(d, named["abs"], "before", name)
		assert.Equal(t, want, got, "a ::before no rule styles reads as a blank child: "+name)
	}
	assert.Empty(t, d.Warnings())
}
