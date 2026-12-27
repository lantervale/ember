package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestALibraryAlreadyThereIsNotFetchedAgain(t *testing.T) {
	file := filepath.Join(t.TempDir(), "lib")
	require.NoError(t, os.WriteFile(file, []byte("the library"), 0o600))
	var out bytes.Buffer

	err := fetch(t.Context(), &out, release{Version: "v1"}, file)

	require.NoError(t, err)
	assert.Equal(t, "wgpu-native v1 is already there: "+file+"\n", out.String())
}

func TestAFetchThatFailsSaysWhy(t *testing.T) {
	file := filepath.Join(t.TempDir(), "lib")

	err := fetch(t.Context(), &bytes.Buffer{}, release{Version: "v1"}, file)

	require.ErrorIs(t, err, errNoBuild)
	assert.NoFileExists(t, file)
}
