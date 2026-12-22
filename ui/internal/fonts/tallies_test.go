package fonts //nolint:testpackage // compares one shaping with a measure of each cluster

import (
	"strings"
	"testing"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// One shaping of a text gives each of its clusters what measuring it
// amid the rest gives.
func TestEachClustersAdvanceIsItsOwnAmidTheText(t *testing.T) {
	s, _ := featured(t)
	s.SetEmoji(func(c string) bool { return c == "🔥" })
	fonts := map[string]computed.Font{
		"shaped":        {Family: []string{"Featured"}, Size: 20, Weight: 400},
		"plain":         {Family: []string{"Go"}, Size: 17, Weight: 400},
		"small caps":    {Family: []string{"Go"}, Size: 17, Weight: 400, Caps: computed.SmallCaps},
		"featured caps": {Family: []string{"Featured"}, Size: 20, Weight: 400, Caps: computed.SmallCaps},
	}
	texts := []string{
		"office AVATAR To",
		"e\u0301x\u0301office",
		"a🔥🔥ffi🔥",
		"→ no 漢字 there",
		"سلام office",
		"f",
		"a\u200db",
	}
	for name, f := range fonts {
		for _, text := range texts {
			for _, round := range [][4]string{{}, {"of", "ce", "", ""}, {"A🔥", "V", "س", "س"}, {"", "", "س", "س"}} {
				lead, trail, before, after := round[0], round[1], round[2], round[3]
				at := 0
				s.eachAdvance(f, text, lead, trail, before, after, func(g string, w float32, glyphs int) {
					s.counted = 0
					want := s.AdvanceAmid(f, g, lead+text[:at], text[at+len(g):]+trail, before, after)
					assert.InDelta(t, want, w, 1e-3, "%s: %q of %q amid %q", name, g, text, round)
					assert.Equal(t, s.counted, glyphs, "%s: glyphs of %q of %q amid %q", name, g, text, round)
					at += len(g)
				})
				require.Equal(t, len(text), at)
			}
		}
	}
}

func TestCaretsEndWhereALongTextDoes(t *testing.T) {
	s, _ := featured(t)
	f := computed.Font{Family: []string{"Featured"}, Size: 20, Weight: 400}
	text := strings.Repeat("office", 1000)
	xs, _ := s.Carets(f, text, "", "", "", "")
	require.Len(t, xs, len(text)+1)
	assert.InDelta(t, 1000*s.Advance(f, "office"), xs[len(text)], 1)
}

// Text before an emoji took the advance of all the text before it.
func TestAPartBeforeAnEmojiIsItsGlyphsAlone(t *testing.T) {
	s, _ := featured(t)
	s.SetEmoji(func(c string) bool { return c == "🔥" })
	f := computed.Font{Family: []string{"Featured"}, Size: 20, Weight: 400}
	assert.InDelta(t, s.Advance(f, "a"), s.AdvanceAmid(f, "a", "", "🔥bc", "", ""), 1e-3)
}

// A face whose layout does nothing to a text is not shaped: each of its
// glyphs still counts once, and starts a caret's place.
func TestCaretsOfAFaceThatShapesNothingCountEachGlyphOnce(t *testing.T) {
	s, _ := featured(t)
	f := computed.Font{Family: []string{"Go"}, Size: 16, Weight: 400}
	text := "abc"

	s.counted = 0
	width := s.AdvanceIn(f, text, "", "")
	assert.Equal(t, 3, s.counted, "one glyph a letter")
	assert.Empty(t, s.shapedRuns.runs, "no run of it shaped")

	xs, starts := s.Carets(f, text, "", "", "", "")
	assert.Equal(t, []bool{true, true, true, true}, starts)
	require.Len(t, xs, 4)
	assert.InDelta(t, s.Advance(f, "a"), xs[1], 1e-3)
	assert.InDelta(t, s.Advance(f, "ab"), xs[2], 1e-3)
	assert.InDelta(t, width, xs[3], 1e-3)
}
