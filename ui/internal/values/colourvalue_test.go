package values_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/values"
)

// The zero ColourValue is a plain colour with no channels and no tree: a
// reader that gives it on a failure hands back nothing an element waits
// for.
func TestTheZeroColourValueIsAPlainColour(t *testing.T) {
	t.Parallel()

	var zero values.ColourValue

	assert.Equal(t, values.ColourPlain, zero.Kind)
	assert.Equal(t, values.Colour{}, zero.Plain)
	assert.Nil(t, zero.Expr)
	assert.False(t, zero.Modern)
}
