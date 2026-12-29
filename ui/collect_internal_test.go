package ui

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/control"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// collected is what the walk of a changed tree lists.
type collected struct {
	controls, forms, choosing, prioritized []*Node
}

// listsOf copies d's lists.
func listsOf(d *Document) collected {
	return collected{
		controls:    append([]*Node{}, d.controls...),
		forms:       append([]*Node{}, d.forms...),
		choosing:    append([]*Node{}, d.choices.imgs...),
		prioritized: append([]*Node{}, d.prioritized...),
	}
}

// walked works d's lists out from its tree alone.
func walked(d *Document) collected {
	c := collected{
		controls:    []*Node{},
		forms:       []*Node{},
		choosing:    []*Node{},
		prioritized: []*Node{},
	}
	dom.Walk(d.top(), func(n *Node) bool {
		if n.IsText() {
			return false
		}
		if newMachine(n) != nil {
			c.controls = append(c.controls, n)
		}
		if dom.TagOf(n) == dom.Form || dom.TagOf(n) == dom.Fieldset {
			c.forms = append(c.forms, n)
		}
		if pictures(n) && has(n, "fetchpriority") {
			c.prioritized = append(c.prioritized, n)
		}
		if pictures(n) && choosesPicture(n) {
			c.choosing = append(c.choosing, n)
		}
		return true
	})

	return c
}

func TestATextChangeWalksNoTreeForTheControls(t *testing.T) {
	d := usualDocument()
	said := dom.NewText("said")
	d.Body().Append(P(said), element(dom.Button, Text("press")))
	size := geom.V2(400, 300)
	d.Layout(size)
	require.Len(t, d.controls, 1)

	apart := element(dom.Button)
	require.NotNil(t, d.machine(apart))
	d.controls = append(d.controls, apart)
	d.restructure = false

	said.SetText("a longer text")
	d.Layout(size)
	assert.Contains(t, d.controls, apart, "the list is the last walk's")
	assert.False(t, d.restructure)

	said.SetText("a text and a control in the same frame")
	added := element(dom.Button)
	d.Body().Append(added)
	d.Layout(size)
	assert.NotContains(t, d.controls, apart, "the tree is walked again")
	assert.Contains(t, d.controls, added)
	assert.True(t, d.restructure)
}

func TestAControlShowsItsStateBesideATextChange(t *testing.T) {
	d := usualDocument()
	said := dom.NewText("said")
	box := Input(Type("checkbox"))
	d.Body().Append(P(said), box)
	size := geom.V2(400, 300)
	d.Layout(size)

	machine, isCheckbox := d.machine(box).(*control.Checkbox)
	require.True(t, isCheckbox)
	machine.Checked = true
	said.SetText("a text changed in the same frame")
	d.Layout(size)

	assert.True(t, dom.StateOf(box).Has(dom.Checked))
}

func TestTheControlsKeptOverAnyChangeAreTheWholeWalks(t *testing.T) {
	size := geom.V2(400, 300)
	for seed := range uint64(12) {
		r := rand.New(rand.NewPCG(seed, 774))
		d := usualDocument(sheetText(".off { display: none; }"))
		texts, blocks := controlBlocks(d)
		d.Layout(size)
		all := listsOf(d)
		require.Len(t, all.controls, 15, "a button, a field, a details and the field in it, and a select in each round")
		require.Len(t, all.forms, 6)
		require.Len(t, all.choosing, 3)

		for i := range 150 {
			step := fmt.Sprintf("seed %d, step %d", seed, i)
			for range 1 + r.IntN(2) {
				step += ", " + changeControls(r, d, texts, blocks)
			}
			d.Layout(size)

			require.Equal(t, walked(d), listsOf(d), step)
			dom.Walk(d.top(), func(n *Node) bool {
				if progresses(n) {
					require.Equal(t, !has(n, "value"), dom.StateOf(n).Has(dom.Indeterminate), step)
				}
				if d.machine(n) != nil {
					require.Equal(t, disabledField(n), dom.StateOf(n).Has(dom.Disabled), step)
				}
				return true
			})
		}
	}
}

// controlBlocks fills d's body with blocks that each hold a text and
// something the walk lists, and gives both.
func controlBlocks(d *Document) ([]*Node, []*Node) {
	var texts, blocks []*Node
	for range 3 {
		for _, build := range []func(said Arg) *Node{
			func(said Arg) *Node { return P(said) },
			func(said Arg) *Node { return element(dom.Form, element(dom.Button, said)) },
			func(said Arg) *Node { return element(dom.Fieldset, element(dom.Input), said) },
			func(said Arg) *Node { return element(dom.Details, element(dom.Summary, said), element(dom.Input)) },
			func(said Arg) *Node { return element(dom.Select, element(dom.Option, said)) },
			func(said Arg) *Node { return Div(element(dom.Progress), said) },
			func(said Arg) *Node { return Div(element(dom.Img, Attr("src", "none.png")), said) },
			func(said Arg) *Node {
				return element(dom.PictureElement, element(dom.Source, Attr("srcset", "none.png")), element(dom.Img), said)
			},
		} {
			text := dom.NewText("said")
			block := build(text)
			d.Body().Append(block)
			texts = append(texts, text)
			blocks = append(blocks, block)
		}
	}

	return texts, blocks
}

// changeControls makes one change to the page and names it.
func changeControls(r *rand.Rand, d *Document, texts, blocks []*Node) string {
	block := blocks[r.IntN(len(blocks))]
	var held []*Node
	dom.Walk(block, func(n *Node) bool {
		if !n.IsText() {
			held = append(held, n)
		}
		return true
	})
	n := held[r.IntN(len(held))]

	switch r.IntN(10) {
	case 0, 1, 2, 3:
		at := r.IntN(len(texts))
		texts[at].SetText(fmt.Sprintf("text %d", r.IntN(99)))
		return fmt.Sprintf("text %d", at)
	case 4:
		if block.Parent() != nil {
			block.Remove()
			return "a block removed"
		}
		d.Body().Append(block)
		return "a block put back"
	case 5:
		P(element(dom.Button)).Apply(block)
		return "a control added"
	case 6, 7:
		name := []string{"disabled", "value", "srcset", "fetchpriority", "open"}[r.IntN(5)]
		if has(n, name) {
			n.RemoveAttr(name)
		} else {
			n.SetAttr(name, "1")
		}
		return "attribute " + name
	case 8:
		dom.SetState(n, dom.Hover, !dom.StateOf(n).Has(dom.Hover))
		return "a state"
	default:
		if n.HasClass("off") {
			n.RemoveClass("off")
		} else {
			n.AddClass("off")
		}
		return "a class"
	}
}
