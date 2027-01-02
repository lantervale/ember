package fonts

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/draw"
)

// tick is a sign that Go lacks and the Fallback has.
const tick = '✓'

// signed is a set on a machine with the Fallback's own file installed, so with a tick, where the
// machine's faces come first or not.
func signed(t *testing.T, first bool) *Set {
	t.Helper()
	onPlatform(t)
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "signs.ttf"), draw.MonoTTF(), 0o644))

	s := Builtin()
	s.SetSystemFallback(true)
	s.SetMachineFirst(first)
	s.SetInstalled(Scan(dir))
	s.Advance(goFont(""), string(tick))
	s.Await()
	s.Land()

	return s
}

func TestTheMachinesFaceDrawsASignBeforeTheFallbackWhereItComesFirst(t *testing.T) {
	for _, first := range []bool{false, true} {
		s := signed(t, first)
		f := goFont("")
		s.Advance(f, string(tick))

		faces := s.SystemFaces(f)
		drawn, glyph := s.fallbackGlyph(f, s.Face(f), tick)
		_, other := s.FallbackMetrics(f, string(tick))

		assert.NotZero(t, glyph)
		assert.True(t, other)
		assert.Equal(t, first, s.FallbackRanges(s.Face(f)) == "", "what an exported page names the Fallback for")
		if !first {
			assert.Empty(t, faces)
			assert.Same(t, s.Fallback(), drawn)
			continue
		}
		require.Len(t, faces, 1)
		assert.Same(t, faces[0].Face, drawn)
		assert.NotSame(t, s.Fallback(), drawn)
		assert.Equal(t, []Range{{Lo: tick, Hi: tick}}, faces[0].Ranges)
	}
}

func TestTheFallbackDrawsWhatTheMachineLacksWhereThatComesFirst(t *testing.T) {
	after, before := fallbackSet(t, true), fallbackSet(t, true)
	before.SetMachineFirst(true)
	f := goFont("")
	before.Advance(f, string(tick))
	before.Await()
	before.Land()

	assert.InDelta(t, after.Advance(f, string(tick)), before.Advance(f, string(tick)), 0.001)
	assert.Empty(t, before.SystemFaces(f))
	assert.True(t, before.Draws(f, string(tick)))
}

func TestAPagesOwnFontHasTheSameOrderBehindIt(t *testing.T) {
	for _, first := range []bool{false, true} {
		s := signed(t, first)
		file := &File{}
		s.SetWeb([]*Face{s.AddWeb("Web", 400, 400, false, nil, file)})
		s.Loaded(file, s.faces[0].TTF, s.faces[0].font)
		f := goFont("")
		f.Family = []string{"Web", "Go"}

		ch := s.Chained(f)
		require.NotNil(t, ch)
		c, glyph, waiting := ch.glyph(s, tick)

		assert.NotZero(t, glyph)
		assert.False(t, waiting)
		assert.Equal(t, first, c != s.Fallback(), "the machine's first: %v", first)
		assert.Equal(t, first, ch.Last() == s.Fallback())
	}
}
