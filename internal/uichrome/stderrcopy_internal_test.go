//go:build chrome

package uichrome

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAOneShotChromesWordsAreCopiedWholeToAFileWhenAsked(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("EMBER_CHROME_STDERR_DIR", dir)
	var words bytes.Buffer

	sink, closeCopy := stderrCopy(&words)
	_, err := sink.Write([]byte("first\nlast\n"))
	require.NoError(t, err)
	closeCopy()

	files, err := filepath.Glob(filepath.Join(dir, "chrome-*.log"))
	require.NoError(t, err)
	require.Len(t, files, 1)
	kept, err := os.ReadFile(files[0])
	require.NoError(t, err)
	assert.Equal(t, "first\nlast\n", string(kept))
	assert.Equal(t, "first\nlast\n", words.String())
}

func TestWithoutAFolderAOneShotChromesWordsStayInMemoryOnly(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("EMBER_CHROME_STDERR_DIR", "")
	var words bytes.Buffer

	sink, closeCopy := stderrCopy(&words)
	_, err := sink.Write([]byte("only"))
	require.NoError(t, err)
	closeCopy()

	files, err := filepath.Glob(filepath.Join(dir, "chrome-*.log"))
	require.NoError(t, err)
	assert.Empty(t, files)
	assert.Equal(t, "only", words.String())
}
