package paint //nolint:testpackage // white-box: builds box trees by hand and reads the live set's chunks

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/box"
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
