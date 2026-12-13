package css //nolint:testpackage // reaches the restyle pass's memory

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/dom"
)

// placesSearched is how many places among many siblings were looked for
// one by one, outside a pass, so far.
func placesSearched() int {
	pass.Lock()
	defer pass.Unlock()

	return pass.searched
}

// A property asked of one element outside a restyle, as getComputedStyle
// asks it, is a cascade of that element alone: a pass of its own, where
// a rule's :has() on an ancestor is answered once and the places of the
// siblings under it are found once for them all, not looked for one by
// one, 2,000 times for 2,000 spans.
func TestAPropertyAskedOfOneElementIsAPassOfItsOwn(t *testing.T) {
	main := el(dom.Div, "main")
	container := el(dom.Div, "container")
	subject := el(dom.Div, "subject", "subject")
	for range 2000 {
		container.Append(el(dom.Span, ""))
	}
	container.Append(dom.NewNamedElement("final"))
	root := page(with(main, container, subject))
	sheets := []*Sheet{sheet(t, `
#main:has(span + final) .subject { color: #00f }
#main:has(span + final) .subject::before { content: ""; color: #f00 }
`)}
	tr := NewTransitions()
	tr.Compute(root, sheets)

	searched := placesSearched()
	evaluated := hasEvaluated()
	color, ok := tr.ComputedValue(subject, "color")
	require.True(t, ok)
	assert.Equal(t, "#00f", color)
	assert.Equal(t, 1, hasEvaluated()-evaluated, "has() answered once for its one rule")
	assert.Equal(t, searched, placesSearched(), "the siblings' places were looked for one by one")

	before, ok := tr.PseudoValue(subject, "before", "color")
	require.True(t, ok)
	assert.Equal(t, "#f00", before)
	assert.Equal(t, searched, placesSearched(), "the places were looked for one by one for the pseudo-element")
}
