package fonts //nolint:testpackage // tests unexported internals

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/gomono"

	"github.com/lantervale/ember/internal/computed"
)

// TestAFontMappedFromACollectionIsTheOneCopied reads macOS's own collections both ways: the
// tables, one after the other, are the same to the byte.
func TestAFontMappedFromACollectionIsTheOneCopied(t *testing.T) {
	paths, err := filepath.Glob("/System/Library/Fonts/*.ttc")
	require.NoError(t, err)

	const largest = 30 << 20
	tried := 0
	for _, path := range paths {
		info, statErr := os.Stat(path)
		require.NoError(t, statErr)
		if info.Size() > largest {
			continue
		}
		mappedAsCopied(t, path)
		tried++
	}
	assert.Positive(t, tried)
}

func mappedAsCopied(t *testing.T, path string) {
	t.Helper()
	file, err := os.Open(path)
	require.NoError(t, err)
	defer file.Close()
	for _, face := range scanFile(path) {
		version, tables, readErr := tableDirectory(file, face.offset)
		require.NoError(t, readErr)
		copied, copyErr := copyFont(file, version, tables)
		require.NoError(t, copyErr)

		ttf, mapped := mapFont(file, version, tables)
		require.True(t, mapped, path)
		alone, aloneErr := (&Face{file: &face.installedFace, TTF: ttf}).Alone()
		require.NoError(t, aloneErr)
		assert.True(t, string(copied) == string(alone), "%s at %d", path, face.offset)
	}
}

func TestAFontOfACollectionThatCanBeWrittenIsNotMapped(t *testing.T) {
	path := filepath.Join(t.TempDir(), "GoMono.ttc")
	require.NoError(t, os.WriteFile(path, collection(gomono.TTF), 0o644))
	file, err := os.Open(path)
	require.NoError(t, err)
	defer file.Close()
	faces := scanFile(path)
	require.Len(t, faces, 1)
	version, tables, err := tableDirectory(file, faces[0].offset)
	require.NoError(t, err)

	_, mapped := mapFont(file, version, tables)
	assert.False(t, mapped)
}

func TestAMappedFontMeasuresTextInEachScript(t *testing.T) {
	s := installedOnly("/System/Library/Fonts")
	for _, w := range []struct{ family, text string }{
		{"Helvetica", "The office"},
		{"Geeza Pro", "سلام"},
		{"Kohinoor Devanagari", "हिन्दी"},
		{"Hiragino Sans GB", "日本語"},
	} {
		f := computed.Font{Family: []string{w.family}, Size: 16, Weight: 400}
		assert.Positive(t, s.Advance(f, w.text), w.family)
	}
}
