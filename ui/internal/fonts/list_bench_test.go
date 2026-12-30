package fonts //nolint:testpackage // measures unexported internals

import (
	"strings"
	"testing"

	"github.com/lantervale/ember/internal/computed"
)

// tailwinds is the list of fonts of a page made with Tailwind, which names fonts of emoji.
func tailwinds() []string {
	return []string{
		"Helvetica", "system-ui", "sans-serif", `"Apple Color Emoji"`, `"Segoe UI Emoji"`, `"Noto Color Emoji"`,
	}
}

// BenchmarkListAskedForByEachText asks what the texts of a page fall back to, as each one drawn does.
func BenchmarkListAskedForByEachText(b *testing.B) {
	s := macsFonts(b)
	fonts := []computed.Font{
		{Family: tailwinds(), Size: 16, Weight: 400},
		{Family: tailwinds(), Size: 16, Weight: 700},
		{Family: []string{"Menlo", "monospace"}, Size: 14, Weight: 400},
	}
	b.ReportAllocs()
	for b.Loop() {
		for _, f := range fonts {
			for range 10 {
				s.FallbackContext(f)
			}
		}
	}
}

// BenchmarkListWithoutTheLettersOfAPage measures Japanese, and Chinese with its wide commas, in a list whose
// first font has none of them.
func BenchmarkListWithoutTheLettersOfAPage(b *testing.B) {
	b.Run("Japanese", func(b *testing.B) {
		measuresIn(b, "ja", "吾輩は猫である。 名前はまだ無い。 どこで生れたか とんと見当がつかぬ。 ")
	})
	b.Run("Chinese", func(b *testing.B) {
		measuresIn(b, "zh-Hans", "他说，好！ 真的？ （是的，） 我们走吧， 天要黑了！ ")
	})
}

func measuresIn(b *testing.B, lang, sentence string) {
	b.Helper()
	s := macsFonts(b)
	f := computed.Font{Family: tailwinds(), Size: 16, Weight: 400, Lang: lang}
	text := strings.Fields(strings.Repeat(sentence, 60))
	b.ReportAllocs()
	for b.Loop() {
		s.advances.forget()
		for _, w := range text {
			s.Advance(f, w)
		}
	}
}

func macsFonts(b *testing.B) *Set {
	b.Helper()
	s := Builtin()
	s.SetSystemFallback(true)
	s.SetInstalled(Scan(SystemDirs()...))
	s.Await()
	if s.Face(computed.Font{Family: []string{"Helvetica"}, Size: 16, Weight: 400}).Family != "Helvetica" {
		b.Skip("not a Mac")
	}

	return s
}
