package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestAFirstLetterTakesThePunctuationAndSpacesRoundItAsChromeDoes holds
// letterEnd to css-pseudo's first-letter-punctuation-and-space, which
// Chrome passes whole: every punctuation (P*) before the letter, with the
// typographic spaces (Zs but U+3000) between; after it, every punctuation
// but opening ones and dashes, with the spaces between that are not word
// separators (U+0020, U+00A0).
func TestAFirstLetterTakesThePunctuationAndSpacesRoundItAsChromeDoes(t *testing.T) {
	for _, c := range []struct{ text, first string }{
		{"Test", "T"},
		{"_Test", "_T"},
		{"\u203fTest", "\u203fT"},
		{"-Test", "-T"},
		{"\u2013Test", "\u2013T"},
		{"(Test", "(T"},
		{"\u00abTest", "\u00abT"},
		{"!Test", "!T"},
		{"_-(Test", "_-(T"},
		{"\" Test", "\" T"},
		{"\"\u00a0Test", "\"\u00a0T"},
		{"\"\u2002Test", "\"\u2002T"},
		{"\"\u2003Test", "\"\u2003T"},
		{"\"   Test", "\"   T"},
		{"T_est", "T_"},
		{"T)est", "T)"},
		{"T\u00bbest", "T\u00bb"},
		{"T!est", "T!"},
		{"T_)\u00abest", "T_)\u00ab"},
		{"T\u2002\"est", "T\u2002\""},
		{"T\u2002\u2003\"est", "T\u2002\u2003\""},
		{"T-est", "T"},
		{"T(est", "T"},
		{"T \"est", "T"},
		{"T\u00a0\"est", "T"},
		{"T\u2002est", "T"},
		{"  Test", "  T"},
		{"\" ", ""},
		{"\" est", "\" e"},
	} {
		assert.Equal(t, c.first, c.text[:letterEnd(c.text)], "%q", c.text)
	}
}
