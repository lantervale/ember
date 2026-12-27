package fonts_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/fonts"
)

func TestInkIsWhereTheGlyphsDraw(t *testing.T) {
	s := fonts.Builtin()
	f := computed.Font{Family: []string{"sans-serif"}, Size: 100, Weight: 400}
	one, ok := s.Ink(f, "D", computed.OrientSideways)
	assert.True(t, ok)
	assert.Greater(t, one.Start, float32(0), "a D stands right of its pen")
	assert.Less(t, one.Start+one.Length, s.Advance(f, "D"), "and short of its advance")
	two, _ := s.Ink(f, "DD", computed.OrientSideways)
	assert.InDelta(t, s.Advance(f, "D")+one.Length, two.Length, 0.01, "the second one an advance on")
	_, ok = s.Ink(f, " ", computed.OrientSideways)
	assert.False(t, ok, "a space draws nothing")
}

func TestInkReachesUnderTheBaselineByItsLowestGlyph(t *testing.T) {
	s := fonts.Builtin()
	f := computed.Font{Family: []string{"sans-serif"}, Size: 100, Weight: 400}
	below := func(text string, size float32) float32 {
		f.Size = size
		ink, ok := s.Ink(f, text, computed.OrientSideways)
		assert.True(t, ok, text)
		return ink.Below
	}

	assert.InDelta(t, 0, below("D", 100), 0.01, "a D stands on it")
	assert.InDelta(t, 0, below("\"", 100), 0.01, "a quote hangs over it")
	assert.InDelta(t, 1, below("O", 100), 1, "an O goes past it by its overshoot")
	assert.Greater(t, below("p", 100), float32(10), "a p has a tail")
	assert.InDelta(t, below("p", 100), below("Dp", 100), 0.01, "the lowest glyph counts")
	assert.InDelta(t, 2*below("p", 100), below("p", 200), 0.01, "it grows with the size")
}

func TestUprightInkRunsDownItsRoom(t *testing.T) {
	s := fonts.Builtin()
	f := computed.Font{Family: []string{"sans-serif"}, Size: 100, Weight: 400}
	m := s.Metrics(f)
	one, ok := s.Ink(f, "D", computed.OrientUpright)
	assert.True(t, ok)
	assert.InDelta(t, m.Ascent-m.CapHeight, one.Start, 0.5, "a capital's top a cap height above its baseline")
	assert.InDelta(t, m.CapHeight, one.Length, 0.5)
	two, _ := s.Ink(f, "DD", computed.OrientUpright)
	assert.InDelta(t, m.Ascent+m.Descent+one.Length, two.Length, 0.01, "the second one a room down")
	tailed, _ := s.Ink(f, "p", computed.OrientUpright)
	assert.Zero(t, tailed.Below, "an upright letter stands on no baseline of its line")
	assert.Zero(t, tailed.Above)
	turned, _ := s.Ink(f, "D", computed.OrientMixed)
	assert.InDelta(t, m.CapHeight, turned.Above, 0.5, "a turned capital reaches its height over its baseline")
	across, _ := s.Ink(f, "D", computed.OrientSideways)
	assert.InDelta(t, across.Length, turned.Length, 1e-6, "a Latin letter of mixed lines is turned")
}
