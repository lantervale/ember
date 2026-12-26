//go:build chrome

package chrome

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChromesWordsAreCopiedWholeToAFileWhenAsked(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(stderrDirEnv, dir)
	var b Browser

	cmd := b.command("/bin/sh", "-c", "echo first >&2; echo last >&2")
	require.NoError(t, cmd.Run())
	b.closeStderrFile()

	files, err := filepath.Glob(filepath.Join(dir, "chrome-*.log"))
	require.NoError(t, err)
	require.Len(t, files, 1)
	kept, err := os.ReadFile(files[0])
	require.NoError(t, err)
	assert.Equal(t, "first\nlast\n", string(kept))
	assert.Equal(t, "first\nlast", b.said.Said())
}

func TestWithoutAFolderChromesWordsStayInMemoryOnly(t *testing.T) {
	t.Setenv(stderrDirEnv, "")
	var b Browser

	cmd := b.command("/bin/sh", "-c", "echo only >&2")
	require.NoError(t, cmd.Run())
	b.closeStderrFile()

	assert.Nil(t, b.stderrFile)
	assert.Equal(t, "only", b.said.Said())
}
