package kit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func TestAProgramAlwaysChangesATableAndWhatIsInIt(t *testing.T) {
	const blue = "#0000ff"
	paint := style.BackgroundColor(style.RGB(0, 0, 255))
	mine := ui.Class("mine")
	title, headed := kit.TableColumn("Name", mine), html.Th(ui.Text("Size"), mine)
	cell := html.Td(ui.Text("walls"), mine)
	row := html.Tr(cell, html.Td(ui.Text("24 KB")))
	row.SetAttr("aria-selected", "true")
	own := kit.TableRow("floor", "12 KB")
	own.SetAttr("aria-selected", "true")
	own.Children()[0].AddClass("mine")
	caption := html.Caption(ui.Text("Files"), mine)
	table := kit.Table([]*ui.Node{title, headed}, []*ui.Node{row, own}, caption, mine)

	for name, by := range map[string]selector.Subject{
		"by a class":           selector.Class("mine"),
		"by the plainest rule": selector.Any(),
	} {
		d := usual.Document(kit.Theme(), ui.Styles(style.Sheet("mine", style.Rule(by, paint))))
		d.Body().Append(table)
		d.Layout(geom.V2(400, 300))
		for part, n := range map[string]*ui.Node{
			"the table":                     table,
			"a title":                       title,
			"a title of HTML":               headed,
			"a cell of HTML, selected":      cell,
			"a cell of the kit's, selected": own.Children()[0],
			"the caption":                   caption,
		} {
			t.Run(part+" "+name, func(t *testing.T) {
				value, _ := css.ComputedValue(d, n, "background-color")

				assert.Equal(t, blue, value)
			})
		}
	}
}

func TestNoHeaderHidesTheTitlesWhateverTheyAreGiven(t *testing.T) {
	title := kit.TableColumn("Name")
	table := kit.Table([]*ui.Node{title}, []*ui.Node{kit.TableRow("walls")}, kit.NoHeader())
	d := usual.Document(kit.Theme(), css.CSS("* { display: block }"))
	d.Body().Append(table)
	d.Layout(geom.V2(400, 300))

	assert.Zero(t, d.BorderBox(title).H)
}
