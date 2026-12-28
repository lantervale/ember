package cascade

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
)

// A transform or a filter makes its element hold the fixed and absolute boxes inside. One that
// moves is written on the shown style alone, which layout does not read, so what it does there is
// put on Style, as will-change does: when it starts and when it ends, not at each frame between.

// holder is what a painted longhand that makes its element hold boxes does while it moves.
type holder struct {
	does computed.WillChangeEffects
	// whatever is set for a transform, which does so until its animation ends, whatever its
	// value and in its delay too. Any other does so while its value sets it.
	whatever bool
	// set reports whether the value of a style is not none.
	set func(s *computed.Computed) bool
}

// holders are those longhands, by their place in longhands.
//
//nolint:gochecknoglobals // derived from the properties
var holders = func() map[int]holder {
	const moves = computed.WillTransform | computed.WillStack
	transform := func(set func(s *computed.Computed) bool) holder {
		return holder{does: moves, whatever: true, set: set}
	}
	filter := func(set func(s *computed.Computed) bool) holder {
		return holder{does: computed.WillFilter, set: set}
	}

	byName := map[string]holder{
		"transform":       transform(func(s *computed.Computed) bool { return len(s.Transform) > 0 }),
		"translate":       transform(func(s *computed.Computed) bool { return s.Translate.Set }),
		"rotate":          transform(func(s *computed.Computed) bool { return s.Rotate.Set }),
		"scale":           transform(func(s *computed.Computed) bool { return s.Scale.Set }),
		"filter":          filter(func(s *computed.Computed) bool { return len(s.Filters) > 0 }),
		"backdrop-filter": filter(func(s *computed.Computed) bool { return len(s.BackdropFilters) > 0 }),
	}

	byPlace := map[int]holder{}
	for name, h := range byName {
		byPlace[properties.Index[name]] = h
	}

	return byPlace
}()

// between reports whether the value at e between those of from and to is not none: it is that of
// to alone at the end.
func (h holder) between(from, to *computed.Computed, e float32) bool {
	return h.set(to) || h.set(from) && e < 1
}

// holds is what an's tracks have its element do now, at p between their keyframes, in effect when
// it shows one.
func (an *animation) holds(p float32, inEffect bool) computed.WillChangeEffects {
	if an.off {
		return 0
	}
	toEnd := an.phaseNow() == before || an.phaseNow() == active

	var does computed.WillChangeEffects
	for i := range an.tracks {
		tr := &an.tracks[i]
		h, known := holders[tr.index]
		if !known {
			continue
		}
		if h.whatever && toEnd {
			does |= h.does
			continue
		}
		if !inEffect {
			continue
		}
		from, to, e := tr.at(p)
		if h.between(from.s, to.s, e) {
			does |= h.does
		}
	}

	return does
}

// holds is what a's transitions have their element do until they end, where next, its style, does
// not already.
func (a *nodeAnim) holds(next *computed.Computed) computed.WillChangeEffects {
	var does computed.WillChangeEffects
	for i, r := range a.runs {
		h, known := holders[i]
		if known && !r.over() && !h.set(next) {
			does |= h.does
		}
	}

	return does
}

// holding is over with what a's transitions have the element do besides, noted for their end.
func (a *nodeAnim) holding(over []override, next *computed.Computed) []override {
	does := a.holds(next)
	a.held = does != 0
	if a.held {
		over = append(over, doing(does))
	}

	return over
}

// doing is the override that has an element do what will-change would.
func doing(does computed.WillChangeEffects) override {
	return override{index: -1, does: does}
}
