// Package wordlist finds the words of the scripts that write no spaces between them, Thai, Lao,
// Khmer and Burmese, in a list of the words of each. How it chooses among those a text may hold is
// written after ICU's dictbe.cpp and dictionarydata.cpp (LICENSE-icu), with the two numbers that
// Chromium changes for Khmer, so that lines break as in Chrome.
package wordlist

import "unicode"

// Script is what a script asks of the words found in it.
type Script struct {
	// of are its letters and marks, those that UAX #14 leaves to a list of words.
	of *unicode.RangeTable
	// first is the character that a byte of 0 stands for in its list.
	first rune
	// begins and ends report a character that a word may begin with, and end with.
	begins, ends func(r rune) bool
	// joins is the length from which a word is left alone by what follows it and is no word, and
	// shared how much of a word such a text begins with to be left alone in turn.
	joins, shared int
	// abbreviation and repeat are the signs that go with the word before them, 0 for none.
	abbreviation, repeat rune
}

// The four scripts.
//
//nolint:gochecknoglobals // tables, never written
var (
	Thai = Script{
		of:    unicode.Thai,
		first: 0x0E00,
		begins: func(r rune) bool {
			return within(r, 0x0E01, 0x0E2E) || within(r, 0x0E40, 0x0E44)
		},
		ends: func(r rune) bool {
			return r != 0x0E31 && !within(r, 0x0E40, 0x0E44)
		},
		joins:        3,
		shared:       3,
		abbreviation: 'ฯ',
		repeat:       'ๆ',
	}
	Lao = Script{
		of:    unicode.Lao,
		first: 0x0E80,
		begins: func(r rune) bool {
			return within(r, 0x0E81, 0x0EAE) || within(r, 0x0EDC, 0x0EDD) || within(r, 0x0EC0, 0x0EC4)
		},
		ends:   func(r rune) bool { return !within(r, 0x0EC0, 0x0EC4) },
		joins:  3,
		shared: 3,
	}
	Khmer = Script{
		of:     unicode.Khmer,
		first:  0x1780,
		begins: func(r rune) bool { return within(r, 0x1780, 0x17B3) },
		ends:   func(r rune) bool { return r != 0x17D2 },
		joins:  10, // Chrome's, for its shorter list: ICU has 3 and 3
		shared: 5,
	}
	Burmese = Script{
		of:     unicode.Myanmar,
		first:  0x1000,
		begins: func(r rune) bool { return within(r, 0x1000, 0x102A) },
		ends:   func(rune) bool { return true },
		joins:  3,
		shared: 3,
	}
)

func within(r, low, high rune) bool { return low <= r && r <= high }

// List is the words of one script.
type List struct {
	script Script
	words  trie
}

// New is the list of script's words in data, as this package's gen makes it.
func New(script Script, data []byte) *List { return &List{script: script, words: trie(data)} }

// letter is the byte r is written as in the list, false for a character that has none.
func (l *List) letter(r rune) (byte, bool) {
	switch r {
	case '\u200d':
		return 0xff, true
	case '\u200c':
		return 0xfe, true
	}
	d := r - l.script.first
	if d < 0 || d > 0xfd {
		return 0, false
	}

	return byte(d), true
}

// mostWords is the most words found from one place, the shortest first.
const mostWords = 20

// found are the words of the list that a text goes on with from one place.
type found struct {
	at int
	// lengths are theirs in characters, the shortest first.
	lengths []int
	// prefix is how many characters were read there: those the text shares with the beginning of
	// some word, and the first that it does not, which ICU counts too.
	prefix int
	// now is the word looked at, and liked the one preferred so far.
	now, liked int
}

// from are the words that text goes on with at the place at.
func (l *List) from(text []rune, at int, into *found) *found {
	if into.at == at {
		into.now = len(into.lengths) - 1
		into.liked = into.now

		return into
	}

	*into = found{at: at, lengths: into.lengths[:0]}
	c := cursor{}
	for _, r := range text[at:] {
		into.prefix++
		b, ok := l.letter(r)
		if !ok || !l.words.next(&c, b) {
			break
		}
		if l.words.ends(c) && len(into.lengths) < mostWords {
			into.lengths = append(into.lengths, into.prefix)
		}
		if l.words.over(c) {
			break
		}
	}
	into.now = len(into.lengths) - 1
	into.liked = into.now

	return into
}

func (f *found) any() bool { return len(f.lengths) > 0 }

func (f *found) end() int { return f.at + f.lengths[f.now] }

// shorter goes to the next shorter word, false when there is none.
func (f *found) shorter() bool {
	if f.now <= 0 {
		return false
	}
	f.now--

	return true
}

// Words are the words of l, sorted, each a byte a character as they are written in it.
func (l *List) Words() []string { return l.words.after(cursor{}, nil) }
