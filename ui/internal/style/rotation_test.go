package style_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/style"
)

func TestARotationIsDrawnFlattenedOntoThePage(t *testing.T) {
	aboutX := style.Rotation{Deg: 60, Axis: [3]float32{2, 0, 0}, Set: true}
	aboutY := style.Rotation{Deg: 60, Axis: [3]float32{0, 1, 0}, Set: true}
	for name, tc := range map[string]struct {
		r    style.Rotation
		x, y [2]float32
	}{
		"about z":       {style.AboutZ(90), [2]float32{0, 1}, [2]float32{-1, 0}},
		"about x":       {aboutX, [2]float32{1, 0}, [2]float32{0, 0.5}},
		"about y":       {aboutY, [2]float32{0.5, 0}, [2]float32{0, 1}},
		"about no axis": {style.Rotation{Deg: 60, Set: true}, [2]float32{1, 0}, [2]float32{0, 1}},
	} {
		flat := tc.r.Flat()

		assert.InDelta(t, tc.x[0], flat.X.X, 1e-6, name)
		assert.InDelta(t, tc.x[1], flat.X.Y, 1e-6, name)
		assert.InDelta(t, tc.y[0], flat.Y.X, 1e-6, name)
		assert.InDelta(t, tc.y[1], flat.Y.Y, 1e-6, name)
	}
}
