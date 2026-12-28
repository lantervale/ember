package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"fmt"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// A family of random trees: a tree of blocks from a seed, every element of it, and a
// step that makes the next random change and gives the width to lay out at.
type treeFamily struct {
	name  string
	build func(seed int64) (root *dom.Node, all []*dom.Node, step func() float32)
}

// plainTrees are engine-core's probe on #774: small margins, left floats, positioned
// elements and clears, laid out 200 wide. A change is a restyle, a text of another
// length, a subtree appended, a float or a positioned element made plain.
//
//nolint:gochecknoglobals // a test's table
var plainTrees = treeFamily{name: "plain", build: func(seed int64) (*dom.Node, []*dom.Node, func() float32) {
	rng := rand.New(rand.NewSource(seed))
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
	root, all, change := growing(rng, style)
	built := slices.Clone(*all)
	step := func() float32 {
		change(built)
		return 200
	}

	return root, built, step
}}

// richTrees are engine-core's second probe: margins to 32 each way, a little padding,
// fixed heights, right floats, one-sided clears and overflow: hidden, the width changing
// now and then. A change may fall on an element appended before.
//
//nolint:gochecknoglobals // a test's table
var richTrees = treeFamily{name: "rich", build: func(seed int64) (*dom.Node, []*dom.Node, func() float32) {
	rng := rand.New(rand.NewSource(seed + 900000))
	style := func(st *computed.Computed) {
		st.Display = computed.Block
		m := func() computed.Length { return computed.Px(float32(rng.Intn(9)*8 - 32)) }
		st.Margin.Top, st.Margin.Bottom = m(), m()
		st.Padding.Top, st.Size.Height, st.Size.Width = computed.Px(0), computed.Length{}, computed.Length{}
		st.Overflow = computed.Size[computed.Overflow]{}
		if rng.Intn(4) == 0 {
			st.Padding.Top = computed.Px(float32(rng.Intn(4)))
		}
		if rng.Intn(8) == 0 {
			st.Size.Height = computed.Px(float32(rng.Intn(3) * 10))
		}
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
		case 4:
			st.Float = computed.FloatRight
			st.Size.Width = computed.Px(70)
		case 5:
			st.Clear = computed.ClearLeft
		case 6:
			st.Clear = computed.ClearRight
		case 7:
			st.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
		}
	}
	root, all, change := growing(rng, style)
	width := float32(200)
	step := func() float32 {
		if rng.Intn(4) == 0 {
			width = float32(120 + 40*rng.Intn(5))
		}
		change(*all)
		return width
	}

	return root, *all, step
}}

// insetTrees are the rich trees with insets: a relative element is moved by an inset too,
// and keeps it when a change makes it absolute, placed by it then (#1594). engine-core's
// generator.
//
//nolint:gochecknoglobals // a test's table
var insetTrees = treeFamily{name: "inset", build: func(seed int64) (*dom.Node, []*dom.Node, func() float32) {
	rng := rand.New(rand.NewSource(seed + 7000000))
	style := func(st *computed.Computed) {
		st.Display = computed.Block
		m := func() computed.Length { return computed.Px(float32(rng.Intn(9)*8 - 32)) }
		st.Margin.Top, st.Margin.Bottom = m(), m()
		st.Padding.Top, st.Size.Height, st.Size.Width = computed.Px(0), computed.Length{}, computed.Length{}
		st.Overflow = computed.Size[computed.Overflow]{}
		if rng.Intn(4) == 0 {
			st.Padding.Top = computed.Px(float32(rng.Intn(4)))
		}
		if rng.Intn(8) == 0 {
			st.Size.Height = computed.Px(float32(rng.Intn(3) * 10))
		}
		st.Float, st.Position, st.Clear = computed.FloatNone, computed.Static, computed.ClearNone
		switch rng.Intn(14) {
		case 0:
			st.Float = computed.FloatLeft
			st.Size.Width = computed.Px(50)
		case 1:
			st.Position = computed.Absolute
		case 2:
			st.Position = computed.Relative
			st.Inset.Top = computed.Px(float32(rng.Intn(9)*20 - 80))
		case 3:
			st.Clear = computed.ClearBoth
		case 4:
			st.Float = computed.FloatRight
			st.Size.Width = computed.Px(70)
		case 5:
			st.Clear = computed.ClearLeft
		case 6:
			st.Clear = computed.ClearRight
		case 7:
			st.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
		}
	}
	root, all, change := growing(rng, style)
	width := float32(200)
	step := func() float32 {
		if rng.Intn(4) == 0 {
			width = float32(120 + 40*rng.Intn(5))
		}
		change(*all)
		return width
	}

	return root, *all, step
}}

