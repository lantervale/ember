package selectors //nolint:testpackage // reaches the range comparison

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestALanguageRangeFoldsASCIILettersAlone(t *testing.T) {
	assert.False(t, langMatches("\u212al", "Kl"))
	assert.False(t, langMatches("Kl", "\u212al"))
	assert.True(t, langMatches("KL", "kl"))
}
