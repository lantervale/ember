//go:build chrome && gpu

package ui_test

import (
	"runtime"
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

// TestEmojiOfSeveralCharactersLookLikeChrome compares emoji that one character makes and that several do. What
// differs is the letters' edges, a flag letter alone, and two signs in another font of outlines (0.0074
// measured, 0.0599 without the machine's font of emoji).
func TestEmojiOfSeveralCharactersLookLikeChrome(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the font is the Mac's")
	}

	uichrome.Within(t, "./internal/pages/emoji-clusters", 520, 380, 0.0085)
}
