package layout //nolint:testpackage // reads the package it guards

import (
	"fmt"
	"os"
	"testing"

	"github.com/lantervale/ember/ui/internal/style"
)

// TestMain fails the package's tests when one wrote the rare look the
// Blank styles share instead of owning one first (style.OwnRare).
func TestMain(m *testing.M) {
	code := m.Run()
	if !style.SharedRareUntouched() {
		fmt.Fprintln(os.Stderr, "a test wrote the shared rare look: write through OwnRare")
		if code == 0 {
			code = 1
		}
	}
	os.Exit(code)
}
