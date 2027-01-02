//go:build gpu

package reftest_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/lantervale/ember/ui/internal/reftest"
)

// expected is the gate's list: the reftests that pass now.
const expected = "testdata/expected.txt"

// failingOnAMac are the tests of the list that fail in a Mac's faces, which CI does not draw.
const failingOnAMac = "testdata/failing-mac.txt"

// checkout is the WPT checkout: EMBER_WPT, else light's beside ember
// (task wpt:setup in light). Without one the gate is skipped.
func checkout(t *testing.T) string {
	t.Helper()
	root := os.Getenv("EMBER_WPT")
	if root == "" {
		root = filepath.Join("..", "..", "..", "..", "light", ".wpt", "wpt")
	}
	if _, err := os.Stat(filepath.Join(root, "MANIFEST.json")); err != nil {
		t.Skipf("no WPT checkout at %s (EMBER_WPT): %v", root, err)
	}
	return root
}

// dirsAsked are the folders EMBER_REFTEST_DIRS names by commas, else the default ones.
func dirsAsked() []string {
	if named := os.Getenv("EMBER_REFTEST_DIRS"); named != "" {
		return strings.Split(named, ",")
	}

	return reftest.Dirs
}

// survey draws the tests only lists ("" for every test of the
// directories EMBER_REFTEST_DIRS names by commas, else the default ones),
// in ember's own faces or a Mac's (EMBER_REFTEST_FACES=mac), and decides
// them; the pictures go to EMBER_REFTEST_OUT, else a test folder.
func survey(t *testing.T, root, only string) ([]reftest.Result, *reftest.Renderer) {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "run")
	build := exec.CommandContext(t.Context(), "go", "build", "-o", bin, "./run")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building the runner: %v\n%s", err, out)
	}
	out := os.Getenv("EMBER_REFTEST_OUT")
	if out == "" {
		out = t.TempDir()
	}
	r := &reftest.Runner{Root: root, Dirs: dirsAsked(), Only: only, Renderer: reftest.Renderer{
		Binary: bin, Args: []string{"-worker", "-wpt", root}, Root: root, Out: out,
		Workers: min(4, runtime.NumCPU()), Timeout: 30 * time.Second,
	}}
	r.Renderer.Hung = func(page, detail string) {
		t.Logf("%s hung and is drawn again: %s", page, detail)
		logTrace(t, r.Renderer.Picture(page))
	}

	results, missing, err := r.Run(context.WithoutCancel(t.Context()))
	if err != nil {
		t.Fatal(err)
	}
	if len(missing) > 0 {
		t.Fatalf("the checkout has no reftest in %s", strings.Join(missing, ", "))
	}
	return results, &r.Renderer
}

// TestReftestsStillPass draws every test of the gate's list marked ref in the folders asked for, and its references,
// and fails for each that no longer matches them. In a Mac's faces it knows those that fail today.
func TestReftestsStillPass(t *testing.T) {
	root := checkout(t)
	want, err := reftest.ReadExpectations(expected)
	if err != nil {
		t.Fatal(err)
	}
	held := reftest.Held{Listed: want, Dirs: dirsAsked()}
	if reftest.InMacFaces() {
		held.Failing, err = reftest.ReadExpectations(failingOnAMac)
		if err != nil {
			t.Fatal(err)
		}
	}

	start := time.Now()
	results, _ := survey(t, root, expected)
	for _, line := range held.Broken(results) {
		t.Error(line)
	}

	passing := 0
	for _, r := range results {
		if want[r.Path].Ref && r.Status == reftest.Pass {
			passing++
		}
	}
	drawnIn := "ember's own faces"
	if reftest.InMacFaces() {
		drawnIn = "a Mac's faces"
	}
	took := time.Since(start).Round(time.Second)
	t.Logf("%d reftests pass in %s, in %s (WPT %s)", passing, drawnIn, took, reftest.Commit(root))
}

// logTrace logs where the worker that hung drawing picture was: the folder the trace is in
// may go with the test.
func logTrace(t *testing.T, picture string) {
	t.Helper()

	trace, err := os.ReadFile(strings.TrimSuffix(picture, ".png") + ".hung.txt")
	if err != nil {
		t.Logf("no trace of its worker: %v", err)
		return
	}

	t.Logf("its worker's goroutines:\n%s", trace)
}
