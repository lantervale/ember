package computed_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestALengthIsSnappedDownToADevicePixel(t *testing.T) {
	t.Parallel()

	assert.InDelta(t, 1, computed.Snapped(1, 1.9, false), 1e-6)
	assert.InDelta(t, 1.5, computed.Snapped(2, 1.9, false), 1e-6, "halves on a display of two")
	assert.InDelta(t, 0, computed.Snapped(1, 0.2, false), 1e-6)
	assert.InDelta(t, 0.5, computed.Snapped(2, 0.2, true), 1e-6, "at least a device pixel")
	assert.InDelta(t, 0, computed.Snapped(2, 0, true), 1e-6, "but nothing stays nothing")
	assert.InDelta(t, -1, computed.Snapped(1, -0.2, true), 1e-6, "below zero too")
	assert.InDelta(t, -1, computed.Snapped(1, -1.9, true), 1e-6)
	assert.InDelta(t, 8, computed.Snapped(1, 7.9999995, false), 1e-6, "a hair under eight")
	assert.InDelta(t, 100, computed.Snapped(1, 99.99999, false), 1e-6, "and under a hundred")
	assert.InDelta(t, 1, computed.Snapped(1, 1.9999, false), 1e-6, "but 1.9999 is not two")
}
