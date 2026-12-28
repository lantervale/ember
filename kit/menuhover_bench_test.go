package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/ui"
)

// BenchmarkAnItemOfAMenu measures the frame in which one item of an open menu of a hundred
// changes: the pointer comes over it or leaves it, or it is checked or not.
func BenchmarkAnItemOfAMenu(b *testing.B) {
	const count = 100
	for name, change := range map[string]func(item *ui.Node, on bool){
		"hovered": func(item *ui.Node, on bool) { dom.SetState(item, dom.Hover, on) },
		"checked": func(item *ui.Node, on bool) {
			if on {
				item.SetAttr("aria-checked", "true")
			} else {
				item.SetAttr("aria-checked", "false")
			}
		},
	} {
		b.Run(name, func(b *testing.B) {
			items := make([]*ui.Node, count)
			for i := range items {
				items[i] = kit.CheckMenuItem("Grid", false, kit.Shortcut("Cmd+G"))
			}
			menu := kit.Menu(items...)
			menu.SetAttr("open", "")
			d := laidOutDocument(menu)
			item := items[count/2]

			on := false
			b.ReportAllocs()
			for b.Loop() {
				on = !on
				change(item, on)
				d.Layout(viewport())
			}
		})
	}
}
