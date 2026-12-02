package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInterpolateSizeTakesNoPartInAnimations(t *testing.T) {
	assert.Equal(t, still, props["interpolate-size"].anim.kind, "interpolate-size is not animatable")
}
