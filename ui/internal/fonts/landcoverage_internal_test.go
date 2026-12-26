package fonts

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const hangul = "한"

// coverageHeld keeps idx's coverage unread until the function it gives is
// called, as a machine with many fonts does for a page's first frames.
func coverageHeld(idx *Installed) func() {
	done := make(chan struct{})
	idx.coverOnce.Do(func() { idx.coverDone = done })

	return func() {
		for _, family := range idx.families {
			idx.byName = append(idx.byName, family)
		}
		close(done)
	}
}

func TestTextMeasuredBeforeTheMachinesFontsAreReadTakesItsFaceOnceTheyAre(t *testing.T) {
	onPlatform(t)
	idx := machine(t, map[string]string{"Ko": "noto-hangul.ttf"})
	read := coverageHeld(idx)
	s := Builtin()
	s.SetSystemFallback(true)
	s.SetInstalled(idx)
	f := goFont("")
	before := s.Advance(f, hangul)
	require.False(t, s.Land(), "the fonts are still being read")

	read()
	landed := s.Land()
	after := s.Advance(f, hangul)

	assert.True(t, landed)
	assert.NotEqual(t, before, after, "no longer the width of a missing glyph")
	faces := s.SystemFaces(f)
	require.Len(t, faces, 1)
	assert.Equal(t, "Noto Sans KR Thin", faces[0].Face.Family)
	assert.False(t, s.Land(), "said once")
}
