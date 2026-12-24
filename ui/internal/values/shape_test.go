package values_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/values"
)

// The zero Shape is none: no shape, no box and no address, what a reader
// gives for the word none and hands back on a failure.
func TestTheZeroShapeIsNone(t *testing.T) {
	t.Parallel()

	var zero values.Shape

	assert.Equal(t, computed.ShapeNone, zero.Shape)
	assert.Equal(t, computed.ShapeBoxUnset, zero.Box)
	assert.Empty(t, zero.Ref)
	assert.Empty(t, zero.Commands)
}
