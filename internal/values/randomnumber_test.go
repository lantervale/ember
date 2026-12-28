package values_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/values"
)

func TestAKeyStandsForOneNumberFarFromItsNeighbours(t *testing.T) {
	t.Parallel()

	first := values.RandomBase("ua-scale-1")
	second := values.RandomBase("ua-scale-2")

	assert.Equal(t, first, values.RandomBase("ua-scale-1")) //nolint:testifylint // the same bits each time
	assert.Greater(t, max(first, second)-min(first, second), 0.01)
	assert.GreaterOrEqual(t, min(first, second), 0.0)
	assert.Less(t, max(first, second), 1.0)
}

func TestAnElementsOwnKeyIsNoOtherElements(t *testing.T) {
	t.Parallel()

	assert.NotEqual(t, values.ElementKey("--n", "1.2."), values.ElementKey("--n", "1.3."))
}
