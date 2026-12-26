package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAPageRunAgainIsARowOfTheSummary(t *testing.T) {
	dir := t.TempDir()
	lines := `{"kind":"page","name":"inline-opacity","mean":0.0019,"threshold":0.004,"ok":true}
{"kind":"retry","name":"inline-opacity","mean":0,"threshold":0,"ok":true}
`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "results.jsonl"), []byte(lines), 0o644))
	rs, err := read(filepath.Join(dir, "results.jsonl"))
	require.NoError(t, err)

	var summary bytes.Buffer
	require.NoError(t, summaryTable(&summary, rs))

	assert.Contains(t, summary.String(), "| retry | inline-opacity |")
	assert.Contains(t, summary.String(), "| page | inline-opacity |")
}
