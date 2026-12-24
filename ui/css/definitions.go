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
	rule T
	// media are the media query lists its sheet was put under, by an @import
	// or a media attribute, as places in its sheet's list.
	media []int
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

// takeDefinitions puts the definitions of from after those of s, which holds
// the media query lists of from base places further on, each inside the lists
// outer too.
func takeDefinitions(s, from *Sheet, outer []int, base int) {
	given := definitionsOf(from)
	if len(given.properties) == 0 && len(given.functions) == 0 {
		return
	}

	define(s, func(d *definitions) {
		d.properties = append(d.properties, definitionsWithin(given.properties, outer, base)...)
		d.functions = append(d.functions, definitionsWithin(given.functions, outer, base)...)
	})
}

// definitionsWithin is keyframesWithin for definitions.
func definitionsWithin[T any](given []definition[T], outer []int, base int) []definition[T] {
	moved := make([]definition[T], len(given))
	for i, d := range given {
		media := slices.Clone(outer)
		for _, at := range d.media {
			media = append(media, base+at)
		}

		moved[i] = definition[T]{rule: d.rule, media: media}
	}

	return moved
}

// holds reports whether the media query lists d stands under in s all hold,
// holding saying which lists hold for the medium.
func (d *definition[T]) holds(s *Sheet, holding func(*conditions.List) bool) bool {
	return !slices.ContainsFunc(d.media, func(at int) bool { return !holding(s.Media[at]) })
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
