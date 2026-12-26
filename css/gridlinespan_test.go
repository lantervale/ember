package css //nolint:testpackage // tests the unexported grammar

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// span stands before or after a line's number and name together, never between them,
// as CSS Grid's grammar has it and Chrome reads it.
func TestSpanStandsBesideALinesNumberAndName(t *testing.T) {
	for _, value := range []string{
		"span 2 first",
		"2 first span",
		"first 2 span",
		"span first",
		"first span",
		"span 2",
	} {
		assert.NoError(t, validate("grid-column-start", componentsOf(value)), value)
	}
	for _, value := range []string{
		"2 span first",
		"first span 2",
		"first span 1",
	} {
		assert.Error(t, validate("grid-column-start", componentsOf(value)), value)
	}
}
