package layout //nolint:testpackage // reads the package it guards

import (
	"fmt"
	"os"
	"testing"

	"github.com/lantervale/ember/ui/internal/computed"
)

// TestMain fails the package's tests when one wrote the rare look or
// the text group the styles share instead of owning one first
// (style.OwnRare, style.OwnText).
func TestMain(m *testing.M) {
	code := m.Run()
	if !computed.SharedGroupsUntouched() {
		fmt.Fprintln(os.Stderr, "a test wrote a shared group: write through OwnRare or OwnText")
		if code == 0 {
			code = 1
		}
	}
	os.Exit(code)
}
