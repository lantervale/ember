package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/values"
)

func TestEmphasisGivenInGoIsWrittenAsCSS(t *testing.T) {
	t.Parallel()

	for want, given := range map[string]values.Emphasis{
		"none":          {None: true},
		`"*"`:           {Text: `"*"`, Quoted: true},
		"open":          {Marks: values.EmphasisMarks{Fill: "open"}},
		"dot":           {Marks: values.EmphasisMarks{Shape: "dot"}},
		"filled sesame": {Marks: values.EmphasisMarks{Fill: "filled", Shape: "sesame"}},
	} {
		written := emphasisDeclared(given)

		assert.Equal(t, want, written)
		read, ok := readEmphasis(items(componentsOf(written)))
		assert.True(t, ok, want)
		assert.Equal(t, given, read, want)
	}
}
