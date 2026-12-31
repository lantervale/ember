package fonts

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/colourfont/colourtest"
	"github.com/lantervale/ember/internal/computed"
)

// withApples is a set with a font that has the name of Apple's emoji, and one that differs by its name alone.
func withApples(t *testing.T) *Set {
	t.Helper()
	picture := colourtest.Bitmap{PNG: colourtest.PNG(image.NewNRGBA(image.Rect(0, 0, 64, 64)))}
	s := Builtin()
	for _, family := range []string{"AppleColorEmoji", "Struck"} {
		ttf := colourtest.Build(colourtest.Options{
			Family:  family,
			Strikes: map[int]map[rune]colourtest.Bitmap{64: {'A': picture}},
		})
		require.NoError(t, s.Add(family, 400, false, ttf))
	}

	return s
}

func TestApplesEmojiAreMeasuredByThePixelsOfTheScreen(t *testing.T) {
	s := withApples(t)
	at := func(family string, size float32) computed.Font {
		return computed.Font{Family: []string{family}, Size: size, Weight: 400}
	}
	const text = "AA"

	s.SetScale(1)
	assert.InDelta(t, s.Advance(at("Struck", 20), text), s.Advance(at("AppleColorEmoji", 16), text), 1e-3)
	assert.InDelta(t, s.Advance(at("Struck", 24), text), s.Advance(at("AppleColorEmoji", 24), text), 1e-3)
	assert.InDelta(t, s.Metrics(at("Struck", 20)).Ascent, s.Metrics(at("AppleColorEmoji", 16)).Ascent, 0)
	assert.InDelta(t, s.Metrics(at("Struck", 20)).Descent, s.Metrics(at("AppleColorEmoji", 16)).Descent, 0)

	s.SetScale(2)
	assert.InDelta(t, s.Advance(at("Struck", 16), text), s.Advance(at("AppleColorEmoji", 16), text), 1e-3,
		"what was measured on the other screen is measured again")
	assert.InDelta(t, s.Advance(at("Struck", 11), text), s.Advance(at("AppleColorEmoji", 10), text), 1e-3)
}

func TestCaretsStandWhereApplesEmojiAre(t *testing.T) {
	s := withApples(t)
	s.SetScale(1)
	f := computed.Font{Family: []string{"AppleColorEmoji"}, Size: 16, Weight: 400}

	carets, _ := s.Carets(f, "AA", "", "", "", "")

	require.Len(t, carets, 3)
	assert.InDelta(t, s.Advance(f, "A"), carets[1], 1e-3)
	assert.InDelta(t, s.Advance(f, "AA"), carets[2], 1e-3)
}
