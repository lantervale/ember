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
		without := uiShader(shaded, false, false)
		with := uiShader(shaded, true, false)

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

// The repeating gradient kinds are in a shader only for a batch holding
// one: the whole shader with gradients and the ramp shader know them
// then, and run the plain text, to the letter, for every other batch.
func TestTheShadersKnowTheRepeatingKindsOnlyWhenAsked(t *testing.T) {
	for _, shaded := range []bool{false, true} {
		plain := uiShader(shaded, true, false)
		repeating := uiShader(shaded, true, true)

		assert.NotContains(t, plain, "kind == 13u", "no repeating kind")
		assert.NotContains(t, plain, "fract(dot(", "no wound read")
		assert.NotContains(t, plain, "{{", "every placeholder filled")
		assert.Contains(t, repeating, "kind == 13u")
		assert.Contains(t, repeating, "kind == 15u")
		assert.Contains(t, repeating, "return fract(dot(p, shape.yz));")
		assert.NotContains(t, repeating, "{{", "every placeholder filled")
	}
	assert.NotContains(t, rampShader(false), "kind == 13u")
	assert.Contains(t, rampShader(true), "kind == 14u")
	assert.NotContains(t, rampShader(true), "{{")
}
