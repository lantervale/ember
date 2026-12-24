package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// Asking for an element several times sets its cascade up once, the rules it
// matches and its custom properties, and so for each it inherits from; a change
// of the tree sets them up again.
func TestAnElementAskedForAgainIsSetUpOnce(t *testing.T) {
	withTypedCustoms(t)
	p := el(dom.P, "p")
	root := page(p)
	sheet, _ := SheetOf("page",
		style.Rule(selector.Tag("p"),
			custom("--gap", style.Px(8)),
			style.MarginLeft(lateCustomSize("--gap"))),
	)
	sheets := []*rules.Sheet{sheet}
	tr := NewTransitions()
	tr.Compute(root, sheets)

	before := tr.inspected
	first := tr.Element(p).Inspected()
	assert.Equal(t, 1, tr.inspected-before, "the first asking sets it up")
	for range 5 {
		assert.Same(t, first, tr.Element(p).Inspected())
	}
	assert.Equal(t, 1, tr.inspected-before, "five more set nothing up again")

	parent := first.InheritsFrom()
	above := parent.Inspected()
	assert.Same(t, above, parent.Inspected())
	assert.Equal(t, 2, tr.inspected-before, "its parent is set up once too")

	p.AddClass("on")
	assert.NotSame(t, first, tr.Element(p).Inspected())
	assert.Equal(t, 3, tr.inspected-before, "a changed tree sets it up again")
}
