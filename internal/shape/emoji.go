package shape

import "unicode/utf8"

// EmojiSelector is the selector that makes the character before it an emoji (VS16).
const EmojiSelector = 0xFE0F

// AskedAsEmoji reports whether after, the text behind a character, makes an emoji of it, whatever it is by
// itself: with the selector, as in a keycap or a red heart, or with a skin tone.
func AskedAsEmoji(after string) bool {
	const (
		selectorStart = 0xEF // of the selector in UTF-8, and toneStart of a tone
		toneStart     = 0xF0
		lightest      = 0x1F3FB
		darkest       = 0x1F3FF
	)
	if after == "" || after[0] != selectorStart && after[0] != toneStart {
		return false
	}
	next, _ := utf8.DecodeRuneInString(after)

	return next == EmojiSelector || next >= lightest && next <= darkest
}
