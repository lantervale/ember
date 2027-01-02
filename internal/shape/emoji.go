package shape

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// emojiSelector is the selector that makes the character before it an emoji (VS16).
const emojiSelector = 0xFE0F

// keycap is the mark that puts a key round the digit before it.
const keycap = 0x20E3

// TheMachinesEmoji stands, in the ranges of a face, for every cluster that a selector or a tone makes an emoji:
// a character of no text, so that no unicode-range of a page says it.
const TheMachinesEmoji = unicode.MaxRune + 1

// MayAskForEmoji reports whether text may hold a character that AskedAsEmoji is true of: false for nearly every
// text, at the cost of two looks over it. They are for the whole selector and for most of a tone: the first byte
// alone starts the commas of Chinese too, and that of a tone every emoji.
func MayAskForEmoji(text string) bool {
	const (
		selector   = "\uFE0F"
		startsTone = "\xF0\x9F\x8F"
	)

	return strings.Contains(text, selector) || strings.Contains(text, startsTone)
}

// Presentation is how a text has the signs that may be emoji where no selector says so.
type Presentation uint8

const (
	// ByItself draws each as its font has it.
	ByItself Presentation = iota
	// AsPictures makes an emoji of each.
	AsPictures
)

// MayAskForEmoji is the function of that name for a text drawn so: each text may hold such a sign where they
// are all pictures, a digit being one.
func (p Presentation) MayAskForEmoji(text string) bool {
	return p == AsPictures || MayAskForEmoji(text)
}

// AskedAsEmoji is the function of that name for a text drawn so. A sign drawn as a picture stays one before its
// keycap, a tone or a joiner, and is as its font has it before the selector for text, or under an accent, as in
// Chrome.
func (p Presentation) AskedAsEmoji(r rune, after string) bool {
	if p != AsPictures || !MayBeEmoji(r) {
		return AskedAsEmoji(r, after)
	}
	if after == "" {
		return true
	}

	next, _ := utf8.DecodeRuneInString(after)
	switch next {
	case emojiSelector, keycap:
		return true
	}

	return !unicode.Is(unicode.M, next)
}

// AskedAsEmoji reports whether after, the text behind the character r, makes an emoji of it, whatever it is by
// itself: with the selector, as in a keycap or a red heart, or with a skin tone where r takes one.
func AskedAsEmoji(r rune, after string) bool {
	const (
		selectorStart = 0xEF // the first byte of the selector, and of a tone
		toneStart     = 0xF0
		lightest      = 0x1F3FB
		darkest       = 0x1F3FF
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
