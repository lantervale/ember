package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/dom"
)

func TestOnlyAStyledElementIsHandedToAReader(t *testing.T) {
	t.Parallel()
	root, text := dom.NewElement(dom.Div), dom.NewText("words")
	root.Append(text)
	tr := &Transitions{}

	before := tr.Element(root)
	tr.Compute(root, nil)

	assert.False(t, before.styled(), "Compute has not styled it")
	assert.True(t, tr.Element(root).styled())
	assert.False(t, tr.Element(text).styled(), "a text node")
	assert.False(t, tr.Element(nil).styled())
}

func TestNoElementHasNoValues(t *testing.T) {
	t.Parallel()
	none := Inspect(StyledElement{})

	_, longhand := none.ComputedValue("color")
	_, custom := none.ComputedValue("--ink")
	_, pseudo := none.PseudoValue("before", "color")

	assert.False(t, longhand)
	assert.False(t, custom)
	assert.False(t, pseudo)
	assert.Empty(t, none.Computed())
	assert.Empty(t, none.Matched())
}
