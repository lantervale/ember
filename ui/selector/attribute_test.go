package selector_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/selector"
)

func TestAnAttributeSelectorIsReadBackByItsPublicNames(t *testing.T) {
	name := selector.Attr("lang")

	comparisons := map[selector.Comparison]selector.Attribute{
		selector.Present:  name,
		selector.Equals:   name.Equals("en"),
		selector.Word:     name.Word("en"),
		selector.Dash:     name.Dash("en"),
		selector.Starts:   name.Starts("en"),
		selector.Ends:     name.Ends("en"),
		selector.Contains: name.Contains("en"),
	}
	for want, attribute := range comparisons {
		assert.Equal(t, want, attribute.Comparison())
	}

	assert.Equal(t, selector.CaseByName, name.Case())
	assert.Equal(t, selector.CaseInsensitive, name.CaseInsensitive().Case())
	assert.Equal(t, selector.CaseSensitive, name.CaseSensitive().Case())
}
