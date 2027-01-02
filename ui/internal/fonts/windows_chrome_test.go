//go:build chrome

package fonts_test

import (
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"runtime"
	"slices"
	"strings"
	"testing"
	"unicode"

	"golang.org/x/text/unicode/rangetable"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/ui/internal/fonts"
)

// TestWhatNoFontOfATextHasIsInTheFontsOfChromeOnWindows asks Chrome the font of letters of every script, and
// of signs, beside each kind of family and in each language that has fonts of its own, and ember the same.
func TestWhatNoFontOfATextHasIsInTheFontsOfChromeOnWindows(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("the fonts are Windows'")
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

	// Windows says the name of this one in the language of the font
	written := map[string]string{"微軟正黑體": "Microsoft JhengHei"}

	every := []string{"sans-serif", "serif", "monospace", "Georgia", "Verdana, serif"}
	// these have a font or two of their own, and a family takes Chrome some seconds
	some := []string{"sans-serif", "monospace"}
	for lang, families := range map[string][]string{
		"": every, "ja": every, "ko": every, "zh-Hans": every, "zh-Hant": every,
		"ar": some, "ur": some, "hi": some, "ru": some,
	} {
		t.Run("in "+lang, func(t *testing.T) {
			asked, alike := 0, 0
			for _, family := range families {
				chromes := fontsInChrome(t, lang, family, names, texts)
				set := setWith(installed, fontIn(lang, family))
				for _, name := range names {
					for _, r := range texts[name] {
						want := chromes[r]
						if known := written[want]; known != "" {
							want = known
						}
						got := fontOf(set, lang, family, r)
						if got == "" {
							continue // a font of the text has it, or none of the machine
						}
						asked++
						if got == want {
							alike++
							continue
						}
						t.Logf("%s in %q: %c %U is in %s, Chrome's in %s", name, family, r, r, got, want)
					}
				}
			}
			t.Logf("%d of %d alike", alike, asked)
			if share := float64(alike) / float64(asked); share < 0.995 {
				t.Errorf("%.3f of them in the fonts of Chrome", share)
			}
		})
	}
}

func signs() map[string][]rune {
	return map[string][]rune{
		"punctuation": []rune("、。「」〜・ー（），！？：；￥｡｢､"),
		"narrow kana": []rune("ｱｲｳｶﾞ"),
		"circled":     []rune("①②⑩㈱㊙㍿㌔ⅣⅫⓐ"),
		"arrows":      []rune("←↑→↔⇒⇔↵⟵⤴⬅"),
		"operators":   []rune("∀∂∃∅∇∈∑√∞∫≈≠≤≥⊂⊕⟨𝐀𝔸"),
		"technical":   []rune("⌘⌥⏎⌂⌛⏰⎋"),
		"shapes":      []rune("■□▲△▶●○◆◇★☆"),
		"dingbats":    []rune("✓✔✗❤❶➔✂☎♠♥♪♫☀☂"),
		"boxes":       []rune("─│┌┐█▒░▀"),
		"currencies":  []rune("₩₪₫₹₺₽₿"),
		"small":       []rune("⁰⁴⁵ⁿ₀₁₂№™℃Å"),
		"emoji":       []rune("😀🀄🃏🅰"),
		"rare Han":    []rune("𠀀𠮷𪚥𫠝𰀀"),
	}
}

// letters are some of table, from all over it.
func letters(table *unicode.RangeTable, some int) []rune {
	var all []rune
	rangetable.Visit(table, func(r rune) {
		if unicode.IsLetter(r) {
			all = append(all, r)
		}
	})
	if len(all) <= some {
		return all
	}

	picked := make([]rune, some)
	for i := range picked {
		picked[i] = all[i*len(all)/some]
	}

	return picked
}

// fontsInChrome are the families Chrome draws the characters of texts with, in family and lang.
func fontsInChrome(t *testing.T, lang, family string, names []string, texts map[string][]rune) map[rune]string {
	t.Helper()
	var page strings.Builder
	fmt.Fprintf(&page, `<!DOCTYPE html><html lang="%s"><body style='font-family: %s'>`, lang, family)
	var order []rune
	for _, name := range names {
		for _, r := range texts[name] {
			fmt.Fprintf(&page, "<p>%s</p>", html.EscapeString(string(r)))
			order = append(order, r)
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(page.String()))
	}))
	defer server.Close()

	drawn := map[rune]string{}
	t.Run(family, func(t *testing.T) {
		families := uichrome.Open(t, server.URL, geom.V2(500, 500), 1).Fonts("p")
		for i, r := range order {
			drawn[r] = families[i]
		}
	})

	return drawn
}

// setWith is a set of the machine's fonts that has read those of f, which it does off the frame.
func setWith(installed *fonts.Installed, f computed.Font) *fonts.Set {
	set := fonts.Builtin()
	set.SetSystemFallback(true)
	set.SetInstalled(installed)
	set.Advance(f, "a")
	set.Await()

	return set
}

func fontIn(lang, family string) computed.Font {
	return computed.Font{Family: strings.Split(family, ", "), Size: 16, Weight: 400, Lang: lang}
}

// fontOf is the family of the machine that set draws r with in family and lang, "" where a font of family
// has it, or none has.
func fontOf(set *fonts.Set, lang, family string, r rune) string {
	f := fontIn(lang, family)
	set.Advance(f, string(r))
	set.Await()
	if set.Land() {
		// a font library has just sorted the fonts for lang
		set.Advance(f, string(r))
	}
	for _, fallback := range set.SystemFaces(f) {
		for _, drawn := range fallback.Ranges {
			if drawn.Lo <= r && r <= drawn.Hi {
				return fallback.Face.Family
			}
		}
	}

	return ""
}
