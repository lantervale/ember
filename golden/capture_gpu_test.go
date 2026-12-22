//go:build gpu

package golden //nolint:testpackage // runs scenes through the unexported run

import (
	"bytes"
	"context"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestACaptureIsTheSamePictureWithOnlyItsFrameDrawn holds decision 0072:
// a hidden still capture ticks the frames before the captured one without
// drawing them, and the picture is byte for byte the one every frame
// drawn gives; 45-probes' slimes wait on their light probes, answered
// from the frames drawn.
func TestACaptureIsTheSamePictureWithOnlyItsFrameDrawn(t *testing.T) {
	for _, s := range []Scene{
		{Name: "lights2d", Pkg: "examples/internal/lights2d", Frame: 12},
		{Name: "45-probes", Pkg: "examples/45-probes", Frame: 8},
		{Name: "look3d", Pkg: "examples/internal/look3d", Frame: 6},
		{Name: "10-multi-window", Pkg: "examples/10-multi-window", Frame: 6},
	} {
		t.Run(s.Name, func(t *testing.T) {
			shoot := func(name string, env ...string) string {
				dir := t.TempDir()
				shot := filepath.Join(dir, name+".png")
				s.Env = env
				if out, _, err := run(context.Background(), "..", s, built(t, s, dir), shot, dir); err != nil {
					if os.Getenv(optionalEnv) == "1" && strings.Contains(string(out), "no graphics adapter") {
						t.Skipf("no GPU adapter here, and %s=1: %s", optionalEnv, out)
					}
					t.Fatalf("%v: %s", err, out)
				}
				return shot
			}
			every, one := shoot("every", "EMBER_CAPTURE_DRAW=all"), shoot("one")
			for n := 1; ; n++ {
				want, err := os.ReadFile(windowShot(every, n))
				if err != nil {
					if n == 1 {
						t.Fatal("no capture")
					}
					return
				}
				got, err := os.ReadFile(windowShot(one, n))
				if err != nil || !bytes.Equal(got, want) {
					t.Errorf("window %d differs with only frame %d drawn (%v)", n, s.Frame, err)
				}
			}
		})
	}
}

// TestAHiddenCaptureAnswersAProbeTheSameFrameWhateverTheGPUsPace holds
// what TestACaptureIsTheSamePictureWithOnlyItsFrameDrawn needs of a
// probed scene: a hidden capture waits for the GPU after a frame the game
// reads back, so a probe asked on a frame is answered on the one after
// its draw, drawn every frame or only its own, on an M1 as on an M4
// (#865).
func TestAHiddenCaptureAnswersAProbeTheSameFrameWhateverTheGPUsPace(t *testing.T) {
	s := Scene{Name: "probed", Pkg: "golden/testdata/probed", Frame: 6}
	answered := func(env ...string) string {
		dir := t.TempDir()
		s.Env = env
		out, _, err := run(context.Background(), "..", s, built(t, s, dir), filepath.Join(dir, "probed.png"), dir)
		if err != nil {
			if os.Getenv(optionalEnv) == "1" && strings.Contains(string(out), "no graphics adapter") {
				t.Skipf("no GPU adapter here, and %s=1: %s", optionalEnv, out)
			}
			t.Fatalf("%v: %s", err, out)
		}
		_, line, ok := strings.Cut(string(out), "probe answered at ")
		if !ok {
			t.Fatalf("the probe is answered: %s", out)
		}
		line, _, _ = strings.Cut(line, "\n")
		return line
	}

	for range 3 {
		every, one := answered("EMBER_CAPTURE_DRAW=all"), answered()
		if every != "frame 3" || one != "frame 3" {
			t.Fatalf("asked on frame 1, drawn, answered by the draw of frame 2, seen by frame 3: every %q, one %q", every, one)
		}
	}
}

// TestAHiddenCaptureKeepsTheSizeTheWindowAsked captures a window larger
// than the screen: Windows fits a window to its screen, a hidden one too,
// and the capture came out at the screen's size.
func TestAHiddenCaptureKeepsTheSizeTheWindowAsked(t *testing.T) {
	dir := t.TempDir()
	shot := filepath.Join(dir, "large.png")
	s := Scene{Name: "large", Pkg: "golden/testdata/large", Frame: 2}
	if out, _, err := run(context.Background(), "..", s, built(t, s, dir), shot, dir); err != nil {
		if os.Getenv(optionalEnv) == "1" && strings.Contains(string(out), "no graphics adapter") {
			t.Skipf("no GPU adapter here, and %s=1: %s", optionalEnv, out)
		}
		t.Fatalf("%v: %s", err, out)
	}
	f, err := os.Open(shot)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	c, err := png.DecodeConfig(f)
	if err != nil {
		t.Fatal(err)
	}
	if c.Width != 4800 || c.Height != 2800 {
		t.Fatalf("a 2400×1400 window at 2 pixels a point is 4800×2800: got %d×%d", c.Width, c.Height)
	}
}
