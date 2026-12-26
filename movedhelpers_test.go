package ember_test

import (
	"os"
	"path/filepath"
	"testing"
)

// oldFolders are the folders whose packages moved. The kit is now ember/kit
// (ember#867). The tests' helpers left for the engine's home (ember#1308):
// the Chrome comparisons, now internal/uichrome, the pin of Chrome for
// Testing their folder kept now in internal/chrome; the sheet helper, now
// internal/sheettest; the shards, now internal/shard.
var oldFolders = []string{ //nolint:gochecknoglobals // the guarded list
	"ui/internal/chrome",
	"ui/internal/sheettest",
	"ui/internal/shard",
	"ui/kit",
}

// TestTheMovedPackagesLeftNoGoFileBehind fails on a Go file added to a folder a
// package left, which a pull request from before the move brings back.
func TestTheMovedPackagesLeftNoGoFileBehind(t *testing.T) {
	for _, folder := range oldFolders {
		if left := goFilesUnder(t, folder); len(left) > 0 {
			t.Errorf("%s holds %v: its package moved", folder, left)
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
