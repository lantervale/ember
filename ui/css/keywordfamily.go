//ember:token-free
package css

import (
	"github.com/lantervale/ember/internal/computed"
)

// describedKeyword is the engine's half of a longhand of one keyword: resolved
// as it is, since a keyword needs nothing of the element; stored in the field
// get reads, flipping halfway when animated. Every keyword longhand of the
// table is one (keyword), its language keywords.
func describedKeyword[T comparable](get func(*computed.Computed) *T) described[T, T] {
	resolve := func(_ *ctx, value T) T { return value }

	return described[T, T]{resolve: resolve, store: get, how: flips[T]()}
}
