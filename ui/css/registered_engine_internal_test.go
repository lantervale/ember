package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAnUnregisteredCustomPropertyFlipsHalfway(t *testing.T) {
	t.Parallel()
	tr := NewTransitions()

	move := tr.customMotion("--free")
	early, moves := move("a", "b", 0.25, nil, nil)
	late, _ := move("a", "b", 0.75, nil, nil)

	assert.Equal(t, "a", early)
	assert.False(t, moves)
	assert.Equal(t, "b", late)
}
