package layout //nolint:testpackage // grows its trees with the kept layout's

import (
	"math/rand"
	"testing"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// inlineBlockTrees hold blocks, inline blocks and floats: an inline block is measured
// once it is laid out, where the lines beside its floats must stay.
//
//nolint:gochecknoglobals // a test's table
var inlineBlockTrees = treeFamily{
	name: "inline-block",
	build: func(seed int64) (*dom.Node, []*dom.Node, func() float32) {
		rng := rand.New(rand.NewSource(seed + 11000000))
		style := func(st *computed.Computed) {
			st.Display = computed.Block
			st.Float = computed.FloatNone
			st.Position = computed.Static
			st.Size.Width = computed.Length{}
			switch rng.Intn(6) {
			case 0, 1:
				st.Display = computed.InlineBlock
			case 2:
				st.Float = computed.FloatLeft
				st.Size.Width = computed.Px(50)
			case 3:
				st.Float = computed.FloatRight
				st.Size.Width = computed.Px(30)
			}
		}
		root, all, change := growing(rng, style)
		step := func() float32 {
			change(*all)
			return float32(120 + 40*rng.Intn(5))
		}

		return root, *all, step
	},
}

// containerTrees hold the same among flex and grid containers and tables, which measure
// what they hold before they lay it out.
//
//nolint:gochecknoglobals // a test's table
var containerTrees = treeFamily{
	name: "container",
	build: func(seed int64) (*dom.Node, []*dom.Node, func() float32) {
		rng := rand.New(rand.NewSource(seed + 12000000))
		style := func(st *computed.Computed) {
			st.Display = computed.Block
			st.Table = false
			st.TablePart = computed.NoTablePart
			st.VerticalAlign = computed.AlignBaselineText
			st.Float = computed.FloatNone
			st.Position = computed.Static
			switch rng.Intn(11) {
			case 0, 1, 2:
				st.Display = computed.InlineBlock
			case 3:
				st.Display = computed.FlexDisplay
			case 4:
				st.Display = computed.GridDisplay
			case 5:
				st.Table = true
			case 6:
				st.Float = computed.FloatLeft
			case 7, 8:
				// a cell as a page's: a table remembers the places of those alone
				st.TablePart = computed.TableCell
				st.VerticalAlign = computed.AlignMiddle
			}
		}
		root, all, change := growing(rng, style)
		step := func() float32 {
			change(*all)
			return float32(120 + 40*rng.Intn(5))
		}

		return root, *all, step
	},
}

func TestAKeptLayoutHoldsAmongContainers(t *testing.T) {
	for seed := range int64(trees()) {
		keptMatchesFresh(t, containerTrees, seed)
	}
}

func TestAKeptLayoutHoldsAmongInlineBlocks(t *testing.T) {
	for seed := range int64(trees()) {
		keptMatchesFresh(t, inlineBlockTrees, seed)
	}
}
