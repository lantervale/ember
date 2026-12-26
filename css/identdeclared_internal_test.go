package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A name is written as CSS.escape writes it, and reads back as the name.
func TestANameIsWrittenAsAnIdentifierThatReadsBack(t *testing.T) {
	t.Parallel()

	for name, want := range map[string]string{
		"chapter":   "chapter",
		"--x":       "--x",
		"été":       "été",
		"two words": `two\ words`,
		"a.b":       `a\.b`,
		"2x":        `\32 x`,
		"-2x":       `-\32 x`,
		"-":         `\-`,
		"a\tb":      `a\9 b`,
		`a\b`:       `a\\b`,
		"a2_-":      "a2_-",
	} {
		written := identDeclared(name)
		assert.Equal(t, want, written, name)

		read := componentsOf(written)
		require.Len(t, read, 1, name)
		assert.Equal(t, Ident, read[0].Kind, name)
		assert.Equal(t, name, read[0].Text)
	}
}
