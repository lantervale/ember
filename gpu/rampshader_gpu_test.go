//go:build gpu

package gpu //nolint:testpackage // white-box: drives the renderer's unexported passes

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// The ramp shader draws a gradient pixel for pixel as the whole shader
// does: a page's body gradient, linear, radial, conic and with a hard
// stop, read back both ways, byte for byte the same.
func TestTheRampShaderDrawsAGradientAsTheWholeShaderDoes(t *testing.T) {
	for _, background := range []string{
		"linear-gradient(to right, #000, #fff)",
		"linear-gradient(to right, #00f 50%, #f00 50%)",
		"radial-gradient(circle closest-side at 50px 50px, #fff, #000)",
		"conic-gradient(from 0deg at 100px 50px, #000, #fff)",
		"linear-gradient(to bottom, rgba(255, 0, 0, 0.5), rgba(0, 0, 255, 0.25))",
	} {
		ramp := gradientPage(t, background)
		whole := gradientPageWith(t, background, func(r *webgpu2D) { r.wholeShaderOnly = true })

		assert.Equal(t, whole.Pix, ramp.Pix, background)
	}
}
