package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/wgpufetch"
)

func TestALibraryAlreadyThereIsNotFetchedAgain(t *testing.T) {
	file := filepath.Join(t.TempDir(), "lib")
	require.NoError(t, os.WriteFile(file, []byte("the library"), 0o600))
	var out bytes.Buffer

	err := fetch(t.Context(), &out, wgpufetch.Release{Version: "v1"}, file)

	require.NoError(t, err)
	assert.Equal(t, "wgpu-native v1 is already there: "+file+"\n", out.String())
}

func TestAFetchThatFailsSaysWhy(t *testing.T) {
	file := filepath.Join(t.TempDir(), "lib")

	err := fetch(t.Context(), &bytes.Buffer{}, wgpufetch.Release{Version: "v1"}, file)

	require.ErrorIs(t, err, wgpufetch.ErrNoBuild)
	assert.NoFileExists(t, file)
}
