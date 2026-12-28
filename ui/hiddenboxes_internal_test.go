package ui

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/style"
)

func TestALinkInABlockThatHidesTakesNoFocus(t *testing.T) {
	size := geom.V2(400, 300)
	for name, held := range map[string]func() []Arg{
		"text":              func() []Arg { return []Arg{Text("go")} },
		"a block":           func() []Arg { return []Arg{Text("go "), Div(Text("there"))} },
		"a button":          func() []Arg { return []Arg{element(dom.Button, Text("go"))} },
		"a button of links": func() []Arg { return []Arg{element(dom.Button, Span(Div(Text("go"))))} },
	} {
		d := usualDocument(sheetText(`.none { display: none }`))
		link := element(dom.A, append(held(), Attr("href", "#"))...)
		menu := Div(Div(link))
		d.Body().Append(menu)
		d.Layout(size)
		d.retarget()
		shown, place := len(d.targets[d.flip]), link.Box()
		require.NotZero(t, shown, name)

		menu.AddClass("none")
		d.Layout(size)
		d.retarget()
		assert.Empty(t, d.targets[d.flip], name)

		menu.RemoveClass("none")
		d.Layout(size)
		d.retarget()
		assert.Len(t, d.targets[d.flip], shown, name)
		assert.Equal(t, place, link.Box(), name)
	}
}

// TestWhatIsHiddenHasNoWidth hides and shows elements of random pages, of which the last
// three seeds each found an old box left behind.
func TestWhatIsHiddenHasNoWidth(t *testing.T) {
	const sheet = `
		.gone { display: none; }
		.inline { display: inline-block; }
		.contents { display: contents; }
		.flex { display: flex; }
		.float { float: left; }
		.out { position: absolute; }
		.pair { columns: 2; }
	`
	size := geom.V2(400, 300)
	classes := []string{"gone", "gone", "gone", "inline", "contents", "flex", "float", "out", "pair"}
	hidden := 0
	for _, seed := range []uint64{0, 1, 2, 17, 89, 159} {
		r := rand.New(rand.NewPCG(seed, 1694))
		d := usualDocument(sheetText(sheet))
		var all []*Node
		var grown func(depth int) *Node
		grown = func(depth int) *Node {
			args := []Arg{Text(fmt.Sprint("some words ", len(all), " "))}
			if depth > 0 {
				for range 2 + r.IntN(2) {
					args = append(args, grown(depth-1))
				}
			}
			tags := []dom.Tag{dom.Div, dom.Div, dom.A, dom.Span, dom.Button}
			n := element(tags[r.IntN(len(tags))], args...)
			all = append(all, n)

			return n
		}
		d.Body().Append(grown(3))

		for step := range 60 {
			for range 1 + r.IntN(2) {
				turn(all[r.IntN(len(all))], classes[r.IntN(len(classes))])
			}
			d.Layout(size)
			for i, n := range all {
				place := n.Box()
				require.Equal(t, place.W > 0, hasWidth(n), "seed %d, step %d, element %d", seed, step, i)
				if place == (geom.Rect{}) {
					hidden++
				}
			}
		}
	}
	assert.Greater(t, hidden, 500)
}

// wideInOn is the style of an element that is wider in one that is on.
func wideInOn() Arg {
	return BaseStyle(style.New(
		style.When(
			style.Parent(style.Attribute("data-on", "")),
			style.PaddingLeft(style.Px(9)),
		),
	))
}

// smallTable is a table with a caption and two bodies, its cells holding what held makes.
// Its caption holds a text alone: an absolute element there does not show (#1752).
func smallTable(held func() *Node) *Node {
	part := func(tag dom.Tag, inside ...Arg) *Node {
		made := element(tag, inside...)
		wideInOn().Apply(made)

		return made
	}
	row := func() *Node {
		return part(dom.Tr, part(dom.Td, held()), part(dom.Td, Text("beside")))
	}

	return part(
		dom.Table,
		part(dom.Caption, element(dom.Span, Text("a table"), wideInOn())),
		part(dom.Tbody, row(), row()),
		part(dom.Tbody, row()),
	)
}

