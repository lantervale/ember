package css //nolint:testpackage // benchmarks a whole restyle

import (
	"testing"

	"github.com/lantervale/ember/internal/testpages"
)

// BenchmarkRestyleHints restyles a page styled by its attributes alone.
func BenchmarkRestyleHints(b *testing.B) {
	root, _ := testpages.Built(b, testpages.HintedPage(500))
	restyleWhole(b, root, nil)
}
