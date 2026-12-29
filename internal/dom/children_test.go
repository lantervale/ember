package dom_test

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/dom"
)

// TestChildrenAreLinkedAsTheyWereChanged puts nodes in two parents, takes them out and
// moves them from one to the other, against two plain slices.
func TestChildrenAreLinkedAsTheyWereChanged(t *testing.T) {
	t.Parallel()
	for seed := range uint64(20) {
		r := rand.New(rand.NewPCG(seed, 1656))
		parents := [2]*dom.Node{dom.NewElement(dom.Div), dom.NewElement(dom.Div)}
		want := [2][]*dom.Node{}
		nodes := make([]*dom.Node, 12)
		for i := range nodes {
			nodes[i] = dom.NewElement(dom.Span)
		}
		for range 200 {
			at, node := r.IntN(2), nodes[r.IntN(len(nodes))]
			if place := r.IntN(12); place < len(want[at]) && want[at][place] != node {
				before := want[at][place]
				parents[at].InsertBefore(node, before)
				for i := range want {
					want[i] = slices.DeleteFunc(want[i], func(n *dom.Node) bool { return n == node })
				}
				want[at] = slices.Insert(want[at], slices.Index(want[at], before), node)
				for i, p := range parents {
					requireLinked(t, p, want[i])
				}

				continue
			}
			for i := range want {
				want[i] = slices.DeleteFunc(want[i], func(n *dom.Node) bool { return n == node })
			}
			if r.IntN(3) == 0 {
				if p := node.Parent(); p != nil {
					node.Remove()
				}
			} else {
				parents[at].Append(node)
				want[at] = append(want[at], node)
			}
			for i, p := range parents {
				requireLinked(t, p, want[i])
			}
		}
	}
}

func requireLinked(t *testing.T, p *dom.Node, want []*dom.Node) {
	t.Helper()
	require.Equal(t, len(want), dom.ChildCount(p))
	if len(want) == 0 {
		require.Empty(t, p.Children())
		require.Nil(t, dom.FirstChild(p))
		require.Nil(t, dom.LastChild(p))

		return
	}

	require.Equal(t, want, p.Children())
	require.Equal(t, want, slices.Collect(dom.ChildrenOf(p)))
	require.Same(t, want[0], dom.FirstChild(p))
	require.Same(t, want[len(want)-1], dom.LastChild(p))
	require.Nil(t, dom.PreviousSibling(want[0]))
	require.Nil(t, dom.NextSibling(want[len(want)-1]))
	for i, c := range want {
		require.Same(t, p, c.Parent())
		require.Equal(t, i, dom.PlaceOf(c))
		require.Same(t, c, dom.ChildAt(p, i))
		if i > 0 {
			require.Same(t, want[i-1], dom.PreviousSibling(c))
			require.Same(t, c, dom.NextSibling(want[i-1]))
		}
	}
	require.Nil(t, dom.ChildAt(p, len(want)))
}

func TestAProgramMayChangeTheSliceOfTheChildren(t *testing.T) {
	t.Parallel()
	list, first, second := dom.NewElement(dom.Ul), dom.NewElement(dom.Li), dom.NewElement(dom.Li)
	list.Append(first, second)

	slices.Reverse(list.Children())

	assert.Equal(t, []*dom.Node{first, second}, list.Children())
}

func TestANodeIsEmptiedByALoopOverItsChildren(t *testing.T) {
	t.Parallel()
	list := dom.NewElement(dom.Ul)
	for range 5 {
		list.Append(dom.NewElement(dom.Li))
	}

	for _, c := range list.Children() {
		c.Remove()
	}

	assert.Empty(t, list.Children())
}

func TestAChildMayBeTakenOutWhileTheChildrenAreGoneThrough(t *testing.T) {
	t.Parallel()
	list := dom.NewElement(dom.Ul)
	for range 5 {
		list.Append(dom.NewElement(dom.Li))
	}

	for c := range dom.ChildrenOf(list) {
		c.Remove()
	}

	assert.Empty(t, list.Children())
}

func TestWhatANodeCarriesIsNoneOfItsChildren(t *testing.T) {
	t.Parallel()
	n, child, tip := dom.NewElement(dom.Div), dom.NewElement(dom.Div), dom.NewElement(dom.Div)
	n.Append(child)

	dom.Carry(n, tip)

	assert.False(t, dom.IsChild(tip))
	assert.Equal(t, -1, dom.PlaceOf(tip))
	assert.Nil(t, dom.NextSibling(tip))
	assert.Nil(t, dom.PreviousSibling(tip))
	assert.Nil(t, dom.NextSibling(child))
	tip.Remove()
	assert.Equal(t, []*dom.Node{tip}, dom.Carried(n), "Remove takes a child alone")
}

func TestInsertBeforePutsANodeExactlyThere(t *testing.T) {
	t.Parallel()
	table, row, first := dom.NewElement(dom.Table), dom.NewElement(dom.Tr), dom.NewElement(dom.Caption)
	table.Append(first)

	table.InsertBefore(row, first)
	assert.Equal(t, []*dom.Node{row, first}, table.Children(), "with no tbody round it")

	dom.Data(table).Dirty = 0
	table.InsertBefore(row, first)
	table.InsertBefore(row, row)
	assert.Equal(t, []*dom.Node{row, first}, table.Children())
	assert.Zero(t, dom.Data(table).Dirty, "it stood there")
}

