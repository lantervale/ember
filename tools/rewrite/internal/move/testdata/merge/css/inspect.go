package css

import (
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/css"
)

type (
	// Origin is where a rule is from.
	Origin = css.Origin
	// From is the same, as a page says it.
	From = css.Origin
)

// The origins of a rule.
const (
	Author = css.Author
	Agent  = css.Agent
)

// StyleOf is what n is styled with.
func StyleOf(n *ui.Node) string {
	return css.Inspect(css.Parse(n.Style))
}
