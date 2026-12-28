package fonts //nolint:testpackage // tests unexported internals

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAFileOfRootsStaysWholeAndOursDoesNot(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root may write every file")
	}
	roots, err := os.Open("/etc/passwd")
	require.NoError(t, err)
	defer roots.Close()
	assert.True(t, staysWhole(roots))

	path := filepath.Join(t.TempDir(), "font.ttf")
	require.NoError(t, os.WriteFile(path, []byte("font"), 0o644))
	ours, err := os.Open(path)
	require.NoError(t, err)
	defer ours.Close()
	assert.False(t, staysWhole(ours))
}
