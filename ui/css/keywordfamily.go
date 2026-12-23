package css

import (
	"strings"

	"github.com/lantervale/ember/ui/internal/computed"
)

// describedKeyword is a longhand of one keyword described in three parts: read
// as the value m gives the word, the zero value and false for a word m does not
// have; resolved as it is, since a keyword needs nothing of the element; stored
// in the field get reads, flipping halfway when animated. Every keyword
// longhand of the table is one (keyword).
func describedKeyword[T comparable](get func(*computed.Computed) *T, m map[string]T) described[T, T] {
	read := func(c Component) (T, bool) {
		value, ok := m[strings.ToLower(c.Text)]
		return value, ok
	}
	resolve := func(_ *ctx, value T) T { return value }

	return described[T, T]{
		read:    one(read),
		resolve: resolve,
		store:   get,
		how:     flips[T](),
		write:   keywordWriter(m),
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
