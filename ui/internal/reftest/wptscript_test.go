//go:build !windows && !js

package reftest_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeWPT is a repository whose wpt writes a manifest, and its commit.
func fakeWPT(t *testing.T) (string, string) {
	t.Helper()
	repository := t.TempDir()
	files := map[string]string{
		"wpt":            "import os\nopen(os.path.join(os.path.dirname(__file__), 'MANIFEST.json'), 'w').write('{}')\n",
		"css/a.html":     "a",
		"webgl/big.html": "not needed",
	}
	for name, text := range files {
		path := filepath.Join(repository, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
	}

	git := func(args ...string) string {
		cmd := exec.CommandContext(t.Context(), "git", append([]string{"-C", repository}, args...)...)
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "%s", out)

		return strings.TrimSpace(string(out))
	}
	git("init", "-q")
	git("config", "uploadpack.allowFilter", "true")
	git("config", "uploadpack.allowAnySHA1InWant", "true")
	git("add", ".")
	git("-c", "user.name=test", "-c", "user.email=test@example.com", "commit", "-q", "-m", "wpt")

	return repository, git("rev-parse", "HEAD")
}

// checkOut runs the script into dir with a list whose first line is header.
func checkOut(t *testing.T, repository, dir, header string) (string, error) {
	t.Helper()
	list := filepath.Join(t.TempDir(), "expected.txt")
	require.NoError(t, os.WriteFile(list, []byte(header+"\ncss/a.html ref\n"), 0o600))

	cmd := exec.CommandContext(t.Context(), "sh", "scripts/wpt.sh", dir, list)
	cmd.Env = append(os.Environ(), "EMBER_WPT_REPOSITORY=file://"+repository)
	out, err := cmd.CombinedOutput()

	return string(out), err
}

func TestTheWPTScriptChecksOutTheListsCommit(t *testing.T) {
	repository, commit := fakeWPT(t)
	dir := filepath.Join(t.TempDir(), "wpt")
	header := "# The WPT reftests ember's ui passes, at WPT " + commit + " (decision 0229)."

	for range 2 {
		out, err := checkOut(t, repository, dir, header)
		require.NoError(t, err, out)
	}

	assert.FileExists(t, filepath.Join(dir, "MANIFEST.json"))
	assert.FileExists(t, filepath.Join(dir, "css", "a.html"))
	assert.NoFileExists(t, filepath.Join(dir, "webgl", "big.html"))
}

func TestTheWPTScriptRefusesAListOfNoCommit(t *testing.T) {
	repository, _ := fakeWPT(t)

	out, err := checkOut(t, repository, filepath.Join(t.TempDir(), "wpt"), "# The WPT reftests")

	require.Error(t, err)
	assert.Contains(t, out, "names no WPT commit")
}
