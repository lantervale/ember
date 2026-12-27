package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// randomTree builds a tree of blocks with random margins, floats, positions and clears
// from seed, as engine-core's probe on #774 did, and gives a step that makes the next
// random change to it: a restyle, a text of another length, a subtree appended, a float
// or a positioned element made plain.
func randomTree(seed int64) (*dom.Node, func()) {
	rng := rand.New(rand.NewSource(seed))
	var all []*dom.Node
	style := func(st *computed.Computed) {
		st.Display = computed.Block
		m := func() computed.Length { return computed.Px(float32(rng.Intn(5)*5 - 5)) }
		st.Margin.Top, st.Margin.Bottom = m(), m()
		st.Float, st.Position, st.Clear = computed.FloatNone, computed.Static, computed.ClearNone
		switch rng.Intn(14) {
		case 0:
			st.Float = computed.FloatLeft
			st.Size.Width = computed.Px(50)
		case 1:
			st.Position = computed.Absolute
		case 2:
			st.Position = computed.Relative
		case 3:
			st.Clear = computed.ClearBoth
		}
	}
	var build func(d int) *dom.Node
	build = func(d int) *dom.Node {
		var kids []*dom.Node
		if d == 0 || rng.Intn(3) == 0 {
			if rng.Intn(4) > 0 {
				kids = append(kids, text("some words of prose to wrap over lines "+fmt.Sprint(rng.Intn(100))))
			}
		} else {
			for range 1 + rng.Intn(5) {
				kids = append(kids, build(d-1))
			}
		}
		n := el(dom.Div, style, kids...)
		all = append(all, n)
		return n
	}
	root := el(dom.Div, block, build(2), build(3), build(2))
	built := len(all)
	step := func() {
		n := all[rng.Intn(built)]
		switch rng.Intn(4) {
		case 0:
			restyle(n, style)
		case 1:
			if k := n.Children(); len(k) == 1 && k[0].IsText() {
				k[0].SetText("changed to words of another length " + fmt.Sprint(rng.Intn(1e6), rng.Intn(1e6)))
			}
		case 2:
			n.Append(build(1))
		case 3:
			restyle(n, func(st *computed.Computed) { st.Float = computed.FloatNone; st.Position = computed.Static })
		}
	}
	return root, step
}

// drawn is where every box and line of tr is drawn, one a line.
func drawn(tr *box.Tree) string {
	out := ""
	var walk func(b *box.Box)
	walk = func(b *box.Box) {
		r := b.Rect()
		if len(b.Lines) == 0 {
			out += fmt.Sprint(b.Kind, r, b.Content, "\n")
		}
		for _, l := range b.Lines {
			at := l.Rect
			at.X += r.X
			at.Y += r.Y
			out += fmt.Sprint(l.Text, at, "\n")
		}
		for _, c := range b.Children {
			walk(c)
		}
	}
	walk(tr.Root)
	return out
}

// keptMatchesFresh lays seed's tree out kept through steps changes, each against a
// fresh layout of the same tree.
func keptMatchesFresh(t *testing.T, seed int64, steps int) {
	t.Helper()
	root, step := randomTree(seed)
	var r Retained
	layKept(&r, root, 200)
	for s := range steps {
		step()
		kept, fresh := drawn(layKept(&r, root, 200)), drawn(lay(root, 200))
		if kept != fresh {
			t.Fatalf("seed %d, step %d: the kept layout is not the fresh one\nkept:\n%s\nfresh:\n%s", seed, s, kept, fresh)
		}
	}
}

// TestAKeptLayoutHoldsAmongRandomFloats is engine-core's probe (#1505): random
// block trees with floats, eight random changes each, kept against fresh. 400 trees
// a run; EMBER_LAYOUT_TREES raises it, 3,000 took 90 s on a Mac Studio.
func TestAKeptLayoutHoldsAmongRandomFloats(t *testing.T) {
	trees := 400
	if v, err := strconv.Atoi(os.Getenv("EMBER_LAYOUT_TREES")); err == nil && v > 0 {
		trees = v
	}
	for seed := range int64(trees) {
		keptMatchesFresh(t, seed, 8)
	}
}

