package blend_test

import (
	"os/exec"
	"strings"
	"testing"
)

// blend imports the standard library alone and no cgo, as the svg copy
// of its maths does.
func TestBlendImportsTheStandardLibraryAlone(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", ".").CombinedOutput()
	if err != nil {
		t.Skipf("go list: %v\n%s", err, out)
	}
	for _, dep := range strings.Fields(string(out)) {
		switch {
		case dep == "C":
			t.Error("blend uses cgo")
		case dep == "github.com/lantervale/ember/internal/blend":
		case strings.Contains(strings.SplitN(dep, "/", 2)[0], "."):
			t.Errorf("blend depends on %s", dep)
		}
	}
}
