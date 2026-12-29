package ember_test

import (
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestTheListsOfWordsAreLinkedOnlyByWhatImportsThem holds ui, the kit and a game that asks for no
// lists to carrying none.
func TestTheListsOfWordsAreLinkedOnlyByWhatImportsThem(t *testing.T) {
	const words = "github.com/lantervale/ember/ui/words"

	for _, pkg := range []string{".", "./ui", "./ui/web", "./kit", "./examples/15-ui-elements", "./games/2048"} {
		out, err := exec.Command("go", "list", "-deps", pkg).CombinedOutput()
		if err != nil {
			t.Skipf("go list %s: %v\n%s", pkg, err, out)
		}

		linked := slices.Contains(strings.Fields(string(out)), words)

		assert.False(t, linked, "%s links the lists of words", pkg)
	}
}
