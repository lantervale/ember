package fonts

import (
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/gomono"

	"github.com/lantervale/ember/internal/computed"
)

// What a page has measured stays when a text brings in a face of the machine's: the
// characters it holds had their faces when they were measured.
func TestWhatIsMeasuredStaysWhenAFaceOfTheMachineJoins(t *testing.T) {
	s := fallbackSet(t, true)
	f := goFont("")
	for _, text := range []string{"some", "words", "of", "a", "page"} {
		s.Advance(f, text)
	}
	kept, shaped := s.advances.kept(), s.advances.misses

	s.Advance(f, han)
	require.Len(t, s.SystemFaces(f), 1, "a character given a face")
	s.Advance(computed.Font{Family: []string{"noto sans kr thin"}, Size: 20, Weight: 400}, "named")
	require.True(t, s.has("Noto Sans KR Thin"), "a family named for the first time")
	s.Advance(f, "words")

	assert.Equal(t, kept+2, s.advances.kept())
	assert.Equal(t, shaped+2, s.advances.misses, "the two new texts alone are measured")
}

// A set without a Go Mono of its own takes the machine's as its fallback once a text names
// it: what was measured without one is measured again.
func TestTheMachinesGoMonoBecomesTheFallbackOfWhatIsMeasured(t *testing.T) {
	dir := t.TempDir()
	mono := filepath.Join(dir, "GoMono.ttf")
	require.NoError(t, os.WriteFile(mono, gomono.TTF, 0o644))
	s := &Set{}
	arabic, err := os.ReadFile(shapeTestdata + "go-arabic.ttf")
	require.NoError(t, err)
	require.NoError(t, s.Add("Ar", 400, false, arabic))
	s.SetInstalled(Scan(dir))
	f := computed.Font{Family: []string{"Ar"}, Size: 20, Weight: 400}
	const text = "☺ƒ√"
	without := s.Advance(f, text)

	s.Advance(computed.Font{Family: []string{goMono}, Size: 20, Weight: 400}, "named")
	require.NotNil(t, s.Fallback())
	again := s.Advance(f, text)
	s.advances.Empty()

	assert.Equal(t, s.Advance(f, text), again) //nolint:testifylint // the same width to the bit
	assert.NotEqual(t, without, again)
}

// TestTextsMeasuredInAnyOrderAreAsWideAsInANewSet asks a set for texts of several scripts
// in several fonts, over and over, each compared with a set that measured nothing else.
func TestTextsMeasuredInAnyOrderAreAsWideAsInANewSet(t *testing.T) {
	texts := []string{
		"words", "a 漢", "漢字", "字 b", "かな", "ا", "سلام", "한", "x한y", "“quoted”", "→", "a→漢", "1 2", "é",
	}
	families := [][]string{
		{"Go", "sans-serif"}, {"Noto Sans KR Thin"}, {"noto sans kr thin", "Go"}, {"Ja", "serif"}, {"missing", "Zh"},
		{"monospace"}, {"Ar", "Ja"},
	}
	langs := []string{"", "ja-JP", "zh-Hant", "ar"}
	wide := map[string]float32{}
	alone := func(f computed.Font, text string) float32 {
		key := f.Lang + "|" + f.Family[0] + "|" + text
		if w, known := wide[key]; known {
			return w
		}
		w := fallbackSet(t, true).Advance(f, text)
		wide[key] = w

		return w
	}
	for seed := range uint64(6) {
		r := rand.New(rand.NewPCG(seed, 1740))
		s := fallbackSet(t, true)
		for step := range 200 {
			f := goFont(langs[r.IntN(len(langs))])
			f.Family = families[r.IntN(len(families))]
			text := texts[r.IntN(len(texts))]
			want, got := alone(f, text), s.Advance(f, text)
			//nolint:testifylint // the same width to the bit
			assert.Equal(t, want, got, "seed %d, step %d: %q in %v, %q", seed, step, text, f.Family, f.Lang)
		}
	}
}
