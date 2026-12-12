package menu_test

import (
	"os/exec"
	"strings"
	"testing"
)

// The model imports neither ui nor platform, so the tray and the Dock can
// use it as the menu bars do.
func TestTheMenuModelImportsNeitherUINorPlatform(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", ".").CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, out)
	}
	for _, dep := range strings.Fields(string(out)) {
		inside := strings.HasPrefix(dep, "github.com/lantervale/ember/")
		ui := strings.Contains(dep, "/ember/ui")
		platform := strings.Contains(dep, "/ember/platform") && dep != "github.com/lantervale/ember/platform/menu"
		if inside && (ui || platform) {
			t.Errorf("the menu model depends on %s", dep)
		}
	}
}
