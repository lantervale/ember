//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/computed"

// layered is the engine's half of a longhand of layers, a comma-separated
// list (decision 0299, step 6 of ember#867): each resolves one layer on the
// element, store is the field of the computed style that holds the list, and
// how the way two lists interpolate. Its language is a layerLanguage, each
// layer read with nothing of the element.
type layered[Specified, Computed any] struct {
	each  func(x *ctx, s Specified) Computed
	store func(c *computed.Computed) *[]Computed
	how   interp[[]Computed]
}

// described is d as the engine's half of the whole list: every layer
// resolved in turn into the list stored.
func (d layered[Specified, Computed]) described() described[[]Specified, []Computed] {
	resolveAll := func(x *ctx, layers []Specified) []Computed {
		out := make([]Computed, len(layers))
		for i, layer := range layers {
			out[i] = d.each(x, layer)
		}

		return out
	}

	return described[[]Specified, []Computed]{resolve: resolveAll, store: d.store, how: d.how}
}

// lateProp is d met with its language l, in the table's shape, settled late
// on the element where its value is read through variables, as
// described.lateProp is.
func (d layered[Specified, Computed]) lateProp(l layerLanguage[Specified]) prop {
	return d.described().lateProp(l.language())
}

// stillLayers is the engine's half of a longhand of layers that need nothing
// of the element and flip halfway when animated.
func stillLayers[T any](store func(*computed.Computed) *[]T) layered[T, T] {
	asRead := func(_ *ctx, layer T) T { return layer }

	return layered[T, T]{each: asRead, store: store, how: flips[[]T]()}
}
