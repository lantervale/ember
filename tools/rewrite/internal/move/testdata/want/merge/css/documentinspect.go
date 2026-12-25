package css

import (
	"github.com/lantervale/ember/ui"
)

type (
	// From is the same, as a page says it.
	From = Origin
)

// StyleOf is what n is styled with.
func StyleOf(n *ui.Node) string {
	return Inspect(Parse(n.Style))
}
