package css //nolint:testpackage // reads computed styles off dom with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/dom"
)

func TestAViewportUnitOfTheLinesGoesByTheElementsWritingMode(t *testing.T) {
	const horizontal, vertical = "horizontal-tb", "vertical-rl"
	for _, c := range []struct {
		mode, value string
		want        float32
	}{
		{horizontal, "100vi", 800},
		{horizontal, "100vb", 600},
		{vertical, "100vi", 600},
		{vertical, "100vb", 800},
		{vertical, "100svi", 600},
		{vertical, "100lvb", 800},
		{vertical, "calc(100dvi + 1px)", 601},
		{vertical, "100vw", 800},
		{vertical, "100vh", 600},
	} {
		box := el(dom.Div, "box")
		warns := measured().Compute(page(box), []*Sheet{sheet(t, "#box { writing-mode: "+c.mode+"; width: "+c.value+" }")})
		require.Empty(t, warns)

		assert.InDelta(t, c.want, widthOf(t, box), 0.001, c.mode+" "+c.value)
	}
}

func TestAViewportUnitOfTheLinesIsReadAgainInAnotherWritingMode(t *testing.T) {
	inner := el(dom.Div, "in")
	outer := with(el(dom.Div, "out"), inner)
	tr, sheets := measured(), []*Sheet{sheet(t, ".v { writing-mode: vertical-rl } #in { width: 100vi }")}
	root := page(outer)
	tr.Compute(root, sheets)
	require.InDelta(t, 800, widthOf(t, inner), 0.001)

	outer.AddClass("v")
	tr.Compute(root, sheets)

	assert.InDelta(t, 600, widthOf(t, inner), 0.001)
}
