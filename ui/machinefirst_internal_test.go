package ui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/ui/internal/fonts"
)

// onMachine sets whether the machine is one whose faces come first in a browser's page, for the test.
func onMachine(t *testing.T, first bool) {
	t.Helper()
	was := machineFirst
	machineFirst = first
	t.Cleanup(func() { machineFirst = was })
}

func TestTheMachinesFacesComeFirstInABrowsersPageAlone(t *testing.T) {
	page := []DocumentOption{SystemFonts(), BrowserSheets(), ScrollingViewport()}
	for name, c := range map[string]struct {
		machine bool
		options []DocumentOption
		want    bool
	}{
		"a page on a Mac":           {true, page, true},
		"its options in any order":  {true, []DocumentOption{page[2], page[1], page[0]}, true},
		"a page elsewhere":          {false, page, false},
		"a program on a Mac":        {true, page[:1], false},
		"a program with page rules": {true, page[:2], false},
		"a page without them":       {true, page[1:], false},
	} {
		onMachine(t, c.machine)

		assert.Equal(t, c.want, usualDocument(c.options...).fonts.MachineFirst(), name)
	}
}

func TestASignIsPaintedInTheFaceLayoutMeasuredItIn(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "signs.ttf"), draw.MonoTTF(), 0o644))

	for _, first := range []bool{false, true} {
		onMachine(t, first)
		sign := Span(Text("✓"))
		d := usualDocument(BrowserSheets(), ScrollingViewport())
		d.Body().Append(sign)
		d.fonts.SetSystemFallback(true)
		d.fonts.Scan(fonts.ScanDirs(dir))
		d.fonts.Await()
		d.Layout(geom.V2(200, 100))
		d.fonts.Await()
		d.Layout(geom.V2(200, 100))
		f := dom.Data(sign).Style.Font

		others := d.otherFaces(f, d.fonts.Face(f))

		if !first {
			assert.Len(t, others, 1, "the engine's alone")
			continue
		}
		require.Len(t, others, 2)
		assert.True(t, others[0].Draws("✓"))
		assert.False(t, others[0].Draws("▸"), "the machine's, for what layout gave it alone")
		assert.True(t, others[1].Draws("▸"), "the engine's, last")
	}
}
