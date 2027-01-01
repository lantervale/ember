package layout

import "unicode/utf8"

// textPlace is the last place looked for in a text, character by character: the next one is found
// from there. Lines are written in order, so what stands at their ends is found in one walk of a
// long text and not in one from its start for each.
type textPlace struct {
	text string
	// char is how many characters stand before the place, and at how many bytes.
	char, at int
}

// find is where the character n of text starts, the end of text when it has fewer.
func (p *textPlace) find(text string, n int) int {
	nearerStart := n < p.char/2
	if nearerStart || text != p.text {
		*p = textPlace{text: text}
	}

	for p.char < n && p.at < len(text) {
		_, size := utf8.DecodeRuneInString(text[p.at:])
		p.at += size
		p.char++
	}
	for p.char > n {
		_, size := utf8.DecodeLastRuneInString(text[:p.at])
		p.at -= size
		p.char--
	}

	return p.at
}
