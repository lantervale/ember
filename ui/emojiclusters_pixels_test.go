//go:build chrome && gpu

package ui_test

import (
	"runtime"
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

// TestEmojiOfSeveralCharactersLookLikeChrome compares emoji that one character makes and that several do. What
// differs on macOS is the letters' edges, a flag letter alone, and two signs in another font of outlines (0.0074
// measured, 0.0599 without the machine's font of emoji). On Linux the letters are heavier than Chrome's, emoji are
// a little narrower, and some signs are of another font (0.0284, 0.0803 without that font).
func TestEmojiOfSeveralCharactersLookLikeChrome(t *testing.T) {
	within, compared := map[string]float64{"darwin": 0.0085, "linux": 0.032}[runtime.GOOS]
	if !compared {
		t.Skip("the font is the Mac's and Linux's")
	}

	uichrome.Within(t, "./internal/pages/emoji-clusters", 520, 380, within)
}
