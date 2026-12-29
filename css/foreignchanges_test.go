package css_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/dom"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	inner "github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui"
)

// styleOf is the style n is drawn with. css.ComputedValue would not do here: it works its answer
// out anew, and is right where the page's own style is behind.
func styleOf(n *ui.Node) *computed.Computed { return inner.Data(n).Style }

// TestAChangeReachesTheElementsOfEveryNamespace changes a page that is styled, a class, an
// attribute or a sheet, and holds what follows to the same page made so from the start: the
// elements that a rule names are none of HTML's.
func TestAChangeReachesTheElementsOfEveryNamespace(t *testing.T) {
	type page struct {
		doc                         *ui.Document
		group, link, gradient, mark *ui.Node
	}
	made := func(sheet string, before func(p page)) page {
		p := page{
			group:    dom.NewElementNS(inSVG, "g"),
			link:     dom.NewElementNS(inSVG, "a"),
			gradient: dom.NewElementNS(inSVG, "linearGradient"),
			mark:     dom.NewElementNS(inHTML, "b"),
		}
		dom.SetAttrNS(p.mark, inXML, "o:kind", "a")
		p.gradient.SetAttr("viewBox", "0 0 1 1")
		p.group.Append(p.link, p.gradient, p.mark)
		before(p)
		p.doc = pageOf(sheet, p.group)

		return p
	}
	link := func(p page) *ui.Node { return p.link }
	gradient := func(p page) *ui.Node { return p.gradient }
	mark := func(p page) *ui.Node { return p.mark }
	group := func(p page) *ui.Node { return p.group }
	nothing := func(page) {}
	on := func(p page) { p.group.SetAttr("class", "on") }
	box := func(p page) { p.group.SetAttr("viewBox", "0 0 2 2") }
	unbox := func(p page) { p.gradient.RemoveAttr("viewBox") }
	kind := func(p page) { dom.SetAttrNS(p.group, inXML, "o:kind", "b") }
	for _, c := range []struct {
		name, sheet string
		change      func(p page)
		of          func(p page) *ui.Node
	}{
		{"a class above a name of HTML's", ".on a { width: 9px; }", on, link},
		{"a class above a name with a capital", ".on linearGradient { width: 9px; }", on, gradient},
		{"a class above an attribute of any namespace", ".on [*|kind] { width: 9px; }", on, mark},
		{"a class above alternatives", ".on :is(a, q) { width: 9px; }", on, link},
		{"a class above an attribute with a capital", ".on [viewBox] { width: 9px; }", on, gradient},
		{"an attribute with a capital above", "[viewBox] a { width: 9px; }", box, link},
		{"an attribute with a capital", "[viewbox] { width: 9px; }", box, group},
		{"an attribute with a capital taken away", "[viewBox] { width: 9px; }", unbox, gradient},
		{"an attribute of any namespace above", "[*|kind=b] a { width: 9px; }", kind, link},
	} {
		t.Run(c.name, func(t *testing.T) {
			changed, fresh := made(c.sheet, nothing), made(c.sheet, c.change)
			was := styleOf(c.of(changed))

			c.change(changed)
			changed.doc.Layout(geom.V2(300, 200))

			assert.True(t, styleOf(c.of(fresh)).Equal(styleOf(c.of(changed))))
			assert.False(t, was.Equal(styleOf(c.of(changed))))
		})
	}

	for _, sheet := range []struct {
		text string
		of   func(p page) *ui.Node
	}{
		{"a { width: 9px; }", link},
		{"linearGradient { width: 9px; }", gradient},
		{"[*|kind] { width: 9px; }", mark},
		{"[viewBox] { width: 9px; }", gradient},
		{"a::before { content: 'x'; }", link},
	} {
		t.Run("a sheet that comes: "+sheet.text, func(t *testing.T) {
			changed, fresh := made("i { width: 1px; }", nothing), made("i { width: 1px; }"+sheet.text, nothing)

			css.AddSheet(changed.doc, sheet.text)
			changed.doc.Layout(geom.V2(300, 200))

			assert.True(t, styleOf(sheet.of(fresh)).Equal(styleOf(sheet.of(changed))))
			before := inner.Data(sheet.of(changed)).Before
			assert.Equal(t, strings.Contains(sheet.text, "::before"), before != nil)
		})
	}
}
