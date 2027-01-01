//go:build chrome

package fonts_test

import (
	"runtime"
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/lantervale/ember/internal/fontconfig"
	"github.com/lantervale/ember/ui/internal/fonts"
)

// TestWhatNoFontOfATextHasIsInTheFontsOfChromeOnLinux asks Chrome and ember the font of letters of every script
// and of signs in several languages, in the fonts that the machine has.
func TestWhatNoFontOfATextHasIsInTheFontsOfChromeOnLinux(t *testing.T) {
	if runtime.GOOS != "linux" || !fontconfig.Installed() {
		t.Skip("the order of the fonts is that of Linux's library")
	}
	installed := fonts.ScanSystem().Wait()

	texts := signs()
	for name, table := range unicode.Scripts {
		if table != unicode.Common && table != unicode.Inherited {
			texts[name] = letters(table, 4)
		}
	}
	names := make([]string, 0, len(texts))
	for name := range texts {
		names = append(names, name)
	}
	slices.Sort(names)

	// a font may write the name of its family with a space more or less in one of its names than in another
	same := func(a, b string) bool {
		return strings.EqualFold(strings.ReplaceAll(a, " ", ""), strings.ReplaceAll(b, " ", ""))
	}
	for _, lang := range []string{"en", "ja", "ko", "zh-CN", "zh-TW", "ar", "ur", "hi", "ru", "th"} {
		t.Run("in "+lang, func(t *testing.T) {
			asked, alike := 0, 0
			for _, family := range []string{"sans-serif", "serif", "monospace"} {
				chromes := fontsInChrome(t, lang, family, names, texts)
				set := setWith(installed, fontIn(lang, family))
				for _, name := range names {
					for _, r := range texts[name] {
						got := fontOf(set, lang, family, r)
						if got == "" {
							continue // a font of the text has it, or none of the machine
						}
						asked++
						if same(got, chromes[r]) {
							alike++
							continue
						}
						t.Logf("%s in %q: %c %U is in %s, Chrome's in %s", name, family, r, r, got, chromes[r])
					}
				}
			}
			t.Logf("%d of %d alike", alike, asked)
			if share := float64(alike) / float64(max(asked, 1)); asked > 0 && share < 0.98 {
				t.Errorf("%.3f of them in the fonts of Chrome", share)
			}
		})
	}
}
