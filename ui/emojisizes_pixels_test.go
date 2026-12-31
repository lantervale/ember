//go:build chrome && gpu

package ui_test

import (
	"runtime"
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

// TestEmojiInSmallTextLookLikeChrome compares emoji in text of 8 to 32 pixels on a screen of one pixel a point and
// on one of two: 0.0127 and 0.0054 measured, which are the edges of letters and pictures.
func TestEmojiInSmallTextLookLikeChrome(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the font is the Mac's")
	}

	for scale, within := range map[string]float64{"1": 0.014, "2": 0.006} {
		t.Run(scale+"x", func(t *testing.T) {
			t.Setenv("EMBER_SCALE", scale)

			uichrome.Within(t, "./internal/pages/emoji-sizes", 440, 300, within)
		})
	}
}