// pinnedTrees are the rich trees with boxes pinned by an inset: an absolute element with
// top, bottom, left or right set, placed by its containing block wherever its parent stands,
// and a relative one moved by an inset (#1594, #1607).
//
//nolint:gochecknoglobals // a test's table
var pinnedTrees = treeFamily{name: "pinned", build: func(seed int64) (*dom.Node, []*dom.Node, func() float32) {
	rng := rand.New(rand.NewSource(seed + 9000000))
	style := func(st *computed.Computed) {
		st.Display = computed.Block
		m := func() computed.Length { return computed.Px(float32(rng.Intn(9)*8 - 32)) }
		st.Margin.Top, st.Margin.Bottom = m(), m()
		st.Padding.Top, st.Size.Height, st.Size.Width = computed.Px(0), computed.Length{}, computed.Length{}
		st.Overflow = computed.Size[computed.Overflow]{}
		st.Inset = computed.Sides[computed.Length]{}
		if rng.Intn(4) == 0 {
			st.Padding.Top = computed.Px(float32(rng.Intn(4)))
		}
		if rng.Intn(8) == 0 {
			st.Size.Height = computed.Px(float32(rng.Intn(3) * 10))
		}
		st.Float, st.Position, st.Clear = computed.FloatNone, computed.Static, computed.ClearNone
		switch rng.Intn(14) {
		case 0:
			st.Float = computed.FloatLeft
			st.Size.Width = computed.Px(50)
		case 1:
			st.Position = computed.Absolute
			st.Size.Width, st.Size.Height = computed.Px(30), computed.Px(10)
			inset := computed.Px(float32(rng.Intn(5) * 20))
			switch rng.Intn(4) {
			case 0:
				st.Inset.Top = inset
			case 1:
				st.Inset.Bottom = inset
			case 2:
				st.Inset.Left = inset
			case 3:
				st.Inset.Right = inset
			}
		case 2:
			st.Position = computed.Relative
			st.Inset.Top = computed.Px(float32(rng.Intn(9)*20 - 80))
		case 3:
			st.Clear = computed.ClearBoth
		case 4:
			st.Float = computed.FloatRight
			st.Size.Width = computed.Px(70)
		case 5:
			st.Clear = computed.ClearLeft
		case 6:
			st.Clear = computed.ClearRight
		case 7:
			st.Overflow = computed.Size[computed.Overflow]{Width: computed.Hidden, Height: computed.Hidden}
		case 8:
			st.Position = computed.Relative
		}
	}
	root, all, change := growing(rng, style)
	width := float32(200)
	step := func() float32 {
		if rng.Intn(4) == 0 {
			width = float32(120 + 40*rng.Intn(5))
		}
		change(*all)
		return width
	}

	return root, *all, step
}}

