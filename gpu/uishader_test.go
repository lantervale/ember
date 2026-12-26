package gpu //nolint:testpackage // reads the unexported shader sources

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// The 2D shader without gradients, which every batch holding none is drawn
// with, has no ramp to read: its pixels run nothing of them. The one with
// them reads ramps as before.
func TestTheUIShaderReadsRampsOnlyWithGradients(t *testing.T) {
	for _, shaded := range []bool{false, true} {
		without := uiShader(shaded, false)
		with := uiShader(shaded, true)

		assert.NotContains(t, without, "rampAt", "no ramp read")
		assert.NotContains(t, without, "atan2", "no conic turn")
		assert.NotContains(t, without, "kind >= 10u", "no gradient kind")
		assert.Contains(t, with, "fn rampAt(")
		assert.Contains(t, with, "uv = rampAt(slot, gradientAt(kind, in.uv, in.shape), in.extra);")
		assert.NotContains(t, without, "var encoded", "no colour kept encoded")
		assert.NotContains(t, without, "rgb = enc;")
		assert.Contains(t, with, "rgb = enc;", "a gradient's colour goes out as its ramp holds it")
		assert.NotContains(t, without, "{{", "every placeholder filled")
		assert.NotContains(t, with, "{{", "every placeholder filled")
	}
}
