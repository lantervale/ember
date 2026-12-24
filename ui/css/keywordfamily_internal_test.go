package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestEveryKeywordLonghandIsReadThenResolvedAndStored(t *testing.T) {
	sizing := func(c *computed.Computed) *computed.BoxSizing { return &c.BoxSizing }
	words := map[string]computed.BoxSizing{"border-box": computed.BorderBox, "content-box": computed.ContentBox}
	l := keywords(words)

	value, ok := l.read([]Component{component(t, "box-sizing: Border-Box")})
	assert.True(t, ok)
	assert.Equal(t, computed.BorderBox, value, "read whatever the case, with nothing of the element")

	value, ok = l.read([]Component{{Token: Token{Kind: Ident, Text: "padding-box"}}})
	assert.False(t, ok, "a word the longhand has not")
	assert.Equal(t, computed.BoxSizing(0), value, "is its zero value, stored as the table did")

	x := &ctx{c: computed.Blank()}
	p := met(describedKeyword(sizing).engine(), keywords(words).prop())
	p.readAndPlace(x, []Component{component(t, "box-sizing: border-box")})
	assert.Equal(t, computed.BorderBox, x.c.BoxSizing, "the table's entry is the described one")
	assert.False(t, p.anim.moves(), "a keyword flips halfway")
	assert.Equal(t, "border-box", p.writtenMoving(x.c), "and is written back as its word")
}
