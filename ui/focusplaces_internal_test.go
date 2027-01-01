package ui

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/control"
)

const focusSheet = `
	button { display: inline-block; width: 60px; height: 20px; }
	.gone { display: none; }
	.thin { width: 0; padding: 0; border: 0; }
	.pushed { margin-top: 35px; }
	.port { overflow: hidden; height: 70px; }
	.float { float: right; }
	.turned { transform: translate(90px, 12px); }
`

// placedTargets are d's targets worked out from every candidate, each with its place.
func placedTargets(d *Document) []control.Target[*Node] {
	var placed []control.Target[*Node]
	for _, c := range d.candidates {
		place := d.BorderBox(c.n)
		if place.W <= 0 {
			continue
		}
		scope := 0
		for i, modal := range d.modals {
			if c.n == modal || nodeInside(c.n, modal) {
				scope = i + 1
			}
		}
		placed = append(placed, control.Target[*Node]{Key: c.n, Rect: place, TabIndex: c.tabIndex, Scope: scope})
	}

	return placed
}

func TestATextChangeAsksForNoPlaceOfWhatTakesTheFocus(t *testing.T) {
	d := usualDocument(sheetText(focusSheet))
	said := dom.NewText("said")
	one, two := element(dom.Button, Text("one")), element(dom.Button, Text("two"))
	d.Body().Append(P(said), Div(one), Div(two))
	d.Layout(geom.V2(400, 300))
	d.retarget()

	said.SetText("a text that is longer")
	d.Layout(geom.V2(400, 300))
	d.retarget()
	targets := d.targets[d.flip]
	require.Len(t, targets, 2)
	for _, target := range targets {
		assert.Zero(t, target.Rect)
	}

	require.True(t, d.focus.Set(one, true))
	require.True(t, d.focusTowards(geom.V2(0, 1)))
	assert.Same(t, two, d.focused())
	assert.Equal(t, d.BorderBox(two), d.targets[d.flip][1].Rect)
}

func TestAMoveTowardsASideGoesWhereEveryPlaceKnownWouldSendIt(t *testing.T) {
	size := geom.V2(400, 300)
	sides := []geom.Vec2{geom.V2(1, 0), geom.V2(-1, 0), geom.V2(0, 1), geom.V2(0, -1)}
	classes := []string{"gone", "thin", "pushed", "port", "float", "turned"}
	moves := 0
	for seed := range uint64(20) {
		r := rand.New(rand.NewPCG(seed, 774))
		d := usualDocument(sheetText(focusSheet))
		var texts, blocks []*Node
		for i := range 12 {
			said := dom.NewText(fmt.Sprint("text ", i))
			block := Div(P(said), element(dom.Button, Text("a")), element(dom.Button, Text("b"), Attr("tabindex", "-1")))
			d.Body().Append(block)
			texts, blocks = append(texts, said), append(blocks, block)
		}
		dialog := element(dom.Dialog, element(dom.Button, Text("in")), element(dom.Button, Text("side")))
		d.Body().Append(dialog)

		for step := range 100 {
			block := blocks[r.IntN(len(blocks))]
			switch k := r.IntN(10); {
			case k < 4:
				texts[r.IntN(len(texts))].SetText(fmt.Sprint("text of ", r.IntN(1e6), " some words more"))
			case k < 7:
				turn(append(block.Children(), block)[r.IntN(4)], classes[r.IntN(len(classes))])
			case k == 7:
				block.Remove()
				d.Body().Append(block)
			case k == 8:
				dom.Data(block).SetScroll(geom.V2(0, float32(r.IntN(40))))
			case len(d.modals) == 0:
				d.ShowModal(dialog)
			default:
				d.Close(dialog, "")
			}
			d.Layout(size)
			d.retarget()
			d.trap()

			at := fmt.Sprintf("seed %d, step %d", seed, step)
			want := placedTargets(d)
			got := append([]control.Target[*Node]{}, d.targets[d.flip]...)
			for i := range got {
				got[i].Rect = d.BorderBox(got[i].Key)
			}
			require.Equal(t, len(want), len(got), at)
			for i := range want {
				require.Equal(t, want[i], got[i], at)
			}

			if len(want) == 0 {
				continue
			}
			from, side := want[r.IntN(len(want))].Key, sides[r.IntN(len(sides))]
			whole := d.focus
			whole.SetTargets(want)
			if !d.focus.Set(from, true) {
				continue
			}
			require.True(t, whole.Set(from, true), at)
			moved := whole.Move(side)
			require.Equal(t, moved, d.focusTowards(side), at)
			require.Same(t, whole.Key(), d.focused(), at)
			if moved {
				moves++
			}
		}
	}
	assert.Greater(t, moves, 500)
}

func turn(n *Node, class string) {
	if n.HasClass(class) {
		n.RemoveClass(class)

		return
	}
	n.AddClass(class)
}

// What takes the focus is asked its kind once, and again when an attribute changes it.
func TestATargetChangesItsKindWithItsAttributes(t *testing.T) {
	size := geom.V2(400, 300)
	first, second := Div(Attr("tabindex", "0"), Text("one")), Div(Attr("tabindex", "0"), Text("two"))
	list := Div(first, second)
	d := usualDocument(sheetText(focusSheet))
	d.Body().Append(list)
	order := func() []int {
		d.Layout(size)
		d.retarget()
		order := []int{}
		for _, target := range d.targets[d.flip] {
			order = append(order, target.TabIndex)
		}

		return order
	}
	require.Equal(t, []int{0, 0}, order())

	list.SetAttr("role", "tablist")
	first.SetAttr("role", "tab")
	second.SetAttr("role", "tab")
	second.SetAttr("aria-selected", "true")
	assert.Equal(t, []int{-1, 0}, order(), "the tab selected alone")

	list.SetAttr("role", "radiogroup")
	first.SetAttr("role", "radio")
	first.SetAttr("aria-checked", "true")
	second.SetAttr("role", "radio")
	assert.Equal(t, []int{0, -1}, order(), "the radio checked alone")

	first.RemoveAttr("role")
	second.RemoveAttr("role")
	assert.Equal(t, []int{0, 0}, order())
	require.Nil(t, d.focused())

	second.SetAttr("autofocus", "")
	order()
	assert.Same(t, second, d.focused())
}

func BenchmarkTheFocusOnAPageOfManyLinks(b *testing.B) {
	d := usualDocument(sheetText(focusSheet))
	for i := range 3000 {
		link := element(dom.A, Attr("href", "#"), Text(fmt.Sprint("link ", i)))
		d.Body().Append(Div(Div(Div(P(link)))))
	}
	d.Layout(geom.V2(400, 300))

	for b.Loop() {
		d.retarget()
	}
}
