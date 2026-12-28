//ember:token-free
package css

import (
	"slices"

	"github.com/lantervale/ember/internal/conditions"
)

// definitions are a sheet's @property rules and its @function rules, in
// order: its Definitions.
type definitions struct {
	properties []definition[*registration]
	functions  []definition[*customFunction]
}

// definition is an @property or @function rule where it stands in its sheet.
type definition[T any] struct {
	name string
	rule T
	// media are the media query lists it is under, those of the @media rules
	// round it and of the @import or the media attribute its sheet came by,
	// as places in its sheet's list.
	media []int
	// layer is the cascade layer it is in, as a place from 1 in its sheet's
	// list, 0 for none.
	layer int
}

// definitionsOf are the definitions of s, empty for a sheet without any.
func definitionsOf(s *Sheet) definitions {
	kept, _ := s.Definitions.(*definitions)
	if kept == nil {
		return definitions{}
	}

	return *kept
}

// define has add put a definition in those of s, a sheet being read.
func define(s *Sheet, add func(d *definitions)) {
	kept, _ := s.Definitions.(*definitions)
	if kept == nil {
		kept = &definitions{}
		s.Definitions = kept
	}

	add(kept)
}

// placement is where the definitions of a sheet go in another, which holds its
// media query lists base places further on, each inside the lists outer too, and
// its layers at the places layers, within for a definition in none.
type placement struct {
	outer  []int
	base   int
	layers []int
	within int
}

// takeDefinitions puts the definitions of from, placed as at says, after those
// of s.
func takeDefinitions(s, from *Sheet, at placement) {
	given := definitionsOf(from)
	if len(given.properties) == 0 && len(given.functions) == 0 {
		return
	}

	define(s, func(d *definitions) {
		d.properties = append(d.properties, definitionsWithin(given.properties, at)...)
		d.functions = append(d.functions, definitionsWithin(given.functions, at)...)
	})
}

// definitionsWithin is keyframesWithin for definitions.
func definitionsWithin[T any](given []definition[T], at placement) []definition[T] {
	moved := make([]definition[T], len(given))
	for i, d := range given {
		media := slices.Clone(at.outer)
		for _, m := range d.media {
			media = append(media, at.base+m)
		}

		layer := at.within
		if d.layer > 0 {
			layer = at.layers[d.layer-1]
		}

		moved[i] = definition[T]{name: d.name, rule: d.rule, media: media, layer: layer}
	}

	return moved
}

// holds reports whether the media query lists d stands under in s all hold,
// holding saying which lists hold for the medium.
func (d *definition[T]) holds(s *Sheet, holding func(*conditions.List) bool) bool {
	return !slices.ContainsFunc(d.media, func(at int) bool { return !holding(s.Media[at]) })
}

// standing are the definitions of one kind in sheets whose media query lists
// hold, by name: of those with one name, the last in the strongest layer. ranks
// are the layers' (cascade.LayerRanks).
func standing[T any](
	sheets []*Sheet,
	ranks [][]int32,
	holds func(*conditions.List) bool,
	kind func(definitions) []definition[T],
) map[string]T {
	won := map[string]T{}
	rankOf := map[string]int32{}
	for si, s := range sheets {
		for _, d := range kind(definitionsOf(s)) {
			if !d.holds(s, holds) {
				continue
			}

			var rank int32
			if d.layer > 0 {
				rank = ranks[si][d.layer-1]
			}

			if kept, has := rankOf[d.name]; has && kept < rank {
				continue
			}
			won[d.name], rankOf[d.name] = d.rule, rank
		}
	}

	return won
}

// definitionsOn says, rule by rule, which definitions of sheets put under
// media query lists stand, holds saying which lists hold for the medium; nil
// when none is under any.
func definitionsOn(sheets []*Sheet, holds func(*conditions.List) bool) []bool {
	var on []bool
	for _, s := range sheets {
		given := definitionsOf(s)
		on = appendHolding(on, given.properties, s, holds)
		on = appendHolding(on, given.functions, s, holds)
	}

	return on
}

func appendHolding[T any](on []bool, given []definition[T], s *Sheet, holds func(*conditions.List) bool) []bool {
	for i := range given {
		if len(given[i].media) > 0 {
			on = append(on, given[i].holds(s, holds))
		}
	}

	return on
}
