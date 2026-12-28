//go:build gpu && darwin

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The guide's first screen, in a folder of its own outside ember's clone, is made an app;
// macOS opens it, and it draws with the library it holds, the only one it can find: its
// caches are an empty folder.
func TestTheFirstScreenOutsideTheCloneIsAnAppThatOpens(t *testing.T) {
	folder := folderOf(t, "first screen")
	clone, err := filepath.Abs(filepath.Join("..", ".."))
	require.NoError(t, err)
	outside(t, clone, folder)
	t.Chdir(folder)
	t.Setenv("GOWORK", "off")
	t.Setenv("EMBER_WGPU_LIB", "")

	var out bytes.Buffer
	require.NoError(t, run(t.Context(), &out, "darwin", nil), out.String())

	bundle := filepath.Join(folder, "dist", "first screen-darwin-"+runtime.GOARCH, "first screen.app")
	require.DirExists(t, bundle)
	require.NoError(t, exec.CommandContext(t.Context(), "codesign", "--verify", "--strict", bundle).Run())

	picture := filepath.Join(t.TempDir(), "opened.png")
	said := filepath.Join(t.TempDir(), "said.txt")
	opened := exec.CommandContext(
		t.Context(),
		"open", "-W", "-n",
		"--stderr", said,
		"--env", "HOME="+t.TempDir(),
		"--env", "EMBER_CRASH_DIR="+t.TempDir(),
		"--env", "EMBER_HIDDEN=1",
		"--env", "EMBER_CAPTURE="+picture,
		"--env", "EMBER_CAPTURE_FRAME=20",
		bundle,
	)
	require.NoError(t, opened.Run())

	told, _ := os.ReadFile(said)
	drawn, err := os.ReadFile(picture)
	if err != nil && os.Getenv("EMBER_GPU_OPTIONAL") != "" {
		t.Skipf("the app opened and drew nothing, on a machine that may have no GPU: %s", told)
	}
	require.NoError(t, err, string(told))
	assert.NotEmpty(t, drawn)
}

// outside writes in folder the module of a program that uses the ember of clone.
func outside(t *testing.T, clone, folder string) {
	t.Helper()
	program, err := os.ReadFile(filepath.Join(clone, "examples", "61-first-screen", "main.go"))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(folder, "main.go"), program, 0o600))

	for _, args := range [][]string{
		{"mod", "init", "example.com/first"},
		{"mod", "edit", "-require=github.com/lantervale/ember@v0.0.0", "-replace=github.com/lantervale/ember=" + clone},
		{"mod", "tidy"},
	} {
		c := exec.CommandContext(t.Context(), "go", args...)
		c.Dir = folder
		c.Env = append(os.Environ(), "GOWORK=off")
		said, failed := c.CombinedOutput()
		require.NoError(t, failed, string(said))
	}
}
