package selectors_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/selectors"
)

// A selector built in Go keeps the hash of each class it is refined with,
// and refining one leaves the selector it came from as it was.
func TestASelectorRefinedInGoAsksForEachOfItsClasses(t *testing.T) {
	t.Parallel()
	one := selectors.Class("one")
	both := one.Class("two")

	n := dom.NewElement(dom.Div)
	n.AddClass("one")
	assert.True(t, one.Matches(n))
	assert.False(t, both.Matches(n), "a class is missing")

	n.AddClass("two")
	assert.True(t, both.Matches(n))

	n.RemoveClass("one")
	assert.False(t, one.Matches(n))
	assert.False(t, both.Matches(n))
}

// The attributes an element keeps in fields of their own are matched as
// the others are.
func TestAnAttributeSelectorReadsTheIDTheClassAndTheStyle(t *testing.T) {
	t.Parallel()
	n := dom.NewElement(dom.Div)
	for _, name := range []string{"id", "class", "style", "data-x"} {
		asked := selectors.Any().Attr(selectors.Attr(name))
		assert.False(t, asked.Matches(n), name+" before it is set")

		n.SetAttr(name, "color: red")
		assert.True(t, asked.Matches(n), name)
	}
}
