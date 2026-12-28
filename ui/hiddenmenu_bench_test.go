package ui_test

import (
	"fmt"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// menuPage is a page of a hundred paragraphs with a menu of n items, four elements each.
func menuPage(n int) (*ui.Document, *ui.Node, []*ui.Node) {
	sheet := `
		.menu { font-size: 14px; border: 1px solid #ccc; padding: 4px }
		.closed { display: none }
		.menu .item { display: flex; padding: 2px 8px; color: #333 }
		.menu .item:hover { background: #eee }
		.menu .item > .label { margin-left: 1em }
		.menu .item .key { color: #888; font-size: 0.8em }
		.item:nth-child(odd) { background: #fafafa }`
	for i := range 300 {
		sheet += fmt.Sprintf("\n.other%d .label { padding: %dpx }", i, i%7)
	}
	menu := html.Div(ui.Class("menu", "closed"))
	items := make([]*ui.Node, n)
	for i := range items {
		items[i] = html.Div(
			ui.Class("item"),
			html.Span(ui.Class("icon")),
			html.Span(ui.Class("label"), ui.Text(fmt.Sprintf("Item %d", i))),
			html.Span(ui.Class("key"), ui.Text("K")),
		)
		menu.Append(items[i])
	}
	d := usual.Document(css.CSS(sheet))
	for range 100 {
		d.Body().Append(html.P(ui.Text("A paragraph of the page.")))
	}
	d.Body().Append(menu)
	d.Layout(geom.V2(800, 600))

	return d, menu, items
}

// BenchmarkALargeMenuOpens opens and closes a menu of two thousand items.
func BenchmarkALargeMenuOpens(b *testing.B) {
	d, menu, _ := menuPage(2000)
	b.ReportAllocs()
	for b.Loop() {
		menu.RemoveClass("closed")
		d.Layout(geom.V2(800, 600))
		menu.AddClass("closed")
		d.Layout(geom.V2(800, 600))
	}
}

// BenchmarkAThousandQuestionsInAClosedMenu changes an item of a closed menu and asks for its
// style, a thousand times.
func BenchmarkAThousandQuestionsInAClosedMenu(b *testing.B) {
	d, _, items := menuPage(2000)
	b.ReportAllocs()
	for b.Loop() {
		for i := range 1000 {
			items[i%7].SetAttr("data-at", fmt.Sprint(i))
			items[i%7].AddClass("other" + fmt.Sprint(i%5))
			if _, ok := css.ComputedValue(d, items[i%7].Children()[1], "color"); !ok {
				b.Fatal("no style")
			}
			items[i%7].RemoveClass("other" + fmt.Sprint(i%5))
		}
	}
}

// BenchmarkAPageWithAClosedMenuIsMade styles and lays out the page for the first time.
func BenchmarkAPageWithAClosedMenuIsMade(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		menuPage(2000)
	}
}
