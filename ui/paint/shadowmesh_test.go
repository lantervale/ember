package paint //nolint:testpackage // white-box: counts the points of meshes no canvas shows

import (
	"math"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/shadowroom"
)

// roundShadow is the key of a shadow, blurred by 9 points, of a box side long rounded as far as it goes.
func roundShadow(side float32, outer bool) shadowKey {
	r := side / 2
	box := geom.Rect{W: side, H: side}

	return shadowKey{
		size:        geom.V2(side, side),
		rounding:    radii{r, r, r, r},
		shadow:      computed.Shadow{Blur: 9},
		color:       color.Black,
		outer:       outer,
		box:         box,
		boxRounding: radii{r, r, r, r},
	}
}

// A mesh takes a step a point through an ordinary corner and wider ones through a wide one, so that the
// shadow of a box of any size is made of so many points and no more.
func TestTheShadowOfABoxOfAnySizeIsAMeshOfABoundedSize(t *testing.T) {
	small, large := slices.Collect(stepsThrough(3, 9, 1.5, 100)), slices.Collect(stepsThrough(0, 1e9, 1, 100))

	assert.Equal(t, []float32{3, 4.5, 6, 7.5}, small)
	assert.Len(t, large, 100)
	assert.Len(t, slices.Collect(stepsThrough(0, math.MaxFloat32, 1, 100)), 100)

	outer := shadowMesh(roundShadow(3e7, true))

	assert.NotEmpty(t, outer.indices)
	assert.Less(t, len(outer.points), 1<<20)
}

func TestACellOutsideARoundCornerHasNoPartInItsMesh(t *testing.T) {
	box, r := geom.Rect{W: 100, H: 100}, radii{50, 50, 50, 50}
	cell := func(x, y float32) []geom.Vec2 {
		return []geom.Vec2{{X: x, Y: y}, {X: x + 1, Y: y}, {X: x + 1, Y: y + 1}, {X: x, Y: y + 1}}
	}

	assert.True(t, outsideAll(cell(0, 0), box, r))
	assert.False(t, outsideAll(cell(14, 14), box, r), "the arc crosses it")
	assert.False(t, outsideAll(cell(50, 50), box, r))
}

// An inset shadow's mesh has nothing in the middle of its box, where the shadow does not reach.
func TestAnInsetShadowsMeshIsOnlyWhereItShows(t *testing.T) {
	m := buildInsetMesh(roundShadow(200, false))

	assert.NotEmpty(t, m.indices)
	for _, q := range m.points {
		assert.Greater(t, q.Sub(geom.V2(100, 100)).Len(), float32(75), "%v", q)
	}
}

// The meshes kept hold a bounded number of points all told, the last one made among them.
func TestTheMeshesKeptAreBoundedByTheirPoints(t *testing.T) {
	keep := func(points int) {
		shadowMeshesMu.Lock()
		defer shadowMeshesMu.Unlock()
		clear(shadowMeshes)
		shadowMeshes[shadowKey{}] = &mesh{points: make([]geom.Vec2, points)}
		shadowPoints = points
	}

	keep(100)
	first := shadowMesh(roundShadow(40, true))
	assert.Len(t, shadowMeshes, 2, "there is room")
	assert.Equal(t, 100+len(first.points), shadowPoints)

	keep(shadowroom.Default)
	last := shadowMesh(roundShadow(40, true))
	assert.Len(t, shadowMeshes, 1, "there is none, and the last one made is kept")
	assert.Same(t, last, shadowMeshes[roundShadow(40, true)])
	assert.Equal(t, len(last.points), shadowPoints)
}