// growing builds the tree of a family from rng, each element styled by style, and
// gives a change on one of the elements given: the first family changes those built,
// the second every element there is, appended ones too.
func growing(rng *rand.Rand, style func(*computed.Computed)) (*dom.Node, *[]*dom.Node, func([]*dom.Node)) {
	all := &[]*dom.Node{}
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
		*all = append(*all, n)
		return n
	}
	root := el(dom.Div, block, build(2), build(3), build(2))
	change := func(among []*dom.Node) {
		n := among[rng.Intn(len(among))]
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

	return root, all, change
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

// keptMatchesFresh lays seed's tree of the family out kept through steps changes, each
// against a fresh layout of the same tree.
// keptMatchesFresh lays a tree of the family out kept and fresh through eight changes.
func keptMatchesFresh(t *testing.T, family treeFamily, seed int64) {
	t.Helper()
	const steps = 8
	root, _, step := family.build(seed)
	var r Retained
	layKept(&r, root, 200)
	for s := range steps {
		width := step()
		kept, fresh := drawn(layKept(&r, root, width)), drawn(lay(root, width))
		if kept != fresh {
			t.Fatalf("%s tree %d, step %d: the kept layout is not the fresh one; "+
				"EMBER_LAYOUT_SHRINK=%s:%d cuts it down\nkept:\n%s\nfresh:\n%s",
				family.name, seed, s, family.name, seed, kept, fresh)
		}
	}
}

// trees is how many trees of a family a run lays out: 400, or EMBER_LAYOUT_TREES.
func trees() int {
	if v, err := strconv.Atoi(os.Getenv("EMBER_LAYOUT_TREES")); err == nil && v > 0 {
		return v
	}

	return 400
}

// TestAKeptLayoutHoldsAmongRandomFloats is engine-core's probe (#1505): random trees of
// blocks with floats, eight random changes each, kept against fresh. 20,000 of each
// family took three minutes on a Mac Studio, 0 differing.
func TestAKeptLayoutHoldsAmongRandomFloats(t *testing.T) {
	for seed := range int64(trees()) {
		keptMatchesFresh(t, plainTrees, seed)
	}
}

func TestAKeptLayoutHoldsAmongRicherTrees(t *testing.T) {
	for seed := range int64(trees()) {
		keptMatchesFresh(t, richTrees, seed)
	}
}

func TestAKeptLayoutHoldsAmongInsets(t *testing.T) {
	for seed := range int64(trees()) {
		keptMatchesFresh(t, insetTrees, seed)
	}
}

func TestAKeptLayoutHoldsAmongPinnedBoxes(t *testing.T) {
	for seed := range int64(trees()) {
		keptMatchesFresh(t, pinnedTrees, seed)
	}
}

// TestTheTreesThatCaughtAKeptLayoutOut are the seeds of #1505 reduced to a cause each,
// kept where the first trees of a run would not reach them.
func TestTheTreesThatCaughtAKeptLayoutOut(t *testing.T) {
	for _, c := range []struct {
		family treeFamily
		seed   int64
		what   string
	}{
		{plainTrees, 28, "a block from the cache before a cleared one: the context's move it made must be replayed"},
		{plainTrees, 45, "a size measured beside two floats, reused beside one: the size cache keys on the floats seen"},
		{plainTrees, 88, "a float ending at a block's top is among the floats it sees, as its lines go round it"},
		{plainTrees, 1845, "a float still moving with the margins forces clearance from its bottom, above the block too"},
		{plainTrees, 3958, "a block whose margins collapse through its top reads floats from above its top"},
		{plainTrees, 366, "the floats seen are those as the block enters its context, not as its layout left it"},
		{plainTrees, 7117, "a float ending exactly at a block's top is one its cleared child reads, not none"},
		{richTrees, 3957, "an overflow: hidden child finds its slot among the floats from where its margins put it"},
		{richTrees, 18219, "a child's own reach counts in its parent's"},
		{richTrees, 7504, "a child is laid out from its own margin's estimate, a clear bottom below that raising it"},
		{richTrees, 14137, "a float whose margins leave it less than nothing tall is a band of nothing"},
		{richTrees, 41369, "floats inside a float, one less than nothing tall"},
		{insetTrees, 424, "an absolute box with an inset under a block from the cache is written where its containing " +
			"block put it, as the block moves"},
		{insetTrees, 1232, "the same, engine-core's second seed"},
		{insetTrees, 1401, "the same, engine-core's third seed"},
		{insetTrees, 1854, "the same, engine-core's fourth seed"},
		{insetTrees, 2361, "the same, engine-core's fifth seed"},
		{insetTrees, 3662, "the same, engine-core's sixth seed"},
		{insetTrees, 3796, "the same, engine-core's seventh seed"},
	} {
		t.Run(fmt.Sprint(c.family.name, " ", c.seed), func(t *testing.T) {
			t.Log(c.what)
			keptMatchesFresh(t, c.family, c.seed)
		})
	}
}

// TestShrinkAKeptLayoutTree cuts the tree EMBER_LAYOUT_SHRINK names (family:seed) down
// to the least that still lays out kept other than fresh, and prints it with the change
// that tells them apart: for the next cause.
func TestShrinkAKeptLayoutTree(t *testing.T) {
	family, seed, ok := strings.Cut(os.Getenv("EMBER_LAYOUT_SHRINK"), ":")
	if !ok {
		t.Skip("EMBER_LAYOUT_SHRINK=plain:28 shrinks a tree")
	}
	f := plainTrees
	switch family {
	case richTrees.name:
		f = richTrees
	case insetTrees.name:
		f = insetTrees
	case pinnedTrees.name:
		f = pinnedTrees
	case inlineBlockTrees.name:
		f = inlineBlockTrees
	case containerTrees.name:
		f = containerTrees
	case tableTrees.name:
		f = tableTrees
	}
	n, err := strconv.ParseInt(seed, 10, 64)
	require.NoError(t, err)
	upto := firstDifferingStep(f, n, nil)
	require.GreaterOrEqual(t, upto, 0, "the tree lays out kept as fresh through eight changes")

	var removed []int
	for shrunk := true; shrunk; {
		shrunk = false
		_, all, _ := f.build(n)
		for i := range all {
			if slices.Contains(removed, i) {
				continue
			}
			fewer := append(slices.Clone(removed), i)
			if firstDifferingStep(f, n, fewer) == upto {
				removed, shrunk = fewer, true
			}
		}
	}

	root, all, step := f.build(n)
	prune(all, removed)
	report := "tree:\n" + describeTree(root, "")
	var r Retained
	layKept(&r, root, 200)
	for s := 0; s <= upto; s++ {
		width := step()
		kept, fresh := drawn(layKept(&r, root, width)), drawn(lay(root, width))
		if s == upto {
			report += fmt.Sprintf("after step %d, %v wide, the tree is:\n%skept:\n%sfresh:\n%s",
				s, width, describeTree(root, ""), kept, fresh)
		}
	}
	t.Log(report)
}

// firstDifferingStep is the first of eight changes after which seed's tree of f, the
// elements removed taken out, lays out kept other than fresh; -1 for none. A change
// that falls on an element removed ends it.
func firstDifferingStep(f treeFamily, seed int64, removed []int) int {
	root, all, step := f.build(seed)
	prune(all, removed)
	var r Retained
	layKept(&r, root, 200)
	for s := range 8 {
		width := step()
		if drawn(layKept(&r, root, width)) != drawn(lay(root, width)) {
			return s
		}
	}

	return -1
}

func prune(all []*dom.Node, removed []int) {
	for _, i := range removed {
		if n := all[i]; n.Parent() != nil {
			n.Parent().Remove(n)
		}
	}
}

func describeTree(n *dom.Node, indent string) string {
	if n.IsText() {
		return indent + "text " + n.Text() + "\n"
	}
	st := dom.Data(n).Style
	out := indent + "block"
	if st != nil {
		out = fmt.Sprintf("%sdisplay=%v w=%v float=%v pos=%v top=%v clear=%v hidden=%v mt=%v mb=%v pt=%v h=%v",
			indent, st.Display, st.Size.Width.Px, st.Float, st.Position, st.Inset.Top.Px, st.Clear,
			st.Overflow.Width == computed.Hidden,
			st.Margin.Top.Px, st.Margin.Bottom.Px, st.Padding.Top, st.Size.Height)
	}
	out += "\n"
	for _, k := range n.Children() {
		out += describeTree(k, indent+"  ")
	}

	return out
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

// TestASizeFromTheCacheMovesTheContextAsItsLayoutDid: a block whose layout moved its
// formatting context's place, by a clearance or a margin collapsing through it, moves
// it as far when its size comes from the cache: here an absolutely positioned block
// measured again after a block in it is restyled, its clearing child's place depending
// on where the one before left the context. engine-core's single-restyle seed
// 7,029,735 on #1505.
func TestASizeFromTheCacheMovesTheContextAsItsLayoutDid(t *testing.T) {
	plain := func(st *computed.Computed) { st.Display = computed.Block }
	floating := func(st *computed.Computed) {
		plain(st)
		st.Float = computed.FloatLeft
		st.Size.Width = computed.Px(50)
	}
	clearing := func(side computed.Clear, top float32) func(*computed.Computed) {
		return func(st *computed.Computed) {
			plain(st)
			st.Clear = side
			st.Margin.Top = computed.Px(top)
		}
	}
	margined := func(st *computed.Computed) {
		plain(st)
		st.Margin.Top = computed.Px(8)
	}
	positioned := func(st *computed.Computed) {
		plain(st)
		st.Position = computed.Absolute
	}
	holder := el(dom.Div, plain, el(dom.Div, floating))
	root := el(dom.Div, block,
		el(dom.Div, positioned,
			holder,
			el(dom.Div, plain, el(dom.Div, clearing(computed.ClearBoth, 0), el(dom.Div, margined))),
			el(dom.Div, clearing(computed.ClearLeft, -32), text("words")),
		),
	)

	var r Retained
	layKept(&r, root, 200)
	restyle(holder, plain)
	kept := drawn(layKept(&r, root, 200))
	fresh := drawn(lay(root, 200))

	assert.Equal(t, fresh, kept)
}

// TestAReachCountsTheContextsMoveBeforeTheChild: a child's layout reaches from where
// its own margin estimated it, measured from where the block entered its context, not
// from where the margins collapsing through the children before moved it to. A float
// ending between the two is seen or not by that. engine-core's single-restyle seed
// 7,009,465 on #1505.
func TestAReachCountsTheContextsMoveBeforeTheChild(t *testing.T) {
	margins := func(top, bottom float32) func(*computed.Computed) {
		return func(st *computed.Computed) {
			st.Display = computed.Block
			st.Margin.Top = computed.Px(top)
			st.Margin.Bottom = computed.Px(bottom)
		}
	}
	floating := func(st *computed.Computed) {
		margins(32, 16)(st)
		st.Float = computed.FloatLeft
		st.Size.Width = computed.Px(50)
	}
	clearing := func(st *computed.Computed) {
		margins(0, 0)(st)
		st.Clear = computed.ClearLeft
	}
	prose := "some words of prose to wrap over lines"
	target := el(dom.Div, margins(0, 0), text(prose))
	root := el(dom.Div, block,
		el(dom.Div, floating, text(prose)),
		el(dom.Div, margins(16, -16), text(prose)),
		el(dom.Div, margins(32, 0), text(prose)),
		el(dom.Div, margins(24, 0),
			el(dom.Div, margins(24, 0),
				target,
				el(dom.Div, margins(16, 0)),
				el(dom.Div, margins(0, 0),
					el(dom.Div, margins(-32, -24), text("words")),
					el(dom.Div, clearing),
				),
			),
		),
	)

	var r Retained
	layKept(&r, root, 200)
	restyle(target, margins(16, -24))
	kept := drawn(layKept(&r, root, 200))
	fresh := drawn(lay(root, 200))

	assert.Equal(t, fresh, kept)
}

// TestAFloatLessThanNothingTallIsSeenWhereItLies: a float whose margins leave its
// margin box less than nothing tall makes a band ending above its own top; a block
// whose lines lie between the two sees it, as its lines were laid out with it there.
// engine-core's single-restyle seed 7,037,007 on #1505.
func TestAFloatLessThanNothingTallIsSeenWhereItLies(t *testing.T) {
	plain := func(st *computed.Computed) { st.Display = computed.Block }
	floating := func(side computed.Float, top, bottom float32) func(*computed.Computed) {
		return func(st *computed.Computed) {
			plain(st)
			st.Float = side
			st.Size.Width = computed.Px(70)
			st.Margin.Top = computed.Px(top)
			st.Margin.Bottom = computed.Px(bottom)
		}
	}
	clearing := func(st *computed.Computed) {
		plain(st)
		st.Clear = computed.ClearRight
	}
	pulled := func(st *computed.Computed) {
		plain(st)
		st.Margin.Top = computed.Px(-32)
	}
	prose := "some words of prose to wrap over lines"
	short := el(dom.Div, floating(computed.FloatLeft, -24, -16))
	root := el(dom.Div, block,
		el(dom.Div, floating(computed.FloatRight, 0, 0), text(prose)),
		el(dom.Div, clearing),
		short,
		el(dom.Div, pulled, text(prose)),
	)

	var r Retained
	layKept(&r, root, 200)
	restyle(short, func(st *computed.Computed) {
		st.Float = computed.FloatNone
		st.Size.Width = computed.Length{}
		st.Margin.Top, st.Margin.Bottom = computed.Px(0), computed.Px(0)
	})
	kept := drawn(layKept(&r, root, 200))
	fresh := drawn(lay(root, 200))

	assert.Equal(t, fresh, kept)
}
