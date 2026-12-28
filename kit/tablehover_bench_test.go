package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
)

// BenchmarkARowOfATable measures the frame in which one row of a thousand changes: the
// pointer comes over it or leaves it, or it is selected or not.
func BenchmarkARowOfATable(b *testing.B) {
	const count = 1000
	for name, change := range map[string]func(row *ui.Node, on bool){
		"hovered": func(row *ui.Node, on bool) { dom.SetState(row, dom.Hover, on) },
		"selected": func(row *ui.Node, on bool) {
			if on {
				row.SetAttr("aria-selected", "true")
			} else {
				row.RemoveAttr("aria-selected")
			}
		},
	} {
		b.Run(name, func(b *testing.B) {
			rows := make([]*ui.Node, count)
			for i := range rows {
				rows[i] = kit.TableRow("walls", "24 KB", "Tileset")
			}
			columns := []*ui.Node{
				kit.TableColumn("Name"),
				kit.TableColumn("Size", kit.ColumnAlign("right")),
				kit.TableColumn("Kind"),
			}
			d := laidOutDocument(kit.Table(columns, rows))
			row := rows[count/2]

			on := false
			b.ReportAllocs()
			for b.Loop() {
				on = !on
				change(row, on)
				d.Layout(viewport())
			}
		})
	}
}
