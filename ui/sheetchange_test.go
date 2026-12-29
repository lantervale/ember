package ui_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/pages"
)

// article is a page of prose as a wiki has: a header, a contents list, a
// body of sections and a side menu, some 400 elements.
func article() *ui.Document {
	d := usual.Document(ui.BrowserSheets())
	css.AddSheet(d, `body { margin: 0; font: 14px sans-serif } .vector-header { display: flex; gap: 8px }
.toc a { color: #36c } .mw-body p { line-height: 1.6 } .menu li { padding: 2px }`)
	toc := html.Ul(ui.Class("toc"))
	body := html.Div(ui.Class("mw-body"))
	for i := range 30 {
		toc.Append(html.Li(html.A(ui.Attr("href", fmt.Sprintf("#s%d", i)), ui.Text(fmt.Sprintf("Section %d", i)))))
		section := html.Div(ui.ID(fmt.Sprintf("s%d", i)), ui.Class("section"), html.H2(ui.Text("Heading")))
		for range 3 {
			section.Append(
				html.P(ui.Text("Words of a paragraph, "), html.A(ui.Attr("href", "#"), ui.Text("a link")), ui.Text(".")),
			)
		}
		body.Append(section)
	}
	menu := html.Ul(ui.Class("menu"))
	for i := range 20 {
		menu.Append(html.Li(ui.Class("menu-item"), ui.Text(fmt.Sprintf("language %d", i))))
	}
	d.Body().Append(html.Div(ui.Class("vector-header"), html.Div(ui.Class("logo")), html.Input(ui.Class("search"))),
		toc, body, html.Div(ui.ID("p-lang-btn"), ui.Class("vector-dropdown"), menu))
	return d
}

// screen is a game's screen of kit's elements.
func screen() *ui.Document {
	d := usual.Document(kit.Theme())
	rows := kit.Panel()
	for i := range 12 {
		rows.Append(kit.Row(kit.Label(fmt.Sprintf("option %d", i)), kit.Button("change")))
	}
	d.Body().Append(rows)
	return d
}

// styles are every element's computed style, in tree order.
func styles(d *ui.Document) []string {
	var out []string
	dom.Walk(d.HTML(), func(n *ui.Node) bool {
		if n.IsText() {
			return true
		}
		var b strings.Builder
		for _, p := range css.ComputedStyle(d, n) {
			b.WriteString(p.Name + ":" + p.Value + ";")
		}
		out = append(out, n.TagName()+"#"+n.ID()+" "+b.String())
		return true
	})
	return out
}

// A page given sheets while it shows, one a frame, and one taken away,
// computes every element's style as the page given them from the start
// does: the change restyles what the sheets' rules reach, and only that.
func TestSheetsAddedWhileAPageShowsComputeAsFromTheStart(t *testing.T) {
	size := geom.V2(1024, 768)
	added := []string{
		`.uls-menu { position: absolute; width: 400px } .uls-menu .row { display: flex }`,
		`.menu-item { color: #202122; padding: 4px 8px } .menu-item:hover { background: #eaecf0 }`,
		`.vector-dropdown > * { box-sizing: border-box } .grid * { margin: 0 }`,
		`.section + .section { border-top: 1px solid #a2a9b1 } h2 ~ p { margin-top: 2px }`,
		`#p-lang-btn { font-size: 13px } .search::placeholder { color: #72777d }`,
		`@keyframes pulse { to { opacity: .5 } } .logo { animation: pulse 2s infinite }`,
		`:root { --accent: #36c } .toc a { color: var(--accent) }`,
	}
	for name, build := range map[string]func() *ui.Document{"article": article, "tall": pages.TallPage, "screen": screen} {
		t.Run(name, func(t *testing.T) {
			shown := build()
			shown.Layout(size)
			var sheets []*ui.Sheet
			for _, text := range added {
				sheets = append(sheets, css.AddSheet(shown, text))
				shown.Layout(size)
			}
			sheets[1].Remove()
			shown.Layout(size)

			fresh := build()
			for i, text := range added {
				if i != 1 {
					css.AddSheet(fresh, text)
				}
			}
			fresh.Layout(size)
			got, want := styles(shown), styles(fresh)
			if len(got) != len(want) {
				t.Fatalf("%d elements, %d from the start", len(got), len(want))
			}
			for i := range want {
				if got[i] != want[i] {
					t.Errorf("element %d computes\n%s\nwhere from the start\n%s", i, got[i], want[i])
					break
				}
			}
		})
	}
}

// Wiki-like sheets a script adds, whose rules name classes the page has
// not yet, restyle a few of its elements, not all of them.
func TestASheetOfClassesThePageHasNotRestylesLittle(t *testing.T) {
	size := geom.V2(1024, 768)
	d := article()
	d.Layout(size)
	before := ui.Restyled(d)
	css.AddSheet(d, `.uls-menu { position: absolute } .uls-lcd-region-section { columns: 3 } .grid .row { display: flex }`)
	d.Layout(size)
	if restyled := ui.Restyled(d) - before; restyled > 2 {
		t.Errorf("a sheet whose rules match nothing restyled %d elements", restyled)
	}
}
