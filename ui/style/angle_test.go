package style_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/style"
)

// Every angle is held in degrees: a radian, a gradian or a turn is the degrees it
// stands for, as CSS computes them.
func TestAnAngleInAnyUnitIsItsDegrees(t *testing.T) {
	t.Parallel()

	assert.Equal(t, style.Deg(180), style.Rad(math.Pi))
	assert.Equal(t, style.Deg(90), style.Rad(math.Pi/2))
	assert.Equal(t, style.Deg(90), style.Grad(100))
	assert.Equal(t, style.Deg(22.5), style.Grad(25))
	assert.Equal(t, style.Deg(90), style.Turn(0.25))
	assert.Equal(t, style.Deg(-270), style.Turn(-0.75))
	assert.InDelta(t, 57.29577951308232, style.Rad(1).Value(), 1e-12)
}
