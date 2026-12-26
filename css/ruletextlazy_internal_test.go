package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// A held rule's text reads as before, its declarations written when the text
// is asked for: in one line for a rule holding no rule, on lines of their own
// for one holding rules.
func TestAHeldRuleTextReadsItsDeclarationsAndRules(t *testing.T) {
	decls := sheet(t, "x { color: red; margin: 1px }").Rules[0].Declarations()
	text := &nestText{head: ".a"}
	text.parts = append(text.parts, textPart{decls: decls})
	text.parts = append(text.parts, textPart{text: ".b { width: 2px; }"})

	assert.Equal(t, ".a {\n  color: red; margin: 1px;\n  .b { width: 2px; }\n}", text.String())
	assert.Equal(t, ".a { color: red; margin: 1px; .b { width: 2px; } }", text.line())
}
