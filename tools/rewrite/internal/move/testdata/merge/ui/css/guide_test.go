package css_test

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTheGuideIsThere(t *testing.T) {
	names := map[string]string{"../img/door.png": "door"}
	if _, err := os.ReadFile("../../docs/page.md"); err != nil {
		t.Fatal(err, names)
	}
	if _, err := os.ReadFile(filepath.Join("..", "..", "docs", "page.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.ReadFile("../ui.go"); err != nil {
		t.Fatal(err)
	}
}
