//ember:token-free
package css

import (
	"strings"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

var _ = writes("transform", transformText, always)

// transformText is transform as getComputedStyle writes it: its functions
// made one matrix(), or matrix3d() when it moves the box out of the
// page; "" while a translation holds a percentage, which only the box's
// size resolves.
func transformText(s *computed.Computed) string {
	if len(s.Transform) == 0 {
		return kwNone
	}
	m, ok := computed.ListMatrix(s.Transform)
	if !ok {
		return ""
	}
	return matrixText(m)
}

// transformsDeclared is transform as a declaration says it: none, or its functions,
// each a turn in the element's plane; "" where one is any other.
func transformsDeclared(functions []values.TransformOp) string {
	if len(functions) == 0 {
		return kwNone
	}

	texts := make([]string, len(functions))
	for i, function := range functions {
		if function.Name != values.TransformRotate || len(function.Args) != 1 {
			return ""
		}
		texts[i] = function.Name + "(" + angleDeclared(function.Args[0]) + ")"
	}

	return strings.Join(texts, " ")
}

// TransformAt is transform as getComputedStyle writes it for an element
// laid out with a border box of size: its percentages resolved against
// it, as Chrome resolves them.
func TransformAt(s *computed.Computed, size geom.Vec2) string {
	if len(s.Transform) == 0 {
		return kwNone
	}
	m, _ := computed.ListMatrixAt(s.Transform, size, true)
	return matrixText(m)
}

// matrixText is m as matrix(), or matrix3d() when it moves the box out of
// the page.
func matrixText(m computed.Matrix4) string {
	if m.Is2D() {
		entries := []float64{m[0], m[1], m[4], m[5], m[12], m[13]}
		return "matrix(" + matrixEntries(entries) + ")"
	}
	return "matrix3d(" + matrixEntries(m[:]) + ")"
}

func matrixEntries(entries []float64) string {
	written := make([]string, len(entries))
	for i, v := range entries {
		written[i] = decimal(snapped(float32(v)))
	}
	return strings.Join(written, ", ")
}

// snapped is v with the float noise round zero taken off, as a turn by
// a right angle leaves it.
func snapped(v float32) float32 {
	if v > -1e-6 && v < 1e-6 {
		return 0
	}
	return v
}
