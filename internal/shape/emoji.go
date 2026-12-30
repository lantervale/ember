package shape

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// emojiSelector is the selector that makes the character before it an emoji (VS16).
const emojiSelector = 0xFE0F

// TheMachinesEmoji stands, in the ranges of a face, for every cluster that a selector or a tone makes an emoji:
// a character of no text, so that no unicode-range of a page says it.
const TheMachinesEmoji = unicode.MaxRune + 1

// The first byte in UTF-8 of the selector, and of a skin tone.
const (
	selectorStart = 0xEF
	toneStart     = 0xF0
)

// MayAskForEmoji reports whether text may hold a character that AskedAsEmoji is true of: false for nearly every
// text, at the cost of one look over it.
func MayAskForEmoji(text string) bool {
	return strings.IndexByte(text, selectorStart) >= 0 || strings.IndexByte(text, toneStart) >= 0
}

// AskedAsEmoji reports whether after, the text behind the character r, makes an emoji of it, whatever it is by
// itself: with the selector, as in a keycap or a red heart, or with a skin tone where r takes one.
func AskedAsEmoji(r rune, after string) bool {
	const (
		lightest = 0x1F3FB
		darkest  = 0x1F3FF
	)
	if after == "" || after[0] != selectorStart && after[0] != toneStart {
		return false
	}
	next, _ := utf8.DecodeRuneInString(after)
	if next >= lightest && next <= darkest {
		return takesTone(r)
	}

	return next == emojiSelector && !unicode.IsSpace(r)
}

// takesTone reports whether r, a sign that is no emoji by itself, takes a skin tone (Unicode's
// Emoji_Modifier_Base): a pointing or a victory hand, but no smiling face.
func takesTone(r rune) bool {
	switch r {
	case 0x261D, 0x26F9, 0x270C, 0x270D, 0x1F3CB, 0x1F3CC, 0x1F574, 0x1F575, 0x1F590:
		return true
	}

	return false
}

// InCluster reports whether a face must have r, a character of an emoji's cluster, to draw the cluster: not a
// joiner, a selector or another that shows nothing.
func InCluster(r rune) bool { return !DefaultIgnorable(r) }
