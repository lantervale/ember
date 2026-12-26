package reftest_test

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/reftest"
)

// fakeWorker names the folder where a worker of these tests marks the pages it was given.
const fakeWorker = "EMBER_REFTEST_FAKE_WORKER"

// TestFakeWorker is no test but the worker the ones below run: it draws every page, hangs
// on "always.html", and on "once.html" the first time.
func TestFakeWorker(t *testing.T) {
	marks := os.Getenv(fakeWorker)
	if marks == "" {
		t.Skip("run by the tests of a page that hangs")
	}

	pages := bufio.NewScanner(os.Stdin)
	for pages.Scan() {
		page, _, _ := strings.Cut(pages.Text(), "\t")
		mark := filepath.Join(marks, page)
		_, err := os.Stat(mark)
		first := err != nil
		require.NoError(t, os.WriteFile(mark, nil, 0o600))

		if page == "always.html" || page == "once.html" && first {
			hangHere()
		}
		fmt.Fprintf(os.Stdout, "%s\t%s\t\n", reftest.Drawn, page)
	}
}

func hangHere() { time.Sleep(time.Minute) }

func TestAPageThatHangsIsDrawnOnceMore(t *testing.T) {
	t.Setenv(fakeWorker, t.TempDir())
	hung := map[string]string{}
	r := &reftest.Renderer{
		Binary:  os.Args[0],
		Args:    []string{"-test.run=^TestFakeWorker$"},
		Out:     t.TempDir(),
		Workers: 1,
		Timeout: 2 * time.Second,
		Hung:    func(page, detail string) { hung[page] = detail },
	}

	got := r.Render(t.Context(), []string{"before.html", "once.html", "always.html", "after.html"})

	assert.Equal(t, reftest.Drawn, got["before.html"].Kind)
	assert.Equal(t, reftest.Drawn, got["once.html"].Kind, "drawn the second time")
	assert.Equal(t, reftest.Failed, got["always.html"].Kind, "hung twice")
	assert.Contains(t, got["always.html"].Detail, "timed out after 2s")
	assert.Equal(t, reftest.Drawn, got["after.html"].Kind, "a new worker takes the next")

	assert.Len(t, hung, 2)
	assert.Contains(t, hung["once.html"], "timed out after 2s")
	if runtime.GOOS == "windows" {
		return
	}
	trace, err := os.ReadFile(strings.TrimSuffix(r.Picture("once.html"), ".png") + ".hung.txt")
	require.NoError(t, err)
	assert.Contains(t, string(trace), "hangHere", "where the worker was")
}
