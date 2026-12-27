package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/dom"
)

// The matcher keeps the sheets' indexes from one element to the next: a
// sheet swapped for another, the count the same, is read afresh.
func TestASheetSwappedForAnotherIsMatchedAfresh(t *testing.T) {
	t.Parallel()
	item := el(dom.Div, "item", "a")
	root := page(item)
	tr := NewTransitions()

	for _, step := range []struct {
		css  string
		want float32
	}{
		{".b { opacity: 0.2 }", 1},
		{".a { opacity: 0.3 }", 0.3},
		{".b { opacity: 0.2 }", 1},
		{".a { opacity: 0.4 }", 0.4},
	} {
		tr.Compute(root, []*Sheet{sheet(t, step.css)})
		assert.InDelta(t, step.want, dom.Data(item).Style.Opacity, 0.001, step.css)
	}
}
