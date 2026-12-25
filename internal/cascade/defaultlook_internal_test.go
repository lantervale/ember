package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWithoutADefaultLookElementsStartFromNoRule(t *testing.T) {
	t.Parallel()

	assert.Empty(t, noLook(LookAsked{}).Rules)
	assert.Empty(t, noLook(LookAsked{Browser: true, OwnFamily: true}).Rules)
}
