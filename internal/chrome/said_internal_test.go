//go:build chrome

package chrome

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const sandboxRefused = "[1225/150000.000:FATAL:zygote_host_impl_linux.cc(128)] No usable sandbox!"

func TestWhatChromeSaidKeepsItsLastWords(t *testing.T) {
	t.Parallel()
	var said words
	noise := strings.Repeat("a", 2*keptWords)

	_, err := said.Write([]byte(noise))
	require.NoError(t, err)
	_, err = said.Write([]byte(sandboxRefused + "\n"))
	require.NoError(t, err)

	last := said.Said()
	assert.True(t, strings.HasSuffix(last, sandboxRefused), last)
	assert.LessOrEqual(t, len(last), keptWords)
}

func TestNoPortNamesWhatChromeSaid(t *testing.T) {
	t.Parallel()
	b := &Browser{dir: t.TempDir()}
	_, err := b.said.Write([]byte(sandboxRefused + "\n"))
	require.NoError(t, err)

	_, err = b.portWithin(50 * time.Millisecond)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "no DevTools port")
	assert.Contains(t, err.Error(), "No usable sandbox!")
}

func TestNoPortSaysWhenChromePrintedNothing(t *testing.T) {
	t.Parallel()
	b := &Browser{dir: t.TempDir()}

	_, err := b.portWithin(50 * time.Millisecond)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "printed nothing")
}

func TestThePortFileEndsTheWait(t *testing.T) {
	t.Parallel()
	b := &Browser{dir: t.TempDir()}
	file := filepath.Join(b.dir, "DevToolsActivePort")
	require.NoError(t, os.WriteFile(file, []byte("9222\n/devtools/browser/abc"), 0o600))

	port, err := b.portWithin(time.Second)

	require.NoError(t, err)
	assert.Equal(t, "9222", port)
}
