package svg_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The thresholds of a folder are its chrome.txt's, and on a system with a
// chrome-<goos>.txt of its own that file's rows over them: Chrome's
// fonts on Linux are not macOS's, so the text pictures differ more there.
func TestASystemsThresholdsOverlayTheCommonOnes(t *testing.T) {
	dir := t.TempDir()
	common := "# file, shot, threshold\nown-text.svg 48x48-ff 9.37\nown-texts.svg 48x48-ff 5.06\n" +
		"bootstrap-alarm.svg 48x48-ff 0.46\n"
	linux := "# the text pictures with Linux's fonts\nown-texts.svg 48x48-ff 7.15\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "chrome.txt"), []byte(common), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "chrome-linux.txt"), []byte(linux), 0o644))

	onMac, err := thresholdsOf(dir, "darwin")
	require.NoError(t, err)
	assert.Equal(t, map[string]float64{
		"own-text.svg 48x48-ff":        9.37,
		"own-texts.svg 48x48-ff":       5.06,
		"bootstrap-alarm.svg 48x48-ff": 0.46,
	}, onMac)

	onLinux, err := thresholdsOf(dir, "linux")
	require.NoError(t, err)
	assert.InDelta(t, 7.15, onLinux["own-texts.svg 48x48-ff"], 0, "Linux's own row")
	assert.InDelta(t, 9.37, onLinux["own-text.svg 48x48-ff"], 0, "the common row where Linux has none")
	assert.Len(t, onLinux, 3)

	bad := []byte("own-texts.svg 48x48-ff seven\n")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "chrome-linux.txt"), bad, 0o644))
	_, err = thresholdsOf(dir, "linux")
	assert.Error(t, err, "a row that is no number")
}