// TestTheTreesThatCaughtAKeptLayoutOut are the seeds of #1505 reduced to a cause each,
// kept where the probe's first trees would not reach them.
func TestTheTreesThatCaughtAKeptLayoutOut(t *testing.T) {
	for _, c := range []struct {
		seed int64
		what string
	}{
		{28, "a block from the cache before a cleared one: the context's move it made must be replayed"},
		{45, "a size measured beside two floats, reused beside one: the size cache keys on the floats seen"},
		{88, "a float ending at a block's top is among the floats it sees, as its lines go round it"},
		{1845, "a float still moving with the margins forces clearance from its bottom, above the block too"},
		{3958, "a block whose margins collapse through its top reads floats from above its top"},
		{7117, "a float ending exactly at a block's top is one its cleared child reads, not none"},
		{74, "an element appended inside an absolutely positioned child that holds floats"},
		{103, "a restyle under floats"},
		{121, "a restyle under floats"},
	} {
		t.Run(fmt.Sprint("seed ", c.seed), func(t *testing.T) {
			t.Log(c.what)
			keptMatchesFresh(t, c.seed, 8)
		})
	}
}

func TestAFloatThatComesAndGoesLeavesAKeptLayoutFresh(t *testing.T) {
	f := el(dom.Div, float(computed.FloatNone, 60, 40))
	p := el(dom.P, block, text("one two three four five six seven eight nine ten eleven"))
	q := el(dom.P, block, text("one two three four five six seven eight nine ten eleven"))
	root := el(dom.Div, block, f, el(dom.Div, block, p, q))
	var r Retained
	for i, side := range []computed.Float{computed.FloatNone, computed.FloatLeft, computed.FloatNone, computed.FloatLeft} {
		restyle(f, func(st *computed.Computed) { st.Float = side })
		kept := boxes(layKept(&r, root, 200))
		require.Equal(t, boxes(lay(root, 200)), kept, "step %d", i)
	}
}

func TestASizeCacheEntryHoldsAmongTheFloatsItWasMeasuredAmong(t *testing.T) {
	var c cache
	in := input{run: computeSize, sizing: inherentSize, axis: axisBoth}
	beside := newRootContext()
	beside.bfc.floats.width = 200
	beside.place(size{50, 50}, 0, floatLeft, computed.ClearNone, false)
	beside.y = 10
	c.store(in, sizeOutput(size{200, 50}), floatsView{ctx: *beside, among: true})

	_, among := c.get(in, floatsView{})
	got, ok := c.get(in, floatsView{ctx: *beside, among: true})

	assert.False(t, among, "measured beside a float, it says nothing of the block among none")
	assert.True(t, ok)
	assert.Equal(t, float32(50), got.size.h)
}

func TestAFloatEndingAtTheBlocksTopIsSeenAsOne(t *testing.T) {
	c := newRootContext()
	c.bfc.floats.width = 200
	c.place(size{50, 50}, 0, floatLeft, computed.ClearNone, false)
	c.y = 50

	at := c.seenFrom(-5)
	c.y = 60
	past := c.seenFrom(-5)

	assert.True(t, at.cleared[0], "a child placed above the top by its margins clears it")
	assert.Equal(t, float32(0), at.clears[0])
	assert.False(t, past.cleared[0])
	assert.False(t, at.same(past))
}

func TestABlockReachingAboveItsTopSeesTheFloatsThere(t *testing.T) {
	c := newRootContext()
	c.bfc.floats.width = 200
	c.place(size{50, 50}, 0, floatLeft, computed.ClearNone, false)
	c.y = 60

	below := c.seenFrom(0)
	above := c.seenFrom(-20)

	assert.Empty(t, below.segments, "the float ends above the block's top")
	require.Len(t, above.segments, 1, "its content, reaching 20 above, is beside the float")
	assert.Equal(t, float32(-10), above.segments[0].bottom, "measured from the block's top")
	assert.False(t, below.same(above))
}
