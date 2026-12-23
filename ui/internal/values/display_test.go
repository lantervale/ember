package values_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/values"
)

func TestADisplayIsInlineUntilItIsGivenParts(t *testing.T) {
	t.Parallel()

	var inline values.Display

	assert.Equal(t, computed.Inline, inline.Parts().Type)
	assert.Equal(t, values.NewDisplay(values.DisplayParts{}), inline)
}

func TestADisplayKeepsItsParts(t *testing.T) {
	t.Parallel()
	parts := values.DisplayParts{Type: computed.Block, ListItem: true}

	item := values.NewDisplay(parts)

	assert.Equal(t, parts, item.Parts())
}
