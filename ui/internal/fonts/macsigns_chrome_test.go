//go:build chrome

package fonts_test

import (
	"runtime"
	"slices"
	"testing"
	"unicode"

	"github.com/lantervale/ember/ui/internal/fonts"
)

// undrawn are the faces of macOS that ember leaves out: pictures, and those it keeps for its own use,
// whose names begin with a full stop.
func undrawn(family string) bool {
	return family == "" || family[0] == '.' || family == "Apple Color Emoji" || family == "PingFang SC"
}

// TestASignIsInTheFaceOfChromeOnAMac asks Chrome the face of every sign from U+2000 to U+2BFF beside a font
// of each kind, and ember the same, as in a browser's page: the machine's faces before Go Mono.
func TestASignIsInTheFaceOfChromeOnAMac(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the faces are the Mac's")
	}
	installed := fonts.ScanSystem().Wait()
	texts := signsByBlock()
	var names []string
	for name := range texts {
		names = append(names, name)
	}
	slices.Sort(names)

	for _, family := range []string{"Helvetica", "Times", "Menlo"} {
		chromes := fontsInChrome(t, "", family, names, texts)
		set := setWith(installed, fontIn("", family))
		set.SetMachineFirst(true)
		asked, alike := 0, 0
		for _, name := range names {
			for _, r := range texts[name] {
				want := chromes[r]
				got := fontOf(set, "", family, r)
				if undrawn(want) || got == "" || want == family {
					continue // no face of the machine, or one of the text's
				}
				asked++
				if got == want {
					alike++
					continue
				}
				t.Logf("beside %s: %c %U is in %s, Chrome's in %s", family, r, r, got, want)
			}
		}
		t.Logf("beside %s: %d of %d alike", family, alike, asked)
		if asked < 300 || float64(alike) < 0.97*float64(asked) {
			t.Errorf("beside %s: %d of %d in the faces of Chrome", family, alike, asked)
		}
	}
}

// signsByBlock are the signs of no script from U+2000 to U+2BFF, by the hundreds of their code points.
func signsByBlock() map[string][]rune {
	signs := map[string][]rune{}
	for r := rune(0x2000); r <= 0x2BFF; r++ {
		if unicode.Is(unicode.Common, r) && unicode.IsGraphic(r) && !unicode.IsSpace(r) {
			block := string("0123456789AB"[(r-0x2000)>>8])
			signs[block] = append(signs[block], r)
		}
	}

	return signs
}
