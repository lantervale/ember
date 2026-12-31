package svg

import (
	"bytes"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestALevelRowIsBlendedAsEachOfItsPixelsIs paints rows of one colour over what is there, covered whole, in
// part and not at all, in stretches of every length.
func TestALevelRowIsBlendedAsEachOfItsPixelsIs(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2169))
	covers := []float32{0, 1, 1, 1, 0.5, 0.9999}
	for range 2000 {
		cover := make([]float32, 0, 64)
		for len(cover) < 40 {
			c := covers[r.IntN(len(covers))]
			for range 1 + r.IntN(20) {
				cover = append(cover, c)
			}
		}
		under := make([]uint8, 4*len(cover))
		for i := range under {
			under[i] = uint8(r.IntN(256))
		}
		a := []float32{255, 255, 127.5, 3}[r.IntN(4)]
		colour := [4]float32{a * r.Float32(), a * r.Float32(), a * r.Float32(), a}

		got := bytes.Clone(under)
		level(got, &colour, cover)

		want := bytes.Clone(under)
		for i, c := range cover {
			if c > 0 {
				blend(want[4*i:4*i+4], &colour, c)
			}
		}
		assert.Equal(t, want, got)
	}
}
