//go:build chrome && gpu

package ui_test

import (
	"runtime"
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

// TestTextOfAWebPageHasChromesWeightInEveryTone compares text in greys and colours on a screen of one pixel a point
// and on one of two. On macOS 0.0161 and 0.0088 are measured, and 0.0186 and 0.0096 with one weight for every tone;
// on Windows 0.0347 and 0.0148, and 0.0351 and 0.0171.
func TestTextOfAWebPageHasChromesWeightInEveryTone(t *testing.T) {
	bars, measured := map[string]map[string]float64{
		"darwin":  {"1": 0.0175, "2": 0.0093},
		"windows": {"1": 0.0350, "2": 0.0155},
	}[runtime.GOOS]
	if !measured {
		t.Skip("the weights are those of Chrome on macOS and on Windows")
	}

	for scale, within := range bars {
		t.Run(scale+"x", func(t *testing.T) {
			t.Setenv("EMBER_SCALE", scale)

			uichrome.Within(t, "./internal/pages/text-tones", 560, 420, within)
		})
	}
}
