package computed_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func holding(value any) computed.Customs {
	return computed.NewCustoms(map[string]any{"--x": value}, nil)
}

func TestCustomsOfAnEqualSettledValueAreEqual(t *testing.T) {
	t.Parallel()
	shadows := []int{1, 2}

	one := holding(&computed.Settled{Value: shadows})
	same := holding(&computed.Settled{Value: []int{1, 2}})
	other := holding(&computed.Settled{Value: []int{1, 3}})

	assert.True(t, one.Equal(same), "a slice, which == panics on")
	assert.False(t, one.Equal(other))
	assert.False(t, one.Equal(holding("1px")))
	assert.False(t, holding("1px").Equal(one))
	assert.True(t, holding("1px").Equal(holding("1px")))
	assert.False(t, holding("1px").Equal(computed.NewCustoms(map[string]any{"--y": "1px"}, nil)))
}
