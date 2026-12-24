//go:build chrome

package chrome

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const olderChrome = "Google Chrome 157.0.8000.1"

func TestOnlyThePinnedChromeRunsUnlessAskedOtherwise(t *testing.T) {
	self, err := os.Executable()
	require.NoError(t, err)

	t.Setenv("EMBER_FAKE_CHROME", "version:"+pinnedName())
	line, refused := verdict(self, "")
	assert.False(t, refused)
	assert.Equal(t, "chrome: "+pinnedName(), line)

	t.Setenv("EMBER_FAKE_CHROME", "version:"+olderChrome)
	line, refused = verdict(self, "")
	assert.True(t, refused)
	assert.Contains(t, line, olderChrome)
	assert.Contains(t, line, "task chrome")
	assert.Contains(t, line, otherEnv+"=157")

	line, refused = verdict(self, "157")
	assert.False(t, refused)
	assert.Contains(t, line, olderChrome, "the version is still told")

	_, refused = verdict(self, "156")
	assert.True(t, refused, "another version than the one asked for")

	line, refused = verdict(filepath.Join(t.TempDir(), "none"), "157")
	assert.True(t, refused, "no Chrome at all")
	assert.Contains(t, line, "task chrome")
}

// A test binary asked to run on another Chrome ends at the first page.
func TestAnotherChromeEndsTheTestProgram(t *testing.T) {
	if os.Getenv("EMBER_CHECKED_CHILD") == "1" {
		_, _ = checkedBrowser(), checkedBrowser()

		return
	}
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in for Chrome is a shell script")
	}

	run := func(other string) (string, error) {
		self, err := os.Executable()
		require.NoError(t, err)
		fake := filepath.Join(t.TempDir(), "chrome")
		script := "#!/bin/sh\necho '" + olderChrome + "'\n"
		require.NoError(t, os.WriteFile(fake, []byte(script), 0o700)) //nolint:gosec // a browser has to be executable

		child := exec.CommandContext(t.Context(), self, "-test.run=^TestAnotherChromeEndsTheTestProgram$")
		child.Env = append(os.Environ(), "EMBER_CHECKED_CHILD=1", "EMBER_CHROME="+fake, otherEnv+"="+other)
		out, err := child.CombinedOutput()

		return string(out), err
	}

	said, err := run("")
	require.Error(t, err)
	assert.Contains(t, said, "not the pinned")
	assert.NotContains(t, said, "FAIL", "one line, and no test's failure")

	said, err = run("157")
	require.NoError(t, err)
	assert.Contains(t, said, olderChrome)
}
