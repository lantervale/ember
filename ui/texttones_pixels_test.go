//go:build chrome && gpu

package ui_test

import (
	"runtime"
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

// TestTextOfAWebPageHasChromesWeightInEveryTone compares text in greys and colours on a screen of one pixel a point
// and on one of two: 0.0161 and 0.0088 measured, 0.0186 and 0.0096 with one weight for every tone.
func TestTextOfAWebPageHasChromesWeightInEveryTone(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the weights are those of Chrome on macOS")
	}

	for scale, within := range map[string]float64{"1": 0.0175, "2": 0.0093} {
		t.Run(scale+"x", func(t *testing.T) {
			t.Setenv("EMBER_SCALE", scale)

			uichrome.Within(t, "./internal/pages/text-tones", 560, 420, within)
		})
	}
}
