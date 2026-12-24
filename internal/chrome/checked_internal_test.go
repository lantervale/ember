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

// standIn is a program that answers --version with said, as a Chrome does.
func standIn(t *testing.T, said string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in for Chrome is a shell script")
	}

	exe := filepath.Join(t.TempDir(), "chrome")
	script := "#!/bin/sh\necho '" + said + "'\n"
	require.NoError(t, os.WriteFile(exe, []byte(script), 0o700))

	return exe
}

// The pinned build is told by its executable: a page's user agent says
// 158.0.0.0 of every 158.
func TestThePinnedChromeIsToldByItsExecutable(t *testing.T) {
	for said, want := range map[string]bool{
		PinnedName():                  true,
		PinnedName() + "1":            false,
		"Google Chrome 158.0.8127.37": false,
	} {
		name, isPinned, err := Told(standIn(t, said))

		require.NoError(t, err)
		assert.Equal(t, want, isPinned, said)
		assert.Equal(t, said, name)
	}
}

func TestThePinnedChromeOfWindowsIsToldByTheFolderBesideIt(t *testing.T) {
	folder := t.TempDir()
	exe := filepath.Join(folder, "chrome.exe")
	require.NoError(t, os.WriteFile(exe, nil, 0o600))
	require.NoError(t, os.Mkdir(filepath.Join(folder, PinnedVersion()), 0o750))

	_, isPinned, err := Told(exe)

	require.NoError(t, err)
	assert.True(t, isPinned)
}

func TestOnlyThePinnedChromeRunsUnlessAskedOtherwise(t *testing.T) {
	line, refused := verdict(standIn(t, PinnedName()), "")
	assert.False(t, refused)
	assert.Equal(t, "chrome: "+PinnedName(), line)

	older := standIn(t, olderChrome)
	line, refused = verdict(older, "")
	assert.True(t, refused)
	assert.Contains(t, line, olderChrome)
	assert.Contains(t, line, "task chrome")
	assert.Contains(t, line, otherEnv+"=157")

	line, refused = verdict(older, "157")
	assert.False(t, refused)
	assert.Contains(t, line, olderChrome, "the version is still told")

	_, refused = verdict(older, "156")
	assert.True(t, refused, "another version than the one asked for")

	line, refused = verdict(filepath.Join(t.TempDir(), "none"), "157")
	assert.True(t, refused, "no Chrome at all")
	assert.Contains(t, line, "task chrome")
}

// childEnv has the test below start a page, in the program it runs again.
const childEnv = "EMBER_CHECKED_CHILD"

// A test program given another Chrome ends at the first page.
func TestAnotherChromeEndsTheTestProgram(t *testing.T) {
	if os.Getenv(childEnv) == "1" {
		_, _ = Checked(), Checked()

		return
	}

	older := standIn(t, olderChrome)
	run := func(other string) (string, error) {
		self, err := os.Executable()
		require.NoError(t, err)
		child := exec.CommandContext(t.Context(), self, "-test.run=^TestAnotherChromeEndsTheTestProgram$")
		child.Env = append(os.Environ(), childEnv+"=1", "EMBER_CHROME="+older, otherEnv+"="+other)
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
