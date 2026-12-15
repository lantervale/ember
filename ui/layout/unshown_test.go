package layout //nolint:testpackage // tests the layout tree and its unexported helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUnshownDropsOnlyWhatShowsNothing(t *testing.T) {
	assert.Equal(t, "plain ascii", unshown("plain ascii"))
	assert.Equal(t, "café", unshown("café"), "text beyond ASCII with nothing to drop stays")
	assert.Equal(t, "ab", unshown("a\u200Bb"), "a zero-width space")
	assert.Equal(t, "ab", unshown("a\u00ADb"), "a soft hyphen")
	assert.Equal(t, "ab", unshown("a\rb"), "a carriage return")
}

func TestFragmentSpacingIsNoneWithoutHanText(t *testing.T) {
	pieces := []piece{{kind: word, text: "ab"}, {kind: gap, text: " "}, {kind: word, text: "cd"}}

	assert.Nil(t, fragmentSpacing(pieces))
}
