package css //nolint:testpackage // reaches the restyle pass's memory

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/selectors"
)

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
	tr := cascade.NewTransitions()
	tr.Compute(root, sheets)

	searched := selectors.Searched()
	evaluated := selectors.Evaluated()
	color, ok := Inspect(tr.Element(subject)).ComputedValue("color")
	require.True(t, ok)
	assert.Equal(t, "#00f", color)
	assert.Equal(t, 1, selectors.Evaluated()-evaluated, "has() answered once for its one rule")
	assert.Equal(t, searched, selectors.Searched(), "the siblings' places were looked for one by one")

	before, ok := Inspect(tr.Element(subject)).PseudoValue("before", "color")
	require.True(t, ok)
	assert.Equal(t, "#f00", before)
	assert.Equal(t, searched, selectors.Searched(), "the places were looked for one by one for the pseudo-element")
}
