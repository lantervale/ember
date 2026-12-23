package css

import "github.com/lantervale/ember/ui/internal/computed"

// describedPlain is a longhand whose value needs nothing of the element,
// described in three parts: read as the value read gives, with nothing of
// the element; resolved as it is; stored in the field get reads,
// interpolating as how says. The words and lists of the table that no
// length, colour or number of the element is in are these (plain).
func describedPlain[T any](
	get func(*computed.Computed) *T,
	read func(v []Component) T,
	how interp[T],
) described[T, T] {
	readValue := func(v []Component) (T, bool) {
		if len(v) == 0 {
			var none T
			return none, false
		}

		return read(v), true
	}
	resolve := func(_ *ctx, value T) T { return value }

	return described[T, T]{read: readValue, resolve: resolve, store: get, how: how}
}

// plain is a described plain longhand in the table's shape, settled late
// on the element where its value is read through variables (late.go).
func plain[T any](get func(*computed.Computed) *T, read func(v []Component) T, how interp[T]) prop {
	return describedPlain(get, read, how).lateProp()
}
