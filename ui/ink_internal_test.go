package ui

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/cull"
	"github.com/lantervale/ember/ui/paint"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// unsettled counts the boxes under b, and b, whose ink is to work out.
func unsettled(b *box.Box) (int, int) {
	left, all := 0, 1
	if !b.Settled {
		left = 1
	}
	for _, c := range b.Children {
		l, a := unsettled(c)
		left, all = left+l, all+a
	}

	return left, all
}

func TestATextChangeWorksOutTheInkOfWhatHoldsItAlone(t *testing.T) {
	defer cull.Set(cull.On, nil)()
	for name, words := range map[string]string{
		"as tall":                     "other",
		"taller, moving what follows": strings.Repeat("a longer text ", 20),
	} {
		t.Run(name, func(t *testing.T) {
			d := usualDocument()
			var texts []*Node
			for i := range 200 {
				said := dom.NewText(fmt.Sprintf("paragraph %d", i))
				texts = append(texts, said)
				d.Body().Append(Div(P(said), P(Text("beside"))))
			}
			size := geom.V2(400, 300)
			d.Layout(size)
			paint.Inked(d.inked())

			texts[100].SetText(words)
			d.Layout(size)

			left, all := unsettled(d.inked().Root)
			assert.Greater(t, all, 1000)
			assert.Equal(t, 5, left, "the text, its paragraph and div, the body and the root")
			assert.True(t, d.tree.InkKept)
		})
	}
}

// inkSheet styles a page of what lays its boxes, or their ink, out of the
// common flow: each of inkBlocks holds a text that changes.
const inkSheet = `
body { margin: 0; font-size: 14px; }
.shadow { box-shadow: 0 60px 4px 8px blue; }
.held { position: relative; }
.held .free { position: absolute; top: 90%; left: 50%; }
.stuck { position: sticky; top: 4px; }
.fixed { position: fixed; right: 0; bottom: 0; }
.cut { overflow: hidden; height: 30px; }
.across { overflow-x: clip; overflow-y: visible; height: 20px; }
.margin { overflow: clip; overflow-clip-margin: 9px; height: 20px; }
.scroll { overflow: auto; height: 40px; }
.turned { transform: rotate(9deg); }
.shape { clip-path: circle(40%); }
.blur { filter: blur(3px); }
.mix { mix-blend-mode: multiply; }
.alone { isolation: isolate; }
.cols { column-count: 3; }
.down { writing-mode: vertical-rl; height: 90px; }
.flex { display: flex; align-items: stretch; }
.flex > * { flex: 1; }
.grid { display: grid; grid-template-columns: 1fr auto; }
.atom { display: inline-block; padding: 3px; outline: 2px solid red; }
.raised { position: relative; top: -20px; }
.float { float: left; }
.hidden { display: none; }
.wide { padding: 9px; box-shadow: 0 0 0 30px green; }
li.in { list-style-position: inside; }
`

// inkBlocks builds each block of the page round said.
func inkBlocks() []func(said Arg) *Node {
	wrap := func(class string) func(Arg) *Node {
		return func(said Arg) *Node { return Div(Class(class), P(said), P(Text("under"))) }
	}
	blocks := []func(Arg) *Node{
		func(said Arg) *Node { return P(said) },
		func(said Arg) *Node { return Div(Class("held"), P(said), Div(Div(Class("free"), Text("free")))) },
		func(said Arg) *Node { return Div(Class("held"), P(Text("beside")), Div(Div(Class("free"), said))) },
		func(said Arg) *Node {
			return P(Text("a "), Element("b", Class("raised"), said, Text(" of ")), Text("line"))
		},
		func(said Arg) *Node {
			return P(Text("an "), Element("i", Class("shadow"), Element("span", Class("atom"), said)), Text(" atom"))
		},
		func(said Arg) *Node {
			return Div(Element("span", Class("raised"), Text("cut by "), Div(said), Text(" a block")))
		},
		func(said Arg) *Node {
			return Element("ul", Element("li", said), Element("li", Class("in"), Text("inside")))
		},
		func(said Arg) *Node { return Table(Tbody(Tr(Td(said), Td(Text("cell"))), Tr(Td(Text("next")), Td()))) },
		func(said Arg) *Node { return Div(Class("alone"), Div(Class("mix"), said)) },
		func(said Arg) *Node { return Element("details", Element("summary", said), P(Text("closed"))) },
	}
	for _, class := range []string{
		"shadow", "stuck", "fixed", "cut", "across", "margin", "scroll", "turned", "shape", "blur", "cols", "down",
		"flex", "grid", "float",
	} {
		blocks = append(blocks, wrap(class))
	}

	return blocks
}

func TestTheInkKeptOverAnyChangeIsTheWholeWalks(t *testing.T) {
	step := ""
	defer cull.Set(cull.Check, func(what string) { t.Errorf("%s: %s", step, what) })()
	for seed := range uint64(12) {
		r := rand.New(rand.NewPCG(seed, 774))
		d := usualDocument(sheetText(inkSheet))
		var texts, blocks []*Node
		for range 2 {
			for _, build := range inkBlocks() {
				said := Text("said")
				block := build(said)
				d.Body().Append(block)
				blocks = append(blocks, block)
				block.Walk(func(n *Node) bool {
					if n.IsText() && n.Text() == "said" {
						texts = append(texts, n)
					}
					return true
				})
			}
		}
		size := geom.V2(400, 300)
		d.Layout(size)
		paint.Inked(d.inked())

		kept := 0
		for i := range 120 {
			step = fmt.Sprintf("seed %d, step %d", seed, i)
			for range 1 + r.IntN(2) {
				step += ", " + changeInk(r, d, texts, blocks, &size)
			}
			d.Layout(size)
			if d.inked().InkKept {
				kept++
			}
			if r.IntN(4) > 0 {
				paint.Inked(d.tree)
			}
		}
		require.Greater(t, kept, 40, "most changes keep the ink of the rest")
	}
}

// changeInk makes one change to the page and names it.
func changeInk(r *rand.Rand, d *Document, texts, blocks []*Node, size *geom.Vec2) string {
	block := blocks[r.IntN(len(blocks))]
	switch k := r.IntN(12); {
	case k < 6:
		at := r.IntN(len(texts))
		texts[at].SetText(strings.Repeat("word ", r.IntN(40)))
		return fmt.Sprintf("text %d", at)
	case k == 6:
		if block.Parent() != nil {
			d.Body().Remove(block)
			return "a block removed"
		}
		d.Body().Append(block)
		return "a block put back"
	case k == 7:
		size.X = float32(200 + r.IntN(300))
		return "a width"
	case k == 8:
		size.Y = float32(100 + r.IntN(300))
		return "a height"
	case k == 9:
		dom.Data(d.html).Scroll = geom.V2(0, float32(r.IntN(900)))
		return "a scroll of the page"
	case k == 10:
		dom.Data(block).Scroll = geom.V2(0, float32(r.IntN(90)))
		return "a scroll of a block"
	default:
		class := []string{"hidden", "wide", "held", "turned", "cut"}[r.IntN(5)]
		if block.HasClass(class) {
			block.RemoveClass(class)
		} else {
			block.AddClass(class)
		}
		return "class " + class
	}
}
