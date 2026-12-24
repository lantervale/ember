package computed_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestAnAxisIsNamedByItsLetterInEitherCase(t *testing.T) {
	t.Parallel()
	for name, want := range map[string][3]float32{"x": {1, 0, 0}, "Y": {0, 1, 0}, "z": {0, 0, 1}} {
		axis, ok := computed.AxisOf(name)
		assert.True(t, ok, name)
		assert.Equal(t, want, axis, name)
	}
	_, ok := computed.AxisOf("w")
	assert.False(t, ok)
}
