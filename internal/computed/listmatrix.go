package computed

import "github.com/lantervale/ember/geom"

// ListMatrix is ops made one matrix, false while a percentage needs the
// box's size, which the style alone does not know.
func ListMatrix(ops []TransformOp) (Matrix4, bool) {
	return ListMatrixAt(ops, geom.Vec2{}, false)
}

// ListMatrixAt is ops made one matrix on a border box of size, which
// resolves percentages when known.
func ListMatrixAt(ops []TransformOp, size geom.Vec2, known bool) (Matrix4, bool) {
	m := Identity4()
	for _, op := range ops {
		n, ok := op.Matrix4(size, known)
		if !ok {
			return m, false
		}
		m = m.Times(n)
	}
	return m, true
}
