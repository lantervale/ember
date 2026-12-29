package dom

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestACommentAsksNothingOfThePage holds that putting a comment in, changing it and taking it
// out restyle nothing and lay nothing out.
func TestACommentAsksNothingOfThePage(t *testing.T) {
	parent, child := NewElement(Div), NewElement(Span)
	parent.Append(child)
	comment := NewOfKind(KindComment, "", "a")
	clean(parent)
	parent.pipe.Changed = nil
	before := Changes()

	parent.Append(comment)
	parent.InsertBefore(comment, child)
	comment.SetText("b")
	comment.Remove()

	assert.Equal(t, before, Changes())
	assert.Zero(t, parent.pipe.Dirty)
	assert.Empty(t, parent.pipe.Changed)
}

func TestAnElementOfCommentsAloneIsEmpty(t *testing.T) {
	n := NewElement(Div)
	comment := NewOfKind(KindComment, "", "a")
	n.Append(comment)
	assert.True(t, StateOf(n).Has(Empty))

	n.Append(NewText("b"))
	assert.False(t, StateOf(n).Has(Empty))

	n.SetText("")
	assert.True(t, StateOf(n).Has(Empty))
}

// TestTheEngineIsGivenTheSameWithCommentsAsWithout makes the same changes, by chance, to an
// element and to one with comments among its children: whatever the engine reads of the two
// is alike.
func TestTheEngineIsGivenTheSameWithCommentsAsWithout(t *testing.T) {
	for seed := range uint64(40) {
		by := rand.New(rand.NewPCG(seed, 1))
		plain, mixed := NewElement(Div), NewElement(Div)
		twin := map[*Node]*Node{}

		for step := range 60 {
			made, same := NewElement(Span), NewElement(Span)
			twin[same] = made
			at := by.IntN(int(plain.count) + 1)
			switch choice := by.IntN(6); {
			case choice == 0 && plain.count > 0:
				at = by.IntN(int(plain.count))
				ChildAt(plain, at).Remove()
				ChildAt(mixed, at).Remove()
			case choice < 3:
				putAnywhere(mixed, NewOfKind(KindComment, "", "c"), by)
			case at == int(plain.count):
				plain.Append(made)
				mixed.Append(same)
			default:
				plain.InsertBefore(made, ChildAt(plain, at))
				mixed.InsertBefore(same, ChildAt(mixed, at))
			}

			requireAlike(t, plain, mixed, twin, seed, step)
		}
	}
}

func putAnywhere(n, node *Node, by *rand.Rand) {
	all := nodesOf(n)
	if at := by.IntN(len(all) + 1); at < len(all) {
		n.InsertBefore(node, all[at])

		return
	}

	n.Append(node)
}

func nodesOf(n *Node) []*Node {
	var all []*Node
	for c := FirstNode(n); c != nil; c = NextNode(c) {
		all = append(all, c)
	}

	return all
}

func requireAlike(t *testing.T, plain, mixed *Node, twin map[*Node]*Node, seed uint64, step int) {
	t.Helper()
	read := slices.Collect(ChildrenOf(mixed))
	want := plain.Children()
	require.Len(t, read, len(want), "seed %d, step %d", seed, step)
	require.Equal(t, ChildCount(plain), ChildCount(mixed), "seed %d, step %d", seed, step)
	require.Equal(t, plain.pipe.FirstMoved, mixed.pipe.FirstMoved, "seed %d, step %d", seed, step)
	require.Equal(t, plain.state, mixed.state, "seed %d, step %d", seed, step)

	for i, c := range read {
		require.Same(t, want[i], twin[c], "seed %d, step %d, child %d", seed, step, i)
		require.Equal(t, i, PlaceOf(c), "seed %d, step %d", seed, step)
		require.Same(t, c, ChildAt(mixed, i), "seed %d, step %d", seed, step)
		require.Same(t, twin[PreviousSibling(c)], PreviousSibling(want[i]), "seed %d, step %d", seed, step)
	}

	var backwards []*Node
	for c := LastNode(mixed); c != nil; c = PreviousNode(c) {
		backwards = append(backwards, c)
	}
	slices.Reverse(backwards)
	require.Equal(t, nodesOf(mixed), backwards, "seed %d, step %d", seed, step)
}
