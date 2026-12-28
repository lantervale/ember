//go:build chrome

package uichrome

import (
	"encoding/json"
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func everySystemsThresholds(t *testing.T) map[string]map[string]float64 {
	t.Helper()
	files, err := fs.ReadDir(platformThresholds, "thresholds")
	require.NoError(t, err)

	tables := map[string]map[string]float64{}
	for _, f := range files {
		data, readErr := platformThresholds.ReadFile("thresholds/" + f.Name())
		require.NoError(t, readErr)
		table := map[string]float64{}
		require.NoError(t, json.Unmarshal(data, &table), f.Name())
		tables[f.Name()] = table
	}

	return tables
}

func TestEverySystemsThresholdsParse(t *testing.T) {
	tables := everySystemsThresholds(t)

	assert.Contains(t, tables, "linux.json")
	assert.Contains(t, tables, "windows.json")
}

func TestTheZoomedGlyphsPageHasABarOnLinuxAndWindows(t *testing.T) {
	const macOS = 0.0035
	tables := everySystemsThresholds(t)

	for _, system := range []string{"linux.json", "windows.json"} {
		bar, ok := tables[system]["glyphs@0.75"]
		assert.True(t, ok, "%s names glyphs@0.75", system)
		assert.Greater(t, bar, macOS, "%s: Chrome's text there is not CoreText's", system)
	}
}
