package shard

import (
	"os"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// others are the folders of internal/ whose changes run no Chrome test before they merge:
// the nightly sees what they break.
//
//nolint:gochecknoglobals // a list, never changed
var others = []string{
	"internal/agent",
	"internal/apilist",
	"internal/audiodevice",
	"internal/blend",
	"internal/chrome",
	"internal/clipboard",
	"internal/colourfont",
	"internal/counterstyles",
	"internal/cursorhint",
	"internal/documents",
	"internal/dom",
	"internal/emojinames",
	"internal/errlog",
	"internal/fontfaces",
	"internal/inputfeed",
	"internal/keytrace",
	"internal/lit",
	"internal/memsize",
	"internal/orient",
	"internal/outline",
	"internal/pointer",
	"internal/precollect",
	"internal/rules",
	"internal/shard",
	"internal/sheettest",
	"internal/shots",
	"internal/slot",
	"internal/styletext",
	"internal/sysprefs",
	"internal/testpages",
	"internal/textedit",
	"internal/twodgrid",
	"internal/uichrome",
	"internal/uitest",
	"internal/usual",
	"internal/varfont",
	"internal/wgpu",
	"internal/wgpufetch",
	"internal/wgpulib",
	"internal/wm",
}

func TestEveryFolderOfInternalIsInOneList(t *testing.T) {
	entries, err := os.ReadDir("..")
	require.NoError(t, err)

	var folders []string
	for _, entry := range entries {
		if entry.IsDir() {
			folders = append(folders, "internal/"+entry.Name())
		}
	}

	for _, folder := range folders {
		looksSo, other := slices.Contains(looks, folder), slices.Contains(others, folder)
		assert.True(t, looksSo || other,
			"%s is new: put it in looks (changed.go) if it decides how a page looks, so that its changes "+
				"run ui's Chrome tests, else in others (here)", folder)
		assert.False(t, looksSo && other, "%s is in both lists", folder)
	}
	for _, listed := range slices.Concat(looks, others) {
		assert.Contains(t, folders, listed, "a list names a folder that is gone")
	}
}
