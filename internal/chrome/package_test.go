//go:build chrome

package chrome_test

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/chrome"
)

// The guide's first screen, in a folder of its own outside ember's clone, is made a page by
// the command a program's author runs, and Chrome draws it.
func TestTheFirstScreenOutsideTheCloneIsAPageThatDraws(t *testing.T) {
	clone, err := filepath.Abs(filepath.Join("..", ".."))
	require.NoError(t, err)
	folder := t.TempDir()
	program, err := os.ReadFile(filepath.Join(clone, "examples", "61-first-screen", "main.go"))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(folder, "main.go"), program, 0o600))

	inFolder := func(args ...string) {
		t.Helper()
		c := exec.CommandContext(context.Background(), "go", args...)
		c.Dir = folder
		c.Env = append(os.Environ(), "GOWORK=off")
		text, failed := c.CombinedOutput()
		require.NoError(t, failed, string(text))
	}
	inFolder("mod", "init", "example.com/first")
	inFolder("mod", "edit", "-require=github.com/lantervale/ember@v0.0.0", "-replace=github.com/lantervale/ember="+clone)
	inFolder("mod", "tidy")
	inFolder("run", "github.com/lantervale/ember/tools/package", "-web", "-name", "first")

	srv := httptest.NewServer(http.FileServer(http.Dir(filepath.Join(folder, "dist", "first-web"))))
	defer srv.Close()
	b, err := chrome.Launch(480, 300, 1)
	require.NoError(t, err)
	defer b.Close()
	require.NoError(t, b.Navigate(srv.URL))

	drawn := func() bool {
		shot, failed := b.Screenshot()
		if failed != nil {
			return false
		}
		picture, failed := png.Decode(bytes.NewReader(shot))

		return failed == nil && coloursOf(picture) > 20
	}
	assert.Eventually(t, drawn, time.Minute, time.Second, "the text's edges alone have more colours than a blank page")

	var stopped string
	require.NoError(t, b.Eval(`window.emberError || ""`, &stopped))
	assert.Empty(t, stopped)
}

func coloursOf(picture image.Image) int {
	seen := map[[3]uint32]bool{}
	bounds := picture.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := picture.At(x, y).RGBA()
			seen[[3]uint32{r, g, b}] = true
		}
	}

	return len(seen)
}
