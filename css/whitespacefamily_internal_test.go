package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
)

func TestAHalfOfWhiteSpaceIsReadByItsWordAlone(t *testing.T) {
	t.Parallel()
	_, ok := one(readCollapse)(nil)
	assert.False(t, ok, "a value of no component reads as nothing")
	_, ok = readCollapse(word("fold"))
	assert.False(t, ok, "a word that is no collapse reads as nothing")
	_, ok = readWrapMode(word("fold"))
	assert.False(t, ok)

	assert.NotNil(t, languageProps[computed.PropCollapse].read, "a declaration reads it once, at parse")
	assert.NotNil(t, languageProps[computed.PropTextWrapMode].read)
}

func TestEachWordOfWhiteSpaceSetsItsHalfAlone(t *testing.T) {
	t.Parallel()

	for word, want := range map[string]computed.Collapse{
		"collapse":        computed.CollapseSpaces,
		"preserve":        computed.Preserve,
		"preserve-breaks": computed.PreserveBreaks,
		"break-spaces":    computed.CollapseBreakSpaces,
	} {
		style := resolvedOn(t, cascade.Element{}, "text-wrap-mode: nowrap; white-space-collapse: "+word)
		assert.Equal(t, want, style.WhiteSpace.Collapse(), word)
		assert.False(t, style.WhiteSpace.Wraps(), "%s: the other half stands", word)
	}

	for word, want := range map[string]bool{"wrap": true, "nowrap": false} {
		style := resolvedOn(t, cascade.Element{}, "white-space-collapse: preserve; text-wrap-mode: "+word)
		assert.Equal(t, want, style.WhiteSpace.Wraps(), word)
		assert.Equal(t, computed.Preserve, style.WhiteSpace.Collapse(), "%s: the other half stands", word)
	}
}

func TestAHalfOfWhiteSpaceIsInheritedAlone(t *testing.T) {
	t.Parallel()
	parent := resolvedOn(t, cascade.Element{}, "white-space-collapse: preserve; text-wrap-mode: nowrap")

	unwrapped := resolvedOn(t, cascade.Element{Parent: parent}, "text-wrap-mode: wrap")
	assert.True(t, unwrapped.WhiteSpace.Wraps())
	assert.Equal(t, computed.Preserve, unwrapped.WhiteSpace.Collapse(), "the parent's collapse stands")

	collapse := resolvedOn(t, cascade.Element{Parent: parent}, "text-wrap-mode: wrap; white-space-collapse: inherit")
	assert.Equal(t, computed.Preserve, collapse.WhiteSpace.Collapse())
	assert.True(t, collapse.WhiteSpace.Wraps(), "its own wrapping kept")

	wrapping := resolvedOn(t, cascade.Element{Parent: parent}, "white-space-collapse: collapse; text-wrap-mode: inherit")
	assert.False(t, wrapping.WhiteSpace.Wraps())
	assert.Equal(t, computed.CollapseSpaces, wrapping.WhiteSpace.Collapse(), "its own collapse kept")
}
