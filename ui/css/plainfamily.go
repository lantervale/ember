//ember:token-free
package css

import "github.com/lantervale/ember/internal/computed"

// describedPlain is the engine's half of a longhand whose value needs nothing
// of the element: resolved as it is, stored in the field get reads,
// interpolating as how says. The words and lists of the table that no length,
// colour or number of the element is in are these.
func describedPlain[T any](get func(*computed.Computed) *T, how interp[T]) described[T, T] {
	resolve := func(_ *ctx, value T) T { return value }

	return described[T, T]{resolve: resolve, store: get, how: how}
}