// partsOf are the table and its parts: what its cells hold is known already.
func partsOf(table *Node) []*Node {
	var parts []*Node
	table.Walk(func(n *Node) bool {
		if isTablePart(n) {
			parts = append(parts, n)
		}

		return true
	})

	return parts
}

// isTablePart reports what the random pages only hide and show: a part that takes another
// display leaves cells of an old width, whatever hides (#1702).
func isTablePart(n *Node) bool {
	switch n.Tag() { //nolint:exhaustive // the parts smallTable makes
	case dom.Table, dom.Caption, dom.Tbody, dom.Tr, dom.Td:
		return true
	}

	return false
}

func turnOn(n *Node) {
	if _, on := n.Attr("data-on"); on {
		n.RemoveAttr("data-on")
	} else {
		n.SetAttr("data-on", "")
	}
}

// alike is n as a new page would have it, with all under it.
func alike(n *Node) *Node {
	if n.IsText() {
		return dom.NewText(n.Text())
	}
	made := element(n.Tag(), Class(n.Classes()...), wideInOn())
	if on, set := n.Attr("data-on"); set {
		made.SetAttr("data-on", on)
	}
	for _, c := range n.Children() {
		made.Append(alike(c))
	}

	return made
}

// TestAPageWhosePartsHideAndShowIsLaidOutAsAFreshOne hides and shows elements of random
// pages, some of them asked for their style in between: what shows stands where it does on
// the same page made at once, and what stands in a hidden part has no box and no style.
func TestAPageWhosePartsHideAndShowIsLaidOutAsAFreshOne(t *testing.T) {
	const sheet = `
		.gone { display: none; }
		.inline { display: inline-block; }
		.flex { display: flex; }
		.out { position: absolute; }
		.pair { columns: 2; }
		.mark::before { content: "* "; }
	`
	size := geom.V2(400, 300)
	classes := []string{"gone", "gone", "gone", "inline", "flex", "out", "pair", "mark"}
	inside := 0
	for seed := range uint64(20) {
		r := rand.New(rand.NewPCG(seed, 1729))
		d := usualDocument(sheetText(sheet))
		var all []*Node
		var grown func(depth int) *Node
		grown = func(depth int) *Node {
			tags := []dom.Tag{dom.Div, dom.Div, dom.Span, dom.Li}
			n := element(tags[r.IntN(len(tags))], Text(fmt.Sprint("word ", len(all), " ")), wideInOn())
			all = append(all, n)
			for range depth {
				n.Append(grown(depth - 1))
			}
			if depth == 2 {
				table := smallTable(func() *Node { return grown(1) })
				all = append(all, partsOf(table)...)
				n.Append(table)
			}

			return n
		}
		page := grown(4)
		d.Body().Append(page)

		for step := range 40 {
			for range 1 + r.IntN(3) {
				turned := all[r.IntN(len(all))]
				if class := classes[r.IntN(len(classes))]; class == "gone" || !isTablePart(turned) {
					turn(turned, class)
				}
				if r.IntN(2) == 0 {
					turned = all[r.IntN(len(all))]
				}
				turnOn(turned)
			}
			if i := slices.IndexFunc(all, func(n *Node) bool { return n.HasClass("gone") }); i >= 0 && r.IntN(3) == 0 {
				all[i].RemoveClass("gone")
				turnOn(all[i])
			}
			d.Layout(size)
			for _, n := range all {
				require.NotNil(t, d.trans.Element(n).Style())
			}

			fresh := usualDocument(sheetText(sheet))
			like := alike(page)
			fresh.Body().Append(like)
			fresh.Layout(size)
			var want []*Node
			like.Walk(func(n *Node) bool {
				want = append(want, n)

				return true
			})
			i := 0
			page.Walk(func(n *Node) bool {
				at := fmt.Sprintf("seed %d, step %d, node %d of %v", seed, step, i, n.Classes())
				require.Equal(t, want[i].Box(), n.Box(), at)
				if dom.Data(want[i]).Style == nil {
					inside++
					require.Nil(t, dom.Data(n).Style, at)
					require.Nil(t, dom.Data(n).Placed, at)
					require.Nil(t, d.tree.Of[n], at)
				}
				i++

				return true
			})
		}
	}
	assert.Greater(t, inside, 500)
}
