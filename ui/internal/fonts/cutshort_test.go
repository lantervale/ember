package fonts //nolint:testpackage // tests unexported internals

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/lantervale/ember/internal/computed"
)

func TestAFontCutShortAfterItWasOpenedStillDraws(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Go-Regular.ttf")
	require.NoError(t, os.WriteFile(path, goregular.TTF, 0o644))
	s := installedOnly(dir)
	f := computed.Font{Family: []string{"Go"}, Size: 16, Weight: 400}
	opened := s.Advance(f, "a")
	require.Positive(t, opened)

	require.NoError(t, os.Truncate(path, 1000))
	assert.Equal(t, Builtin().Advance(f, "Quick, jumps & foxes!"), s.Advance(f, "Quick, jumps & foxes!"))
	face := s.faces[0]
	assert.Equal(t, goregular.TTF, face.TTF)
}

func TestListingFontsReadsNoneWhole(t *testing.T) {
	dir := fontDir(t, nil)
	require.Positive(t, installedOnly(dir).installed.Families())

	readOnce.Lock()
	defer readOnce.Unlock()
	for key := range readOnce.fonts {
		assert.False(t, strings.HasPrefix(key, dir), "%s is read", key)
	}
}
