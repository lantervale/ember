package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWithoutADefaultLookElementsStartFromNoRule(t *testing.T) {
	t.Parallel()

	assert.Empty(t, noLook(false, false).Rules)
	assert.Empty(t, noLook(true, true).Rules)
}
