package css

import (
	"testing"

	"github.com/lantervale/ember/internal/dom"
)

// A starting style is worked out with ember's own sheet under the page's, however weak the
// page's selector: ember's gives a list in a list no margin by a stronger one.
func TestAStartingStyleIsOverEmbersOwnSheet(t *testing.T) {
	root := el(dom.Div, "")
	sheets := []*Sheet{sheet(t, `
		* { transition: margin-top 1s linear; margin-top: 0 }
		@starting-style { * { margin-top: 40px } }`)}
	tr := NewTransitions()
	tr.Compute(root, sheets)

	inner := el(dom.Ul, "")
	root.Append(with(el(dom.Ul, ""), inner))
	tr.Compute(root, sheets)
	tr.Step(0.5)
	tr.Compute(root, sheets)

	if got := styleOf(inner).Margin.Top.Px; got != 20 {
		t.Errorf("a list in a list is at %v halfway, want 20", got)
	}
}
