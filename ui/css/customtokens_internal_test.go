package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// Two tokens that would read as one are written with a comment between them, as
// CSS Syntax serializes a token stream, so the text reads back as the tokens.
func TestTokensThatWouldMergeAreWrittenApart(t *testing.T) {
	for _, c := range []struct {
		first, second, want string
	}{
		{"orange", "red", "orange/**/red"},
		{"10", "px", "10/**/px"},
		{"10", "20", "10/**/20"},
		{"1px", "solid", "1px/**/solid"},
		{"a", "(b)", "a/**/(b)"},
		{"a", "-b", "a/**/-b"},
		{"1", "%", "1/**/%"},
		{"#fff", "red", "#fff/**/red"},
		{"-", "1", "-/**/1"},
		{"+", "1px", "+/**/1px"},
		{"/", "*", "//**/*"},
		{"orange", " red", "orange red"},
		{"a", ":b", "a:b"},
		{"red", ",blue", "red,blue"},
		{"url(a.png)", "red", "url(a.png)red"},
		{"\"a\"", "b", "\"a\"b"},
	} {
		tokens := append(componentsOf(c.first), componentsOf(c.second)...)

		assert.Equal(t, c.want, tokensText(tokens), "%s then %s", c.first, c.second)
	}
}

// A custom property made of a variable beside a word is two tokens, so a colour
// read from it is invalid and the element inherits (WPT variable-declaration-14),
// and a number beside a unit is no length.
func TestASubstitutedCustomKeepsItsTokensApart(t *testing.T) {
	s := sheet(t, `#p { color: green } span { color: red; --a: var(--b)red; --b: orange; color: var(--a) }
#w { --n: 10; width: var(--n)px }`)
	span := dom.NewElement(dom.Span)
	p := with(el(dom.P, "p"), span)
	w := el(dom.Div, "w")
	Compute(page(p, w), []*Sheet{s})

	a, has := styleOf(span).Customs.Get("--a")
	assert.True(t, has)
	assert.Equal(t, "orange/**/red", customValueText(a.Value))
	assert.Equal(t, styleOf(p).Color, styleOf(span).Color, "the colour is invalid at computed-value time and inherits")
	assert.NotEqual(t, computed.Px(10), styleOf(w).Size.Width, "10 then px is no length")
}
