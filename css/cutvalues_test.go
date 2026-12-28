package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
)

// A value cut short is dropped with a warning, as any other that is wrong: a page's sheet
// never stops the program that reads it.
func TestAValueCutShortIsDropped(t *testing.T) {
	t.Parallel()
	for _, text := range []string{
		"grid-template: none /",
		"grid: none /",
		"grid-template: / none",
		"grid-template: 10px /",
		"clip-path: polygon(round 1em)",
		"clip-path: polygon(round calc(1em",
		"shape-outside: polygon(round 1em)",
		"clip-path: polygon()",
	} {
		declarations, warnings := css.ParseInline(text)

		assert.Empty(t, declarations, text)
		assert.NotEmpty(t, warnings, text)
	}
}
