//go:build chrome && gpu

package ui_test

import (
	"runtime"
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

// TestEmojiOfSeveralCharactersLookLikeChrome compares emoji that one character makes and that several do. What
// differs is a keycap, a victory hand and what a selector makes an emoji (0.0236 measured, 0.0599 without the
// machine's font of emoji).
func TestEmojiOfSeveralCharactersLookLikeChrome(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the font is the Mac's")
	}

	uichrome.Within(t, "./internal/pages/emoji-clusters", 520, 380, 0.026)
}
