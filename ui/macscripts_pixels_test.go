//go:build chrome && gpu

package ui_test

import (
	"runtime"
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

// TestTheScriptsOfAMacLookLikeChrome compares sixteen scripts that a page names no font for, beside a
// sans-serif font and a serif one. The difference is glyph edges (0.0083 measured with Chrome 159,
// 0.0947 with the first font by name), and in Chrome 158 its Malayalam, which it sets otherwise than 159
// (0.0112).
func TestTheScriptsOfAMacLookLikeChrome(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the fonts are the Mac's")
	}

	uichrome.Within(t, "./internal/pages/mac-scripts", 560, 570, 0.014)
}
