package values_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/values"
)

// The zero Image is none, with no address, no tree and no dark twin: what
// a reader hands back on a failure, and what a style given from Go says
// with no picture.
func TestTheZeroImageIsNone(t *testing.T) {
	t.Parallel()

	var zero values.Image

	assert.Equal(t, values.ImageNone, zero.Kind)
	assert.Empty(t, zero.Address)
	assert.Nil(t, zero.Modifiers)
	assert.Nil(t, zero.Gradient)
	assert.Nil(t, zero.Fades)
	assert.Nil(t, zero.Function)
	assert.Nil(t, zero.Dark)
	assert.Equal(t, values.ColourValue{}, zero.Colour)
}
