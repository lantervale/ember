package layout //nolint:testpackage // tests the block contexts' unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestABlocksContextIsMadeInTheRoomItsItemHolds(t *testing.T) {
	root := newRootContext()
	root.y, root.insets, root.adjoining = 10, [2]float32{1, 2}, [2]bool{true, false}
	var child blockContext

	allocs := testing.AllocsPerRun(10, func() { root.sub(&child, 5, [2]float32{3, 4}) })

	assert.Zero(t, allocs, "the child context is written in place")
	assert.Same(t, root.bfc, child.bfc, "in the same formatting context")
	assert.Equal(t, float32(15), child.y)
	assert.Equal(t, [2]float32{4, 6}, child.insets)
	assert.Equal(t, child.insets, child.contentInsets)
	assert.Equal(t, negInf, child.floatHeight)
	assert.Equal(t, root.adjoining, child.adjoining)
}
