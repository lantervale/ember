//go:build chrome

package uichrome

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const refusal = `2026/12/26 03:49:36 PlatformError: X11: Failed to open display :99

        The details are in /tmp/TestPagesLookLikeChrome.inline-opacity/001/crash/ember/crash.log.
goroutine 1 [running]:
github.com/lantervale/ember/platform/desktop.run(...)
`

func TestARefusedDisplayIsReadFromThePagesFirstLine(t *testing.T) {
	assert.True(t, refusedDisplay([]byte(refusal)))
	assert.False(t, refusedDisplay([]byte("pixels_test.go:217: glyphs: mean difference 0.0049, more than 0.0035")))
	assert.False(t, refusedDisplay([]byte("panic: something else\nX11: Failed to open display :99 is quoted later")))
	assert.False(t, refusedDisplay(nil))
}

func TestTheXServersSocketsAreCounted(t *testing.T) {
	table := `Num       RefCount Protocol Flags    Type St Inode Path
0000000000000001: 00000002 00000000 00010000 0001 01 20001 @/tmp/.X11-unix/X99
0000000000000002: 00000002 00000000 00010000 0001 01 20002 /tmp/.X11-unix/X99
0000000000000003: 00000003 00000000 00000000 0001 03 20003 /tmp/.X11-unix/X99
0000000000000004: 00000003 00000000 00000000 0001 03 20004 /run/systemd/journal/stdout
0000000000000005: 00000002 00000000 00010000 0001 01 20005 /tmp/cc-socks/10759.sock
`
	assert.Equal(t, 3, xClients(strings.NewReader(table)))
	assert.Equal(t, 0, xClients(strings.NewReader("")))
}

// attempts is a page that answers each run in turn.
func attempts(answers ...error) (func() ([]byte, error), *int) {
	calls := 0
	run := func() ([]byte, error) {
		err := answers[calls]
		calls++
		if err == nil {
			return []byte("drawn"), nil
		}

		return []byte(refusal), err
	}

	return run, &calls
}

func recorded(t *testing.T, dir string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, ResultsFile))
	if errors.Is(err, os.ErrNotExist) {
		return ""
	}
	require.NoError(t, err)

	return string(data)
}

func TestAPageRefusedItsDisplayRunsOnceMore(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("EMBER_UI_RESULTS", dir)
	run, calls := attempts(errors.New("exit status 1"), nil)

	out, err := onceMore(t, "inline-opacity", run)

	require.NoError(t, err)
	assert.Equal(t, "drawn", string(out))
	assert.Equal(t, 2, *calls)
	assert.Contains(t, recorded(t, dir), `"kind":"retry","name":"inline-opacity"`)
	assert.Contains(t, recorded(t, dir), `"ok":true,"note":"`)
	assert.Contains(t, recorded(t, dir), `X sockets at the refusal, `)
	assert.Contains(t, recorded(t, dir), ` a second later, then drew"`)
}

func TestAPageRefusedTwiceFailsWithTheRetryRecorded(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("EMBER_UI_RESULTS", dir)
	run, calls := attempts(errors.New("exit status 1"), errors.New("exit status 1"))

	_, err := onceMore(t, "vertical-root", run)

	require.Error(t, err)
	assert.Equal(t, 2, *calls)
	assert.Contains(t, recorded(t, dir), `"kind":"retry","name":"vertical-root"`)
	assert.Contains(t, recorded(t, dir), `"ok":false,"note":"`)
	assert.Contains(t, recorded(t, dir), `then refused again"`)
}

func TestAPageRefusedThenBrokenSaysSo(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("EMBER_UI_RESULTS", dir)
	calls := 0
	run := func() ([]byte, error) {
		calls++
		if calls == 1 {
			return []byte(refusal), errors.New("exit status 1")
		}

		return []byte("panic: index out of range"), errors.New("exit status 2")
	}

	_, err := onceMore(t, "glyphs", run)

	require.Error(t, err)
	assert.Equal(t, 2, calls)
	assert.Contains(t, recorded(t, dir), `then failed otherwise"`)
}

func TestAnotherFailureOfAPageIsNotRunAgain(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("EMBER_UI_RESULTS", dir)
	calls := 0
	run := func() ([]byte, error) {
		calls++

		return []byte("panic: index out of range"), errors.New("exit status 2")
	}

	_, err := onceMore(t, "glyphs", run)

	require.Error(t, err)
	assert.Equal(t, 1, calls)
	assert.Empty(t, recorded(t, dir))
}
