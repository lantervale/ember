package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
)

func TestAKeywordIsReadWhateverItsCase(t *testing.T) {
	t.Parallel()
	words := map[string]computed.BoxSizing{
		"border-box":  computed.BorderBox,
		"content-box": computed.ContentBox,
	}
	l := keywords(words)

	value, ok := l.read([]Component{component(t, "box-sizing: Border-Box")})
	assert.True(t, ok)
	assert.Equal(t, computed.BorderBox, value, "with nothing of the element")

	value, ok = l.read([]Component{word("padding-box")})
	assert.False(t, ok, "a word the longhand has not")
	assert.Equal(t, computed.BoxSizing(0), value)
}

func TestAKeywordIsStoredInheritedAndWrittenAsItsWord(t *testing.T) {
	t.Parallel()
	sizing := languageProps["box-sizing"]
	assert.NotNil(t, sizing.read, "read once, at parse")

	for text, want := range map[string]computed.BoxSizing{
		"border-box":  computed.BorderBox,
		"content-box": computed.ContentBox,
	} {
		style := resolvedOn(t, cascade.Element{}, "box-sizing: "+text)

		assert.Equal(t, want, style.BoxSizing, text)
		assert.Equal(t, want, inheriting(t, style, "box-sizing").BoxSizing, text)
		assert.Equal(t, text, sizing.write(want), "in a declaration")
		assert.Equal(t, text, sizing.moving(want), "while it moves")
	}
}
