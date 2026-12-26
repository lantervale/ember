package css

import (
	"reflect"
	"strings"
)

// language is the language's half of a longhand described (decision 0299,
// step 6 of ember#867): read turns the components of a declaration into its
// specified value, with nothing of the element, and write turns that value
// back into the text a declaration says it by, "" for one it cannot say, nil
// for a longhand whose values are written by their type (valueDeclared). The
// engine's half, described, resolves and stores what read gives; the two
// meet by the longhand's name alone (engineProps, languageProps).
type language[Specified any] struct {
	read  func(v []Component) (Specified, bool)
	write func(s Specified) string
	// moving writes the computed value, behind an interface, as
	// getComputedStyle reads it while a transition or an animation moves the
	// longhand (moving.go); nil where the value's type says how
	// (movingByType) or a writer registered by name does (movingText).
	moving func(value any) string
}

// reads is the language of a longhand whose values read reads, written by
// their type.
func reads[Specified any](read func(v []Component) (Specified, bool)) language[Specified] {
	return language[Specified]{read: read}
}

// writtenAs is l with write for the text of its values.
func (l language[Specified]) writtenAs(write func(s Specified) string) language[Specified] {
	l.write = write

	return l
}

// movingAs is l with write for the text of its computed value while it
// moves.
func (l language[Specified]) movingAs(write func(value any) string) language[Specified] {
	l.moving = write

	return l
}

// inWords is l, the language of a longhand of one word, with a value written as
// the first of the words that reads as it.
func (l language[Specified]) inWords(words ...string) language[Specified] {
	return l.writtenAs(func(s Specified) string {
		for _, name := range words {
			value, ok := l.read([]Component{word(name)})
			if ok && reflect.DeepEqual(value, s) {
				return name
			}
		}

		return ""
	})
}

// readAny is read behind an interface, as the table holds it.
func (l language[Specified]) readAny() func(v []Component) (any, bool) {
	return func(v []Component) (any, bool) {
		return l.read(v)
	}
}

// writeAny is write behind an interface, as the table holds it: a value's
// text kept only when read gives the same value of it, since a value with
// no text is an error for its caller, and a wrong one would go unseen.
func (l language[Specified]) writeAny() func(specified any) string {
	write := l.namingAny()

	return func(specified any) string {
		text := write(specified)
		if text == "" {
			return ""
		}

		again, ok := l.read(items(componentsOf(text)))
		if !ok || !reflect.DeepEqual(any(again), specified) {
			return ""
		}

		return text
	}
}

// namingAny is write behind an interface, for a value that names a variable: its text
// is read once the variable has a value, so there is nothing to compare it to.
func (l language[Specified]) namingAny() func(specified any) string {
	write := l.write
	if write == nil {
		write = func(s Specified) string { return valueDeclared(s) }
	}

	return func(specified any) string {
		value, ours := specified.(Specified)
		if !ours {
			return ""
		}

		return write(value)
	}
}

// one reads a value of one component with read; a value of none reads as
// nothing.
func one[Specified any](read func(c Component) (Specified, bool)) func(v []Component) (Specified, bool) {
	return func(v []Component) (Specified, bool) {
		if len(v) == 0 {
			var none Specified
			return none, false
		}

		return read(v[0])
	}
}

// plainly is the language of a plain longhand: a value read as read gives it,
// a value of none as nothing.
func plainly[T any](read func(v []Component) T) language[T] {
	readValue := func(v []Component) (T, bool) {
		if len(v) == 0 {
			var none T
			return none, false
		}

		return read(v), true
	}

	return reads(readValue)
}

// keywords is the language of a longhand of one keyword: read as the value m
// gives the word, the zero value and false for a word m does not have, and
// written as the word m gives the value by.
func keywords[T comparable](m map[string]T) language[T] {
	read := func(c Component) (T, bool) {
		value, ok := m[strings.ToLower(c.Text)]
		return value, ok
	}

	return reads(one(read)).writtenAs(keywordWriter(m)).movingAs(keywordMoving(m))
}

// keywordMoving writes a keyword longhand's computed value while an
// animation or a transition moves it: the one keyword of m its value is,
// "" where none or several are, the declared value then read.
func keywordMoving[T comparable](m map[string]T) func(value any) string {
	return func(value any) string {
		ours, isOurs := value.(T)
		if !isOurs {
			return ""
		}
		found := ""
		for word, v := range m {
			if v != ours {
				continue
			}
			if found != "" {
				return ""
			}
			found = word
		}

		return found
	}
}

// keywordWriter writes a value as the word m gives it by, the first in the alphabet
// where several do.
func keywordWriter[T comparable](m map[string]T) func(value T) string {
	return func(value T) string {
		found := ""
		for word, named := range m {
			if named == value && (found == "" || word < found) {
				found = word
			}
		}

		return found
	}
}
