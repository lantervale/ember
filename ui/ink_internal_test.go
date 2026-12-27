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
.in { list-style-position: inside; }
.glow { box-shadow: 0 0 0 70px red; }
.slid { transform: translateY(50px); }
.half { height: 30vh; overflow: hidden; }
.quarter { height: 25%; box-shadow: 0 20px blue; }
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
			return P(Text("a "), B(Class("raised"), said, Text(" of ")), Text("line"))
		},
		func(said Arg) *Node {
			return P(Text("an "), I(Class("shadow"), Span(Class("atom"), said)), Text(" atom"))
		},
		func(said Arg) *Node {
			return Div(Span(Class("raised"), Text("cut by "), Div(said), Text(" a block")))
		},
		func(said Arg) *Node {
			return Ul(Li(said), Li(Class("in"), Text("inside")))
		},
		func(said Arg) *Node { return Table(Tbody(Tr(Td(said), Td(Text("cell"))), Tr(Td(Text("next")), Td()))) },
		func(said Arg) *Node {
			return element(dom.Ol, Li(Text("first")), Li(said), Li(Class("in"), Text("inside")), Li(Text("last")))
		},
		func(said Arg) *Node { return Div(Class("half"), Div(Class("quarter"), said), P(Text("below"))) },
		func(said Arg) *Node {
			long := strings.Repeat("a paragraph that breaks from one column to the next ", 12)
			return Div(Class("cols"), P(said), P(Class("glow"), Text(long)), P(Text("last")))
		},
		func(said Arg) *Node { return Div(Class("alone"), Div(Class("mix"), said)) },
		func(said Arg) *Node { return element(dom.Details, element(dom.Summary, said), P(Text("closed"))) },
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
			switch r.IntN(6) {
			case 0:
			case 1:
				if moved := d.tree.Of[blocks[r.IntN(len(blocks))]]; moved != nil {
					paint.Reink(d.tree, []*box.Box{moved})
				}
			default:
				paint.Inked(d.tree)
			}
		}
		require.Greater(t, kept, 30, "most changes keep the ink of the rest")
	}
}

// changeInk makes one change to the page and names it.
func changeInk(r *rand.Rand, d *Document, texts, blocks []*Node, size *geom.Vec2) string {
	block := blocks[r.IntN(len(blocks))]
	switch k := r.IntN(14); {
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
		size.X = float32(200 + 100*r.IntN(4))
		return "a width"
	case k == 8:
		size.Y = float32(100 + 100*r.IntN(3))
		return "a height"
	case k == 9:
		dom.Data(d.html).SetScroll(geom.V2(0, float32(r.IntN(900))))
		return "a scroll of the page"
	case k == 10:
		dom.Data(block).SetScroll(geom.V2(0, float32(r.IntN(90))))
		return "a scroll of a block"
	case k == 11:
		first := block.Children()[0]
		block.Remove(first)
		block.Append(first)
		return "what a block holds first put last"
	default:
		class := []string{"hidden", "wide", "held", "turned", "cut", "glow", "slid"}[r.IntN(7)]
		if block.HasClass(class) {
			block.RemoveClass(class)
		} else {
			block.AddClass(class)
		}
		return "class " + class
	}
}
