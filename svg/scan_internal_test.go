package svg

import (
	"image"
	"math"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// sampled is the cover of the pixels of clip by polys, each line of each row by itself: the winding of every edge
// that the line crosses, summed from left to right.
func sampled(clip image.Rectangle, polys [][]Point, evenOdd bool) []float64 {
	c := &coverage{}
	c.reset(clip)
	for _, poly := range polys {
		c.add(poly, Identity())
	}
	w := clip.Dx()
	cover := make([]float64, w*clip.Dy())
	for k := clip.Min.Y * subScanlines; k < clip.Max.Y*subScanlines; k++ {
		row := cover[(k>>subScanlineShift-clip.Min.Y)*w:][:w]
		for i := range row {
			row[i] += lineCover(c.edges, int32(k), evenOdd, float64(clip.Min.X+i)) / subScanlines
		}
	}

	return cover
}

// lineCover is how much of the pixel at left the line k covers.
func lineCover(edges []scanEdge, k int32, evenOdd bool, left float64) float64 {
	type crossing struct {
		x   float64
		dir int32
	}
	var crossings []crossing
	for _, e := range edges {
		if e.k0 <= k && k < e.k1 {
			x := min(max(e.x+float64(k-e.k0)*e.dx-left, 0), 1)
			crossings = append(crossings, crossing{x, e.dir})
		}
	}

	// what lies between two crossings side by side has the winding of all those left of it
	covered := 0.0
	for i, from := range crossings {
		next, winding := math.Inf(1), int32(0)
		for j, other := range crossings {
			if other.x <= from.x {
				winding += other.dir
			} else {
				next = min(next, other.x)
			}
			if j < i && other.x == from.x {
				next = from.x // counted by the one before
				break
			}
		}
		if winding != 0 && (!evenOdd || winding&1 != 0) && !math.IsInf(next, 1) {
			covered += next - from.x
		}
	}

	return covered
}

// filled is what c gives of the pixels of clip, and how many it gave.
func filled(t *testing.T, c *coverage, clip image.Rectangle, polys [][]Point, evenOdd bool) ([]float64, int) {
	t.Helper()
	c.reset(clip)
	for _, poly := range polys {
		c.add(poly, Identity())
	}
	cover := make([]float64, clip.Dx()*clip.Dy())
	given, row, end := 0, math.MinInt, 0
	c.fill(evenOdd, func(y, x0 int, part []float32) {
		require.True(t, y > row || y == row && x0 >= end, "from left to right, no pixel twice")
		require.LessOrEqual(t, x0+len(part), clip.Max.X)
		row, end = y, x0+len(part)
		given += len(part)
		for i, v := range part {
			cover[(y-clip.Min.Y)*clip.Dx()+x0-clip.Min.X+i] = float64(v)
		}
	})

	return cover, given
}

// TestTheCoverOfCornersOnRoundFractionsIsThatOfEachLine has edges that meet whole pixels just at a line, which
// a sum of steps and a product of them may round to either side of.
func TestTheCoverOfCornersOnRoundFractionsIsThatOfEachLine(t *testing.T) {
	clip := image.Rect(0, 0, 60, 24)
	c := &coverage{}
	polys := [][][]Point{{{{0, 8}, {-7, 12}, {32, 11}}}}
	r := rand.New(rand.NewPCG(1, 2))
	for n := range 3000 {
		grid := []int{1, 2, 4, 5, 10, 3, 32, 16}[n%8]
		var poly []Point
		for range 3 + r.IntN(4) {
			x, y := r.IntN(80*grid)-10*grid, r.IntN(24*grid)
			poly = append(poly, Point{float64(x) / float64(grid), float64(y) / float64(grid)})
		}
		polys = append(polys, [][]Point{poly})
	}

	for n, poly := range polys {
		got, _ := filled(t, c, clip, poly, n%2 == 1)

		want := sampled(clip, poly, n%2 == 1)
		for i := range want {
			require.InDelta(t, want[i], got[i], 1e-4, "%v, pixel %d", poly, i)
		}
		for i := range c.acc {
			require.InDelta(t, 0, c.acc[i], 1e-3, "%v leaves nothing for the next row", poly)
			require.Zero(t, c.diff[i], "%v leaves nothing for the next row", poly)
		}
	}
}

func TestCoordinatesPastAnyPixelAreNoTrouble(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	c := &coverage{}
	for n := range 6000 {
		far := []float64{1e9, 1e18, 1e19, 1e21, 1e24, 1e30}[n%6]
		var poly []Point
		for range 3 {
			poly = append(poly, Point{(r.Float64()*2 - 1) * far, r.Float64()*60 - 10})
		}

		assert.NotPanics(t, func() { filled(t, c, image.Rect(0, 0, 60, 40), [][]Point{poly}, false) }, "%v", poly)
	}
}

// TestTheCoverIsThatOfEachLineSampledAlone fills polygons of long edges and short, that cross one another and reach
// past the clip on every side, one after the other in the same coverage: what one leaves would show in the next.
func TestTheCoverIsThatOfEachLineSampledAlone(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 2169))
	c := &coverage{}
	for n := range 400 {
		clip := image.Rect(0, 0, 8+r.IntN(60), 8+r.IntN(30)).Add(image.Pt(r.IntN(40)-20, r.IntN(40)-20))
		polys := make([][]Point, 1+r.IntN(3))
		for i := range polys {
			for range 3 + r.IntN(5) {
				at := Point{float64(clip.Min.X) + (r.Float64()*1.6-0.3)*float64(clip.Dx()),
					float64(clip.Min.Y) + (r.Float64()*1.6-0.3)*float64(clip.Dy())}
				if r.IntN(4) == 0 {
					at = Point{math.Round(at.X), math.Round(at.Y)}
				}
				polys[i] = append(polys[i], at)
			}
		}
		evenOdd := n%2 == 1

		got, _ := filled(t, c, clip, polys, evenOdd)

		want := sampled(clip, polys, evenOdd)
		for i := range want {
			require.InDelta(t, want[i], got[i], 1e-5, "polygons %d, pixel %d, %v", n, i, clip)
		}
	}
}

func TestWhatLiesBetweenTheArmsOfACurveIsNotGiven(t *testing.T) {
	clip := image.Rect(0, 0, 1000, 100)
	arms := [][]Point{
		{{10, 0}, {14, 0}, {40, 100}, {36, 100}},
		{{900, 0}, {904, 0}, {880, 100}, {876, 100}},
	}

	cover, given := filled(t, &coverage{}, clip, arms, false)

	total := 0.0
	for _, v := range cover {
		total += v
	}
	assert.InDelta(t, 2*4*100, total, 0.01)
	assert.Less(t, given, 2*100*8, "a few pixels a row for each arm, not the 900 from one to the other")
}
