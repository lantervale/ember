package layout_test

import (
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/fonts"
	"github.com/lantervale/ember/ui/layout"
)

// TestHeldIsWhatTheHeapGivesBack lets go of what a layout kept, and has the heap shrink by about as
// much as the tree said. What that leaves out is the room the allocator adds to a struct, so it is never
// more; a new field of the kept nodes that holds much and is not counted fails here.
func TestHeldIsWhatTheHeapGivesBack(t *testing.T) {
	const pangram = "The quick brown fox jumps over the lazy dog, then naps in the warm afternoon sun. "
	prose := strings.Repeat(pangram, 6)
	ideographs := strings.Repeat("日本語の文章は、漢字と「かな」で書かれる。", 10)
	linked := func() *ui.Node {
		p := html.P()
		for word := range strings.FieldsSeq(prose) {
			html.A(ui.Attr("href", "#"), ui.Text(word)).Apply(p)
			ui.Text(" ").Apply(p)
		}

		return p
	}

	for name, paragraph := range map[string]func() *ui.Node{
		"prose":       func() *ui.Node { return html.P(ui.Text(prose)) },
		"cut letters": func() *ui.Node { return html.P(css.Style("overflow-wrap: break-word"), ui.Text(prose)) },
		"links":       linked,
		"ideographs":  func() *ui.Node { return html.P(css.Style("text-align: justify"), ui.Text(ideographs)) },
		"boxes":       func() *ui.Node { return html.Div(html.Div(html.Div(), html.Div()), html.Div()) },
	} {
		t.Run(name, func(t *testing.T) {
			d := usual.Document()
			for range 200 {
				d.Body().Append(paragraph())
			}
			size := geom.V2(800, 600)
			d.Layout(size)

			var kept layout.Retained
			tree := layout.Layout(d.HTML(), size, fonts.Of(d), layout.Retain(&kept))
			bytes := tree.Kept.Held().Bytes

			with := liveHeap()
			kept, tree.Kept = layout.Retained{}, nil
			givenBack := with - liveHeap()
			runtime.KeepAlive(tree)
			runtime.KeepAlive(d)

			assert.InEpsilon(t, givenBack, bytes, 0.15)
			assert.Less(t, float64(bytes), 1.02*float64(givenBack))
		})
	}
}

// liveHeap is the bytes of the heap that are reached.
func liveHeap() int {
	runtime.GC()
	runtime.GC()

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return int(m.HeapAlloc)
}
