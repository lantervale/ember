package layout

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/dom"
)

// A line that a float pushes down leaves room beside the float, which columns cut: the line
// does not hold the float's whole height in its column.
func TestColumnsCutTheRoomALineIsPushedDownBy(t *testing.T) {
	t.Parallel()
	const column = 190
	holder := multicol(2, nil, el(dom.Div, block, sideBox(column, 30), text("H")))

	tr := lay(el(dom.Div, block, holder), 500)

	assert.Equal(t, float32(20), tr.Of[holder].Rect().H, "half of the float and the line below it")
}
