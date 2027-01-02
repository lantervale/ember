//go:build chrome

package uichrome

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
)

func plain(shade uint8) image.Image {
	picture := image.NewGray(image.Rect(0, 0, 4, 4))
	for i := range picture.Pix {
		picture.Pix[i] = shade
	}

	return picture
}

func TestAPictureIsTakenOnceItIsTheSameTwice(t *testing.T) {
	for name, c := range map[string]struct {
		shades []uint8
		want   uint8
		moves  int
	}{
		"the same at once":     {shades: []uint8{200, 200}, want: 200, moves: 1},
		"late":                 {shades: []uint8{50, 200, 200}, want: 200, moves: 2},
		"never the same twice": {shades: []uint8{10, 60, 110, 160}, want: 160, moves: 3},
	} {
		t.Run(name, func(t *testing.T) {
			taken, moves := 0, 0
			take := func() image.Image {
				taken++
				return plain(c.shades[taken-1])
			}

			got := steady(3, take, func() { moves++ })

			assert.True(t, samePicture(plain(c.want), got))
			assert.Equal(t, c.moves, moves)
			assert.Equal(t, moves+1, taken)
		})
	}
}
