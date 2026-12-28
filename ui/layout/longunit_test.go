package layout //nolint:testpackage // tests the unexported line breaker

import (
	"math/rand/v2"
	"testing"

	"github.com/lantervale/ember/internal/computed"
	"github.com/stretchr/testify/assert"
)

// emergencies is a word of the given widths that an emergency may break
// between any two.
func emergencies(widths []float32) *inlineContent {
	st := computed.Initial()
	c := &inlineContent{
		unit:  64,
		owner: &node{st: st},
		runs:  []*textRun{{st: st}},
	}
	for k, w := range widths {
		if k > 0 {
			c.pieces = append(c.pieces, piece{kind: emergency})
		}
		c.pieces = append(c.pieces, piece{kind: word, text: "a", width: w})
	}

	return c
}

func repeated(n int, width float32) []float32 {
	widths := make([]float32, n)
	for k := range widths {
		widths[k] = width
	}

	return widths
}

func TestALineOfALongWordReadsNoFurtherThanItHolds(t *testing.T) {
	b := breaker{c: emergencies(repeated(1000, 10))}
	b.open(0, 0, 45, 0)

	end, ok := b.overflow(0, 45)
	assert.True(t, ok)
	assert.Equal(t, 10, end, "the break after the fifth character")
}

func TestAWordThatNarrowsFurtherOnIsReadWhole(t *testing.T) {
	widths := repeated(10, 10)
	widths[9] = -80
	b := breaker{c: emergencies(widths)}
	b.open(0, 0, 45, 0)

	_, ok := b.overflow(0, 45)
	assert.False(t, ok, "it fits once whole")
	assert.Len(t, b.c.lines(45), 1)
}

// Read whole, a unit is broken as emergencyBreak says of all of it.
func TestALongWordBreaksWhereReadingItWholeBreaksIt(t *testing.T) {
	random := rand.New(rand.NewPCG(8, 46))
	for range 500 {
		widths := make([]float32, 1+random.IntN(40))
		for k := range widths {
			widths[k] = float32(random.IntN(1200)-60) / 64
		}
		width := float32(random.IntN(60))
		c := emergencies(widths)
		room := roomToFit(width, c.unit)

		var want [][2]int
		for from := 0; from < len(c.pieces); {
			whole := c.pen(0)
			for _, p := range c.pieces[from:] {
				whole.step(p, 0)
			}
			take, ok := c.emergencyBreak(from, len(c.pieces), room)
			if whole.end() <= room || !ok {
				want = append(want, [2]int{from, len(c.pieces)})
				break
			}
			want = append(want, [2]int{from, take})
			from = take + 1
		}

		b := breaker{c: c}
		var got [][2]int
		for _, l := range b.breakAll(width) {
			got = append(got, [2]int{l.from, l.to})
		}
		assert.Equal(t, want, got, "%v in %v", widths, width)
	}
}
