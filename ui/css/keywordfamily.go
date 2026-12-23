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

	return described[T, T]{read: one(read), resolve: resolve, store: get, how: flips[T]()}
}
