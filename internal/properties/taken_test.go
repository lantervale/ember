package properties_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/selectors"
)

func TestARuleOfPseudoElementsAloneRefusesWhatNoneTakes(t *testing.T) {
	t.Parallel()
	element := selectors.Tag("input")
	placeholder := selectors.Of(element.Placeholder())
	declarations := []rules.Declaration{
		rules.NewDeclaration(rules.Parts{Name: "color"}),
		rules.NewDeclaration(rules.Parts{Name: "width"}),
	}

	kept, refused := properties.TakenBy([]selectors.Selector{placeholder}, declarations)
	all, none := properties.TakenBy([]selectors.Selector{placeholder, element}, declarations)

	require.Len(t, kept, 1)
	require.Len(t, refused, 1)
	assert.Equal(t, "color", kept[0].Name())
	assert.Equal(t, "::placeholder does not take width",
		properties.NotTaken([]selectors.Selector{placeholder}, &refused[0]))
	assert.Len(t, all, 2, "the element takes both")
	assert.Empty(t, none)
}
