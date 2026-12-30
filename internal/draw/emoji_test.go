package draw //nolint:testpackage // white-box: reaches draw's unexported state

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/colourfont/colourtest"
	"github.com/lantervale/ember/internal/shape"
)

// withEmoji is Go's font with one of pictures for its A, B and C behind it, as layout lists the machine's.
func withEmoji(t *testing.T) *Font {
	t.Helper()
	pictures := mustFace("struck", colourtest.Sbix(true))
	listed := pictures.Only([]Range{{Lo: shape.TheMachinesEmoji, Hi: shape.TheMachinesEmoji}})

	return mustFace("letters", goregular.TTF).With([]*Face{listed}, nil).Size(20)
}

func TestATextIsCutRoundItsEmojiAndEachItemKeepsItsPlace(t *testing.T) {
	f := withEmoji(t)
	text := "xA\ufe0fAB\ufe0fy"
	var places, faces []int
	f.items(text, "", false, round{}, func(it item) {
		places, faces = append(places, it.at), append(faces, it.g.face)
	})

	assert.Equal(t, []int{0, 1, 5, 6, 10}, places)
	assert.Equal(t, []int{0, 1, 0, 1, 0}, faces, "A by itself stays in the font of the text")
}

func TestATextFromRightToLeftKeepsItsEmojiInItsOrder(t *testing.T) {
	f := withEmoji(t)
	var faces []int
	f.items("xA\ufe0fy", "", true, round{}, func(it item) { faces = append(faces, it.g.face) })

	assert.Equal(t, []int{0, 1, 0}, faces)
}

func TestATextOfLettersIsDrawnWithoutAllocating(t *testing.T) {
	face := mustFace("letters", goregular.TTF)
	var c List
	draw := func() {
		c.Reset(0)
		c.Text(geom.Vec2{}, "plain letters, and no emoji", Style{Face: face, Size: 20})
	}
	draw()

	assert.Zero(t, testing.AllocsPerRun(20, draw))
}
