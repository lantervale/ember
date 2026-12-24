package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAMovingPaletteIsAMixOfItsEnds(t *testing.T) {
	t.Parallel()

	for at, want := range map[float32]string{
		-0.5:  "light",
		0:     "light",
		0.001: "palette-mix(light 99.9%, --dusk 0.1%)",
		0.25:  "palette-mix(light 75%, --dusk 25%)",
		0.5:   "palette-mix(light, --dusk)",
		0.999: "palette-mix(light 0.1%, --dusk 99.9%)",
		1:     "--dusk",
		1.5:   "--dusk",
	} {
		moved, ok := palettesMoving.lerp("light", "--dusk", at)

		assert.True(t, ok)
		assert.Equal(t, want, moved, "at %v", at)
	}

	fromNormal, _ := palettesMoving.lerp("", "--dusk", 0.5)
	assert.Equal(t, "palette-mix(normal, --dusk)", fromNormal)
}
