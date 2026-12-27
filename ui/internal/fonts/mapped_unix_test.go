//go:build darwin || linux

package fonts //nolint:testpackage // tests unexported internals

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestADiskThatCanBeWrittenIsNotReadOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "font.ttf")
	require.NoError(t, os.WriteFile(path, []byte("font"), 0o644))
	f, err := os.Open(path)
	require.NoError(t, err)
	defer f.Close()

	assert.False(t, onReadOnlyDisk(f))
}

func TestTheDiskOfMacOSsOwnFontsIsReadOnly(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("only macOS keeps its fonts on a disk of their own")
	}
	f, err := os.Open("/System/Library/Fonts/Geneva.ttf")
	require.NoError(t, err)
	defer f.Close()

	assert.True(t, onReadOnlyDisk(f))
}
