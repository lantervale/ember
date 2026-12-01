package css //nolint:testpackage // tests the unexported 3D decomposition

import (
	"math"
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/style"
)

func matrixOf(t *testing.T, ops ...style.TransformOp) style.Matrix4 {
	t.Helper()
	m := style.Identity4()
	for _, op := range ops {
		n, ok := op.Matrix4(geom.Vec2{}, true)
		if !ok {
			t.Fatalf("%+v: no matrix", op)
		}
		m = m.Times(n)
	}
	return m
}

func nearMatrix(a, b style.Matrix4) bool {
	for i := range a {
		if math.Abs(a[i]-b[i]) > 1e-9 {
			return false
		}
	}
	return true
}

// TestA3DMatrixDecomposesAndRecomposesToItself recomposes a matrix as the
// spec normalizes it, its last entry made one.
func TestA3DMatrixDecomposesAndRecomposesToItself(t *testing.T) {
	turn := style.TransformOp{Kind: style.Rotate, A: [6]float32{0.5}, Axis: [3]float32{1, 2, 3}}
	move := style.TransformOp{Kind: style.Translate, X: style.Px(10), Y: style.Px(-20), Depth: 30}
	grow := style.TransformOp{Kind: style.ScaleOp, A: [6]float32{2, 3}, Depth: 1}
	lean := style.TransformOp{Kind: style.Skew, A: [6]float32{0.3, 0.1}}
	depth := style.TransformOp{Kind: style.Perspective, A: [6]float32{400}}
	for name, ops := range map[string][]style.TransformOp{
		"a turn":                  {turn},
		"a move, a turn, a scale": {move, turn, grow},
		"a skew after a turn":     {turn, lean},
		"a perspective first":     {depth, move, turn},
		"a mirror":                {{Kind: style.ScaleOp, A: [6]float32{-1, 1}}, turn},
	} {
		m := matrixOf(t, ops...)

		d, ok := decompose3D(m)

		if !ok {
			t.Errorf("%s: not decomposed", name)
			continue
		}
		normalized := m
		for i := range normalized {
			normalized[i] /= m[15]
		}
		if back := d.recomposed(); !nearMatrix(back, normalized) {
			t.Errorf("%s: %v, want %v", name, back, normalized)
		}
	}
}
