//go:build chrome

package chrome_test

import (
	"os"
	"testing"
)

// noCanvasEnv is set by a run whose Chrome never composites a WebGPU
// canvas onto the page, CI's web job on a Linux runner without a GPU
// (#1324): what the canvas shows is drawn and read back there, but the
// page around it never sees it. A check of the page itself skips by this
// variable alone, never by detecting CI, and runs for real on a Mac.
const noCanvasEnv = "EMBER_CHROME_NO_CANVAS"

// noCanvasReason is why a check of the composited canvas is skipped under
// the variable's value, empty when it is not set.
func noCanvasReason(value string) string {
	if value == "" {
		return ""
	}

	return "this run's Chrome never composites the canvas onto the page (" + noCanvasEnv + "=" + value + ")"
}

func skipWithoutCanvas(t *testing.T) {
	t.Helper()

	reason := noCanvasReason(os.Getenv(noCanvasEnv))
	if reason != "" {
		t.Skip(reason)
	}
}

func TestACheckOfTheCompositedCanvasSkipsByTheVariableAlone(t *testing.T) {
	if got := noCanvasReason(""); got != "" {
		t.Fatalf("with the variable unset the check runs, got a reason %q", got)
	}

	got := noCanvasReason("1")
	want := "this run's Chrome never composites the canvas onto the page (EMBER_CHROME_NO_CANVAS=1)"
	if got != want {
		t.Fatalf("reason:\n got %q\nwant %q", got, want)
	}
}
