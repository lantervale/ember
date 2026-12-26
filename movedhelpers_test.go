package ember_test

import (
	"os"
	"path/filepath"
	"testing"
)

// oldHelperFolders are the folders the tests' helpers left for the engine's
// home (ember#1308): the Chrome comparisons, now internal/uichrome, the pin of
// Chrome for Testing their folder kept now in internal/chrome; the sheet
// helper, now internal/sheettest; the shards, now internal/shard.
var oldHelperFolders = []string{ //nolint:gochecknoglobals // the guarded list
	"ui/internal/chrome",
	"ui/internal/sheettest",
	"ui/internal/shard",
}

// TestTheMovedHelpersLeftNoGoFileBehind fails on a Go file added to a folder a
// helper left, which a pull request from before the move brings back.
func TestTheMovedHelpersLeftNoGoFileBehind(t *testing.T) {
	for _, folder := range oldHelperFolders {
		if left := goFilesUnder(t, folder); len(left) > 0 {
			t.Errorf("%s holds %v: its package moved to the engine's home", folder, left)
		}
	}
}

// goFilesUnder are the Go files under folder, at any depth, from the module's root.
func goFilesUnder(t *testing.T, folder string) []string {
	t.Helper()
	if _, err := os.Stat(folder); os.IsNotExist(err) {
		return nil
	}

	var files []string
	err := filepath.WalkDir(folder, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && filepath.Ext(path) == ".go" {
			files = append(files, path)
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	return files
}
