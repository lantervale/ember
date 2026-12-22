package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"fmt"
	"testing"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

// inspectorTree is shaped like the tileset inspector: a title, a max-content 1fr grid of
// names and values, and rows of buttons.
func inspectorTree() *dom.Node {
	grid := el(dom.Div, func(st *computed.Computed) {
		st.Display = computed.GridDisplay
		st.Columns = []computed.TrackRepeat{
			{Count: 1, Tracks: []computed.Track{{
				Min: computed.Length{Kind: computed.MaxContent},
				Max: computed.Length{Kind: computed.MaxContent},
			}}},
			{Count: 1, Tracks: []computed.Track{{
				Min: computed.Length{Kind: computed.Fr, Px: 1},
				Max: computed.Length{Kind: computed.Fr, Px: 1},
			}}},
		}
		st.Gap = computed.Size[computed.Length]{Width: computed.Px(12), Height: computed.Px(6)}
	})
	for i := range 24 {
		grid.Append(
			el(dom.Span, nil, text(fmt.Sprintf("property_%d", i))),
			el(dom.Div, func(st *computed.Computed) {
				st.Display = computed.Block
				st.MinSize.Width = computed.Px(0)
				st.WhiteSpace = computed.NoWrapSpace
				st.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
				st.Ellipsis = true
			}, text("a value that may be long enough to cut")),
		)
	}
	row := func() *dom.Node {
		r := el(dom.Div, func(st *computed.Computed) {
			st.Display = computed.FlexDisplay
			st.Gap.Width = computed.Px(8)
		})
		for range 3 {
			r.Append(el(dom.Button, func(st *computed.Computed) {
				st.Display = computed.InlineBlock
				st.Padding = computed.All(computed.Px(4))
			}, text("Action")))
		}
		return r
	}
	return el(dom.Div, block,
		el(dom.H2, block, text("tile 12")),
		grid,
		row(), row(), row(), row(),
	)
}

func BenchmarkInspectorLayout(b *testing.B) {
	root := inspectorTree()
	lay(root, 360)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		lay(root, 360)
	}
}
