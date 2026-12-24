package cascade //nolint:testpackage // reads the package's interpolations

import (
	"testing"

	"github.com/lantervale/ember/internal/computed"
)

func TestAPolygonsRoundingMoves(t *testing.T) {
	from := computed.ClipPath{
		Shape:  computed.ShapePolygon,
		Points: [][2]computed.Length{{px(0), px(0)}, {px(100), px(0)}, {px(100), px(100)}},
	}
	to := from
	to.PolygonRound = px(20)

	got, ok := clipPaths.lerp(from, to, 0.5)

	if !ok || got.PolygonRound != px(10) {
		t.Errorf("%v %v, want a rounding of 10px", got.PolygonRound, ok)
	}
}
