//go:build chrome && gpu

package ui_test

import (
	"runtime"
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

// TestTheScriptsOfAMacLookLikeChrome compares sixteen scripts that a page names no font for, beside a
// sans-serif font and a serif one. The difference is glyph edges, Tibetan beside the one and Sinhala
// beside the other, for which Chrome has a face that ember does not shape yet, and a conjunct of
// Malayalam and one of Kannada (0.0168 measured with Chrome 158 and 159, 0.0947 with the first font by name).
func TestTheScriptsOfAMacLookLikeChrome(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the fonts are the Mac's")
	}

	uichrome.Within(t, "./internal/pages/mac-scripts", 560, 570, 0.02)
}
