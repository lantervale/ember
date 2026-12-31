//go:build chrome && gpu

package ui_test

import (
	"runtime"
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

// TestEmojiInSmallTextLookLikeChrome compares emoji in text of 8 to 32 pixels on a screen of one pixel a point and
// on one of two.
func TestEmojiInSmallTextLookLikeChrome(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the font is the Mac's")
	}

	for _, scale := range []string{"1", "2"} {
		t.Run(scale+"x", func(t *testing.T) {
			t.Setenv("EMBER_SCALE", scale)

			uichrome.Within(t, "./internal/pages/emoji-sizes", 440, 300, 0.02)
		})
	}
}
