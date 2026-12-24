package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// describedKeyword is the engine's half of a longhand of one keyword: resolved
// as it is, since a keyword needs nothing of the element; stored in the field
// get reads, flipping halfway when animated. Every keyword longhand of the
// table is one (keyword), its language keywords.
func describedKeyword[T comparable](get func(*computed.Computed) *T) described[T, T] {
	resolve := func(_ *ctx, value T) T { return value }

	return described[T, T]{resolve: resolve, store: get, how: flips[T]()}
}

// keywords is the language of a longhand of one keyword: read as the value m
// gives the word, the zero value and false for a word m does not have, and
// written as the word m gives the value by.
func keywords[T comparable](m map[string]T) language[T] {
	read := func(c Component) (T, bool) {
		value, ok := m[strings.ToLower(c.Text)]
		return value, ok
	}

	return reads(one(read)).writtenAs(keywordWriter(m))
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