func TestInsertBeforeSaysWhatIsWrong(t *testing.T) {
	t.Parallel()
	page, list := dom.NewElement(dom.Main), dom.NewElement(dom.Ul)
	item, other := dom.NewElement(dom.Li), dom.NewElement(dom.P)
	page.Append(list)
	list.Append(item)

	for _, wrong := range []struct {
		node, before *dom.Node
		said         string
	}{
		{nil, item, "the node is nil"},
		{list, item, "the node is that ul itself"},
		{page, item, "the node is a main that holds it"},
		{other, nil, "the node to insert before is nil"},
		{item, other, "a li is to go before a p that is none of its children"},
	} {
		assert.PanicsWithValue(t, "ui: InsertBefore in a ul: "+wrong.said, func() {
			list.InsertBefore(wrong.node, wrong.before)
		})
	}
	assert.Equal(t, []*dom.Node{item}, list.Children(), "nothing moved")
}

func TestDescendantsAreInTheOrderOfThePage(t *testing.T) {
	t.Parallel()
	page, list := dom.NewElement(dom.Main), dom.NewElement(dom.Ul)
	one, two := dom.NewElement(dom.Li), dom.NewElement(dom.Li)
	text, last := dom.NewText("one"), dom.NewElement(dom.P)
	one.Append(text)
	list.Append(one, two)
	page.Append(list, last)

	assert.Equal(t, []*dom.Node{list, one, text, two, last}, slices.Collect(page.Descendants()))

	for n := range page.Descendants() {
		assert.Same(t, list, n)

		break
	}
}

// TestAWalkGoesOnWhateverTheProgramTakesOut has a program take nodes out as it stands at b,
// of a page a, b(b1, b2), c, d.
func TestAWalkGoesOnWhateverTheProgramTakesOut(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		takenOut []string
		want     []string
	}{
		"nothing":                     {nil, []string{"a", "b", "b1", "b2", "c", "d"}},
		"the node it stands at":       {[]string{"b"}, []string{"a", "b", "c", "d"}},
		"the next one":                {[]string{"c"}, []string{"a", "b", "b1", "b2", "d"}},
		"it and the next":             {[]string{"b", "c"}, []string{"a", "b", "d"}},
		"it, both beside it":          {[]string{"a", "b", "c"}, []string{"a", "b", "d"}},
		"the first of what it holds":  {[]string{"b1"}, []string{"a", "b", "b2", "c", "d"}},
		"all but the last":            {[]string{"a", "b", "b1", "b2", "c"}, []string{"a", "b", "d"}},
		"what holds them, with a, b…": {[]string{"list"}, []string{"a", "b"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			nodes := map[string]*dom.Node{}
			made := func(id string, held ...*dom.Node) *dom.Node {
				n := dom.NewElement(dom.Div)
				n.SetAttr("id", id)
				n.Append(held...)
				nodes[id] = n

				return n
			}
			list := made("list", made("a"), made("b", made("b1"), made("b2")), made("c"), made("d"))
			page := dom.NewElement(dom.Main)
			page.Append(list)

			var seen []string
			for n := range page.Descendants() {
				if n == list {
					continue
				}
				seen = append(seen, n.ID())
				if n == nodes["b"] {
					for _, id := range tt.takenOut {
						nodes[id].Remove()
					}
				}
			}

			assert.Equal(t, tt.want, seen)
		})
	}
}

func TestAWalkMayPutNodesInAndMoveThem(t *testing.T) {
	t.Parallel()
	page, first, second := dom.NewElement(dom.Main), dom.NewElement(dom.Div), dom.NewElement(dom.Div)
	page.Append(first, second)

	steps := 0
	for n := range page.Descendants() {
		steps++
		page.Append(dom.NewElement(dom.P))
		if n == first {
			second.Append(first)
		}
	}

	assert.Equal(t, 3, steps, "first, second, and first again where it went: never without end")
}

func TestByIDLooksInWhatANodeHolds(t *testing.T) {
	t.Parallel()
	page, list, item := dom.NewElement(dom.Main), dom.NewElement(dom.Ul), dom.NewElement(dom.Li)
	list.Append(item)
	page.Append(dom.NewText("before"), dom.NewElement(dom.P), list)
	list.SetAttr("id", "list")
	item.SetAttr("id", "item")

	assert.Same(t, item, page.ByID("item"))
	assert.Same(t, list, page.ByID("list"))
	assert.Nil(t, list.ByID("list"), "not the node itself")
	assert.Nil(t, page.ByID("none"))
	assert.Nil(t, page.ByID(""), "a node without an id has none to find")
}

func TestRemoveTakesANodeOutWithAllItHolds(t *testing.T) {
	t.Parallel()
	page, list, item := dom.NewElement(dom.Main), dom.NewElement(dom.Ul), dom.NewElement(dom.Li)
	list.Append(item)
	page.Append(list)

	list.Remove()
	assert.Empty(t, page.Children())
	assert.Nil(t, list.Parent())
	assert.Equal(t, []*dom.Node{item}, list.Children())

	list.Remove()
	assert.Nil(t, list.Parent(), "it had none: nothing happens")

	page.Append(list)
	assert.Equal(t, []*dom.Node{list}, page.Children(), "put back")
}
