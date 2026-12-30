//go:build chrome && gpu

package ui_test

import (
	"runtime"
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/ui/internal/fonts"
)

// TestTheSystemFallbackLooksLikeChrome compares the page of text drawn
// with macOS's faces with Chrome's screenshot of it, where the machine
// has the faces both fall back to. The difference is glyph edges, the
// Han of the line without a language, which Chrome draws in PingFang SC
// and ui in Hiragino Sans GB, and Geeza Pro's Arabic, which Chrome joins
// by its morx table and ui by its presentation forms (0.0104 measured
// with Chrome 158). From macOS 26.6 the machine draws that line's kana in
// PingFang SC too, and the page leaves the line out (0.0079 measured).
func TestTheSystemFallbackLooksLikeChrome(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the platform's fallback is compared on macOS")
	}
	idx := fonts.ScanSystem().Wait()
	for _, f := range []string{"Hiragino Sans", "Hiragino Kaku Gothic ProN", "Hiragino Mincho ProN", "Apple SD Gothic Neo",
		"Geeza Pro", "Songti SC"} {
		if !idx.Has(f) {
			t.Skipf("%s is not installed", f)
		}
	}
	d := uichrome.Within(t, "./internal/pages/system-fallback", 360, 260, 0.012)
	t.Logf("mean %.4f", d.Mean)
}

// TestThaiOnAMacLooksLikeChrome compares Thai in Thonburi, whose morx table joins each letter and its
// marks: a mark that is not joined has a dotted circle under it. The difference is glyph edges (0.0084
// measured with Chrome 158 and 159, 0.0322 with the marks apart).
func TestThaiOnAMacLooksLikeChrome(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("Thonburi is the Mac's")
	}

	uichrome.Within(t, "./internal/pages/mac-thai", 440, 230, 0.012)
}
