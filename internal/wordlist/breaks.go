package wordlist

import "unicode"

const (
	// ahead is how many words in a row are good enough.
	ahead = 3
	// least is the least characters looked at: two words of two.
	least = 4
)

// splitter goes through a text of one script word by word. It chooses as ICU's
// DictionaryBreakEngine does, whose lines are Chrome's: the longest word that two others may
// follow, else one that another follows, else the longest.
type splitter struct {
	list *List
	text []rune
	// words are those found from the last places looked at, by the number of the word there.
	words [ahead]found
	count int
}

func (s *splitter) from(at, later int) *found {
	return s.list.from(s.text, at, &s.words[(s.count+later)%ahead])
}

// Breaks are the places in text, all of it in the list's script, between one word and the next.
func (l *List) Breaks(text []rune) []int {
	if len(text) < least || l.script.first == Thai.first && len(text) == least {
		return nil
	}

	s := &splitter{list: l, text: text}
	for i := range s.words {
		s.words[i].at = -1
	}
	var breaks []int
	for at := 0; at < len(text); {
		at = s.word(at)
		if at < len(text) {
			breaks = append(breaks, at)
		}
	}

	return breaks
}

// word is the end of the word at the place at.
func (s *splitter) word(at int) int {
	end := at
	if s.from(at, 0).any() {
		end = at + s.choose(at)
		s.count++
	}

	if end < len(s.text) && end-at < s.list.script.joins {
		next := s.from(end, 0)
		if !next.any() && (end == at || next.prefix < s.list.script.shared) {
			wasWord := end > at
			end = s.resume(end)
			if !wasWord {
				s.count++
			}
		}
	}

	for end < len(s.text) && unicode.Is(unicode.M, s.text[end]) {
		end++
	}

	return s.signs(end)
}

// choose is the length of the best word at the place at.
func (s *splitter) choose(at int) int {
	first := s.from(at, 0)
	if len(first.lengths) == 1 || first.end() >= len(s.text) {
		return first.lengths[first.liked]
	}

	for {
		if second := s.from(first.end(), 1); second.any() {
			first.liked = first.now
			if second.end() >= len(s.text) || s.goesOn(second) {
				break
			}
		}
		if !first.shorter() {
			break
		}
	}

	return first.lengths[first.liked]
}

// goesOn reports whether a third word follows one of the words of second.
func (s *splitter) goesOn(second *found) bool {
	for {
		if s.from(second.end(), 2).any() {
			return true
		}
		if !second.shorter() {
			return false
		}
	}
}

// resume is where a text that is no word ends: before the next place where one may begin and one
// of the list does.
func (s *splitter) resume(at int) int {
	for at++; at < len(s.text); at++ {
		if !s.list.script.ends(s.text[at-1]) || !s.list.script.begins(s.text[at]) {
			continue
		}
		if s.from(at, 1).any() {
			break
		}
	}

	return at
}

// signs is the end of a word that ends at end, with the signs that go with it: Thai's of an
// abbreviation and of a repeat, where no word begins with them.
func (s *splitter) signs(end int) int {
	abbreviation, repeat := s.list.script.abbreviation, s.list.script.repeat
	if abbreviation == 0 || end >= len(s.text) || s.from(end, 0).any() {
		return end
	}

	if s.text[end] == abbreviation && s.text[end-1] != abbreviation && s.text[end-1] != repeat {
		end++
	}
	if end < len(s.text) && s.text[end] == repeat && s.text[end-1] != repeat {
		end++
	}

	return end
}
