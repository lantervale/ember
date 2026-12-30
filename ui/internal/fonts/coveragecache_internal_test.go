package fonts

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/lantervale/ember/caches"
)

func TestTheCharactersOfTheMachinesFontsAreToldAsTheyAreRead(t *testing.T) {
	told := func() caches.Stats {
		for _, stats := range caches.Shared.Stats() {
			if stats.Name == "characters of the machine's fonts" {
				return stats
			}
		}
		t.Fatal("not listed")

		return caches.Stats{}
	}
	path := filepath.Join(t.TempDir(), "go.ttf")
	require.NoError(t, os.WriteFile(path, goregular.TTF, 0o600))
	before := told()

	read := (&installedFace{path: path}).coverage()

	assert.True(t, read.has('a'))
	assert.Equal(t, before.Entries+1, told().Entries)
	assert.Greater(t, told().Bytes, before.Bytes)
}
