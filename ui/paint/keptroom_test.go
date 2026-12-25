package paint //nolint:testpackage // white-box: builds box trees by hand and reads the live set's chunks

import (
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/cull"
)

// paintAgain paints tr whole on c, composed, keeps its chunks and takes
// the drawing back, as the Document does at every whole paint of a page.
func paintAgain(c *twod.Canvas, tr *box.Tree, set *LiveSet, composed bool) {
	from := c.Mark()
	frame := Frame{Live: set, Composed: composed}
	Paint(c, tr, Viewport(geom.Rect{W: 400, H: 300}), Each(&frame))
	set.Keep(c)
	c.Truncate(from)
}

func TestAPagePaintedWholeAgainKeepsItsChunksRoom(t *testing.T) {
	if cull.Now() == cull.Check {
		t.Skip("the cull check paints both ways and allocates for its comparison, per chunk")
	}
	contexts := []*box.Box{raised(20), raised(60), raised(100), raised(140), raised(180), raised(220)}
	tr := tree(el(0, 0, 400, 300, nil, contexts...))
	c, _ := onCanvas(t)
	set := &LiveSet{}
	for range 3 {
		paintAgain(c, tr, set, true)
	}
	require.Len(t, set.Gaps(), len(contexts), "each context a chunk")
	nodes, room := treeRoom(set)
	require.Positive(t, room, "the chunks hold their recordings")

	composed := testing.AllocsPerRun(20, func() { paintAgain(c, tr, set, true) })
	after, roomAfter := treeRoom(set)
	assert.Equal(t, nodes, after, "the tree is the same from one paint to the next")
	assert.Equal(t, room, roomAfter, "and its recordings' room")

	plain := &LiveSet{}
	for range 3 {
		paintAgain(c, tr, plain, false)
	}
	folded := testing.AllocsPerRun(20, func() { paintAgain(c, tr, plain, false) })
	assert.LessOrEqual(t, composed, folded+1,
		"a paint keeping each context as a chunk allocates what one folding them does: the chunks keep their room")
	t.Logf("composed %v, folded %v allocations a paint", composed, folded)
}

// heapHeld is the heap in use once the garbage is collected, in KB.
func heapHeld() int {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return int(m.HeapAlloc) / 1024
}

// largeContext is a raised context holding n small boxes: a recording of
// some hundred KB.
func largeContext(n int) *box.Box {
	b := raised(10)
	for i := range n {
		b.Append(el(float32(i%90), float32(i%35), 4, 4, bg(red)))
	}

	return b
}

// pageOf is a page of small contexts, before of them, then a large one of
// n boxes when n is positive.
func pageOf(before, n int) *box.Tree {
	var kids []*box.Box
	for i := range before {
		kids = append(kids, raised(float32(i%250)))
	}
	if n > 0 {
		kids = append(kids, largeContext(n))
	}

	return tree(el(0, 0, 400, 300, nil, kids...))
}

func TestAContextsRoomFollowsItsBoxAndLeavesWithIt(t *testing.T) {
	c, _ := onCanvas(t)
	paintAgain(c, pageOf(100, 3000), &LiveSet{}, true)
	set := &LiveSet{}
	large := pageOf(0, 3000)
	context := large.Root.Children[0]
	moved := make([]*box.Tree, 60)
	for i := range moved {
		moved[i] = pageOf(i+1, 0)
	}
	small := pageOf(1, 0)
	base := heapHeld()

	paintAgain(c, large, set, true)
	one := heapHeld() - base
	require.Greater(t, one, 100, "a large context's recording holds some hundred KB")

	// the large context stands behind more small ones at each paint: in
	// another slot each time, in the same box
	for _, page := range moved {
		page.Root.Append(context)
		paintAgain(c, page, set, true)
	}
	assert.Less(t, heapHeld()-base, 3*one, "the room of a context follows its box from slot to slot, kept once")

	for range 3 {
		paintAgain(c, small, set, true)
	}
	assert.Less(t, heapHeld()-base, one/4, "a context gone from the page gives its room back")
	runtime.KeepAlive(set)
	runtime.KeepAlive(moved)
}

func TestAPageReplacedLetsItsOldTreeGoAtTheNextPaint(t *testing.T) {
	c, _ := onCanvas(t)
	set := &LiveSet{}
	gone := make(chan struct{})
	func() {
		old := pageOf(3, 3000)
		runtime.AddCleanup(old.Root, func(chan struct{}) { close(gone) }, gone)
		paintAgain(c, old, set, true)
	}()

	next := pageOf(3, 0)
	paintAgain(c, next, set, true)
	runtime.GC()
	runtime.GC()
	select {
	case <-gone:
	case <-time.After(time.Second):
		t.Fatal("the old page's tree is held after the next page's paint")
	}
	runtime.KeepAlive(set)
	runtime.KeepAlive(next)
}
