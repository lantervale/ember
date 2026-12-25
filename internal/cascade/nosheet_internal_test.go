package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

func TestAnElementUnderNoSheetHasInitialValues(t *testing.T) {
	t.Parallel()
	body, element := dom.NewElement(dom.Body), dom.NewElement(dom.H1)
	body.Append(element)
	tr := NewTransitions()

	tr.Compute(body, nil)

	require.NotNil(t, dom.Data(element).Style)
	assert.Equal(t, computed.Inline, dom.Data(element).Style.Display)
	assert.True(t, tr.Element(element).Styled(), "styled, though by no rule")
}

func TestTheSheetATreeStartsFromStandsUnderEverySet(t *testing.T) {
	t.Parallel()
	start, set := &rules.Sheet{}, rules.NewStylesheet("set")
	tr := NewTransitions()
	tr.AddDefault(set)
	tr.StartFrom(start)

	sheets := tr.defaultSheets()

	require.Len(t, sheets, 2)
	assert.Same(t, start, sheets[0])
	assert.Len(t, tr.Defaults(), 1, "it is none of the sets a program gave")
}
