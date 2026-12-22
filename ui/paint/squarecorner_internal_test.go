package paint

import (
	"math"
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/computed"
)

func roundedTopRight() *computed.Computed {
	st := computed.Initial()
	corner := computed.Size[computed.Length]{Width: computed.Px(150), Height: computed.Px(60)}
	st.Radius.TopLeft = corner
	st.Radius.TopRight = corner
	st.CornerShapes.TopRight = float32(math.Inf(1))
	return st
}

func TestASquareCornerIsDrawnWithoutItsRadius(t *testing.T) {
	st := roundedTopRight()
	size := geom.V2(200, 200)

	r := radiiOf(st, size)
	e := ellipticRadii(st, size)

	if r[1] != 0 || e[1] != (geom.Vec2{}) {
		t.Errorf("the square corner is rounded: %v, %v", r[1], e[1])
	}
	if r[0] == 0 || e[0] == (geom.Vec2{}) {
		t.Errorf("the round corner lost its radius: %v, %v", r[0], e[0])
	}
}
