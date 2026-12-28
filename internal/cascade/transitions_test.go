package cascade //nolint:testpackage // tests the unexported matrix decomposition

import (
	"math"
	"testing"

	"github.com/lantervale/ember/internal/computed"
)

func TestTransformListsShareTheirCommonStart(t *testing.T) {
	rotate := func(deg float32) computed.TransformOp {
		return computed.TransformOp{Kind: computed.Rotate, A: [6]float32{deg * math.Pi / 180}}
	}
	move := computed.TransformOp{Kind: computed.Translate, X: computed.Px(10), Y: computed.Px(0)}
	ops := lerpTransform([]computed.TransformOp{rotate(10)}, []computed.TransformOp{rotate(30), move}, 0.5)
	if len(ops) != 2 || !nearf(ops[0].A[0], 20*math.Pi/180) || ops[1].Kind != computed.Translate || !nearf(ops[1].X.Px,
		5) {
		t.Errorf("the shorter list takes the longer's identities: %+v", ops)
	}
	skew := computed.TransformOp{Kind: computed.Skew, A: [6]float32{0.2}}
	ops = lerpTransform([]computed.TransformOp{rotate(10), move}, []computed.TransformOp{rotate(30), skew}, 0.5)
	if len(ops) != 2 || ops[0].Kind != computed.Rotate || !nearf(ops[0].A[0],
		20*math.Pi/180) || ops[1].Kind != computed.Matrix {
		t.Errorf("functions alike interpolate, the rest as a matrix: %+v", ops)
	}
}

func TestMatrixRoundTrip(t *testing.T) {
	for _, m := range [][6]float32{{1, 0, 0, 1, 0, 0}, {2, 1, -0.5, 3, 7, -8}, {-1, 0, 0, 1, 0, 0},
		{0.866, 0.5, -1, 1.732, 3, 4}} {
		got := recompose(decompose(m))
		for i := range m {
			if !nearf(got[i], m[i]) {
				t.Errorf("%v came back %v", m, got)
				break
			}
		}
	}
}

func TestAccumulatedTransformsSumFunctionByFunction(t *testing.T) {
	a := []computed.TransformOp{{Kind: computed.ScaleOp, A: [6]float32{2, 2}}, {Kind: computed.Rotate, A: [6]float32{0.1}}}
	b := []computed.TransformOp{{Kind: computed.ScaleOp, A: [6]float32{3, 1}}, {Kind: computed.Rotate, A: [6]float32{0.2}}}
	sum, _ := addTransforms(a, b, true)
	if sum[0].A[0] != 4 || sum[0].A[1] != 2 || !nearf(sum[1].A[0], 0.3) {
		t.Errorf("accumulated: %+v", sum)
	}
	if added, _ := addTransforms(a, b, false); len(added) != 4 {
		t.Errorf("added: %+v", added)
	}
	if mixed, _ := addTransforms(a, b[:1], true); len(mixed) != 3 {
		t.Errorf("other functions are put after: %+v", mixed)
	}
}
