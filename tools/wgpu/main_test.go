package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/wgpulib"
)

func TestALibraryAlreadyThereIsNotFetchedAgain(t *testing.T) {
	file := filepath.Join(t.TempDir(), "lib")
	require.NoError(t, os.WriteFile(file, []byte("the library"), 0o600))
	var out bytes.Buffer

	err := fetch(t.Context(), &out, wgpulib.Release{Version: "v1"}, file)

	require.NoError(t, err)
	assert.Equal(t, "wgpu-native v1 is already there: "+file+"\n", out.String())
}

func TestAFetchThatFailsSaysWhy(t *testing.T) {
	file := filepath.Join(t.TempDir(), "lib")

	err := fetch(t.Context(), &bytes.Buffer{}, wgpulib.Release{Version: "v1"}, file)

	require.ErrorIs(t, err, wgpulib.ErrNoBuild)
	assert.NoFileExists(t, file)
}
