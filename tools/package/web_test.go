package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// tiny writes, in a folder outside ember's clone, a program that uses its ember, and makes
// the folder the test's own.
func tiny(t *testing.T, name, program string) {
	t.Helper()
	clone, err := filepath.Abs(filepath.Join("..", ".."))
	require.NoError(t, err)
	sums, err := os.ReadFile(filepath.Join(clone, "go.sum"))
	require.NoError(t, err)
	module := "module example.com/tiny\n\ngo 1.27.0\n\n" +
		"require github.com/lantervale/ember v0.0.0\n\n" +
		"replace github.com/lantervale/ember => " + clone + "\n"

	t.Chdir(folderOf(t, name))
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "-mod=mod")
	require.NoError(t, os.WriteFile("go.mod", []byte(module), 0o600))
	require.NoError(t, os.WriteFile("go.sum", sums, 0o600))
	require.NoError(t, os.WriteFile("main.go", []byte(program), 0o600))
}

func TestAProgramIsMadeAPageForTheBrowserOnAnySystem(t *testing.T) {
	tiny(t, "Salt & Sea", "package main\n\nfunc main() {}\n")
	var out bytes.Buffer

	require.NoError(t, run(t.Context(), &out, "windows", []string{"-web"}))

	made := filepath.Join("dist", "Salt & Sea-web")
	for _, file := range []string{"main.wasm", "wasm_exec.js", "fs.js", "index.html"} {
		assert.FileExists(t, filepath.Join(made, file))
	}
	shown, err := os.ReadFile(filepath.Join(made, "index.html"))
	require.NoError(t, err)
	assert.Contains(t, string(shown), "<title>Salt &amp; Sea</title>")
	command := regexp.QuoteMeta(fmt.Sprintf("python3 -m http.server -d %q ", made))
	assert.Regexp(t, command+`(80\d\d)\nthen open http://localhost:80\d\d\n$`, out.String())
}

func TestAProgramThatDoesNotBuildLeavesTheLastPage(t *testing.T) {
	tiny(t, "notes", "package main\n\nfunc main() { missing() }\n")
	last := filepath.Join("dist", "notes-web")
	require.NoError(t, os.MkdirAll(last, 0o750))

	err := run(t.Context(), &bytes.Buffer{}, "darwin", []string{"-web"})

	require.ErrorContains(t, err, "undefined: missing")
	left, err := os.ReadDir("dist")
	require.NoError(t, err)
	require.Len(t, left, 1)
	assert.Equal(t, "notes-web", left[0].Name())
}
