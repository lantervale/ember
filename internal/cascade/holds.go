package cascade

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
)

// A transform or a filter makes its element hold the fixed and absolute boxes inside. One that
// moves is written on the shown style alone, which layout does not read, so what it does there is
// put on Style, as will-change does: when it starts and when it ends, not at each frame between.

// What has it paint as a stacking context, for the longhands Chrome 158 does so for, is read by
// paint alone. That is on the shown style (nodeAnims.stacks), and restyles nothing.

// holder is what a painted longhand has its element do while it moves.
type holder struct {
	// always is what it does until its animation ends, whatever its value and in its delay
	// too, and does what it does while its value sets it.
	always, does computed.WillChangeEffects
	// set reports whether the value of a style is not none; nil where nothing hangs on it.
	set func(s *computed.Computed) bool
}

// holders are those longhands, by their place in longhands.
//
//nolint:gochecknoglobals // derived from the properties
var holders = func() map[int]holder {
	const moves = computed.WillTransform | computed.WillStack
	transform := func(set func(s *computed.Computed) bool) holder {
		return holder{always: moves | computed.WillPaintApart, does: moves, set: set}
	}
	filter := func(set func(s *computed.Computed) bool) holder {
		return holder{always: computed.WillPaintApart, does: computed.WillFilter, set: set}
	}
	stacks := holder{always: computed.WillPaintApart}

	byName := map[string]holder{
		"transform":       transform(func(s *computed.Computed) bool { return len(s.Transform) > 0 }),
		"translate":       transform(func(s *computed.Computed) bool { return s.Translate.Set }),
		"rotate":          transform(func(s *computed.Computed) bool { return s.Rotate.Set }),
		"scale":           transform(func(s *computed.Computed) bool { return s.Scale.Set }),
		"filter":          filter(func(s *computed.Computed) bool { return len(s.Filters) > 0 }),
		"backdrop-filter": filter(func(s *computed.Computed) bool { return len(s.BackdropFilters) > 0 }),
		"opacity":         stacks,
		"clip-path":       stacks,
	}

	byPlace := map[int]holder{}
	for name, h := range byName {
		byPlace[properties.Index[name]] = h
	}

	return byPlace
}()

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
		if toEnd {
			does |= h.always
		}
		if !inEffect || h.set == nil {
			continue
		}
		// A value on its way to none, or from it, is one still at the end, as in Chrome.
		from, to, _ := tr.at(p)
		if h.set(from.s) || h.set(to.s) {
			does |= h.does
		}
	}

	return does
}

// holds is what a's transitions have their element do until they end, where next, its style, does
// not already. What a transition always does besides, it shows from its first frame to its last.
func (a *nodeAnim) holds(next *computed.Computed) computed.WillChangeEffects {
	var does computed.WillChangeEffects
	for i, r := range a.runs {
		h, known := holders[i]
		if known && h.set != nil && !r.over() && !h.set(next) {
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
