package wordlist

import (
	"unicode"
	"unicode/utf8"
)

// carried are the lists that the program carries, none unless it asks for them.
//
//nolint:gochecknoglobals // filled by the init of ui/words, as a decoder of sounds registers itself
var carried []*List

// Carry has the breaks of texts in list's script found by it.
func Carry(list *List) { carried = append(carried, list) }

// BreaksIn calls found with each byte of text where one word ends and the next begins, in the
// scripts whose lists the program carries.
func BreaksIn(text string, found func(at int)) {
	if len(carried) == 0 || !mayHold(text) {
		return
	}

	for at := 0; at < len(text); {
		r, size := utf8.DecodeRuneInString(text[at:])
		list := listOf(r)
		if list == nil {
			at += size

			continue
		}
		at = list.breaksFrom(text, at, found)
	}
}

// mayHold reports whether text has a character from U+0800 on, as all of these scripts are.
func mayHold(text string) bool {
	for i := range len(text) {
		if text[i] >= 0xE0 {
			return true
		}
	}

	return false
}

func listOf(r rune) *List {
	if r < Thai.first {
		return nil
	}
	for _, list := range carried {
		if list.script.holds(r) {
			return list
		}
	}

	return nil
}

// holds reports a character that UAX #14 leaves to a list of words (its class SA): a letter, a mark
// or a sign of the script, not a digit nor what ends a sentence.
func (s Script) holds(r rune) bool {
	return unicode.Is(s.of, r) && (unicode.IsLetter(r) || unicode.IsMark(r) || unicode.Is(unicode.So, r))
}

// breaksFrom finds the breaks of the text in l's script that begins at the byte at, and is where
// that ends.
func (l *List) breaksFrom(text string, at int, found func(at int)) int {
	var letters []rune
	var places []int
	end := at
	for end < len(text) {
		r, size := utf8.DecodeRuneInString(text[end:])
		if !l.script.holds(r) {
			break
		}
		letters = append(letters, r)
		places = append(places, end)
		end += size
	}

	for _, b := range l.Breaks(letters) {
		found(places[b])
	}

	return end
}
