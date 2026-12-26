package cascade

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
)

// timed is the engine's half of a longhand of comma-separated entries that is
// one part of a list of the computed style: own is where the element keeps
// its entries until the longhands beside it are known, parents the list its
// parent gave the longhand, nil for none, which inherit on the longhand alone
// takes, and inherit copies the whole of the computed style's, lists and
// list. It never moves.
type timed[T any] struct {
	own     func(x *ctx) *[]T
	parents func(x *ctx) []T
	inherit func(dst, src *computed.Computed)
}

// transitionTimes is a part of the element's transitions: list is its list
// among the transition longhands'.
func transitionTimes[T any](list func(s *computed.TransitionLists) *[]T) timed[T] {
	own := func(x *ctx) *[]T { return list(&x.trans) }
	parents := func(x *ctx) []T {
		given := x.parent.TransitionLists
		if given == nil {
			return nil
		}

		return *list(given)
	}
	inherit := func(dst, src *computed.Computed) {
		dst.Transitions = src.Transitions
		dst.TransitionLists = src.TransitionLists
	}

	return timed[T]{own: own, parents: parents, inherit: inherit}
}

// animationTimes is a part of the element's animations: list is its list
// among the animation longhands'.
func animationTimes[T any](list func(s *computed.AnimationLists) *[]T) timed[T] {
	own := func(x *ctx) *[]T { return list(&x.anims) }
	parents := func(x *ctx) []T {
		given := x.parent.AnimationLists
		if given == nil {
			return nil
		}

		return *list(given)
	}
	inherit := func(dst, src *computed.Computed) {
		dst.Animations = src.Animations
		dst.AnimationLists = src.AnimationLists
	}

	return timed[T]{own: own, parents: parents, inherit: inherit}
}

// engine is d as the table holds it, as described.engine is.
func (d timed[T]) engine() engineProp {
	place := func(x *ctx, entries []T) {
		*d.own(x) = entries
	}
	inheritIn := func(x *ctx) {
		*d.own(x) = d.parents(x)
	}

	return engineProp{
		inherit:   d.inherit,
		inheritIn: inheritIn,
		anim:      anim{kind: still},
		place:     placing(place),
		settle:    settlesTo[[]T],
	}
}

// timesProps are the longhands of transition and animation.
func timesProps() map[string]engineProp {
	return map[string]engineProp{
		computed.PropTransitionProperty: transitionTimes(func(s *computed.TransitionLists) *[]string {
			return &s.Properties
		}).engine(),
		computed.PropTransitionDuration: transitionTimes(func(s *computed.TransitionLists) *[]float32 {
			return &s.Durations
		}).engine(),
		computed.PropTransitionTiming: transitionTimes(func(s *computed.TransitionLists) *[]computed.Easing {
			return &s.Easings
		}).engine(),
		computed.PropTransitionDelay: transitionTimes(func(s *computed.TransitionLists) *[]float32 {
			return &s.Delays
		}).engine(),
		computed.PropTransitionBehavior: transitionTimes(func(s *computed.TransitionLists) *[]bool {
			return &s.Discrete
		}).engine(),
		computed.PropAnimationName: animationTimes(func(s *computed.AnimationLists) *[]computed.AnimationName {
			return &s.Names
		}).engine(),
		computed.PropAnimationDuration: animationTimes(func(s *computed.AnimationLists) *[]float32 {
			return &s.Durations
		}).engine(),
		computed.PropAnimationTiming: animationTimes(func(s *computed.AnimationLists) *[]computed.Easing {
			return &s.Easings
		}).engine(),
		computed.PropAnimationDelay: animationTimes(func(s *computed.AnimationLists) *[]float32 {
			return &s.Delays
		}).engine(),
		computed.PropAnimationCount: animationTimes(func(s *computed.AnimationLists) *[]float32 {
			return &s.Iterations
		}).engine(),
		computed.PropAnimationDir: animationTimes(func(s *computed.AnimationLists) *[]computed.AnimationDirection {
			return &s.Directions
		}).engine(),
		computed.PropAnimationFill: animationTimes(func(s *computed.AnimationLists) *[]computed.AnimationFill {
			return &s.Fills
		}).engine(),
		computed.PropAnimationPlay: animationTimes(func(s *computed.AnimationLists) *[]bool {
			return &s.Paused
		}).engine(),
		computed.PropAnimationComposition: animationTimes(func(s *computed.AnimationLists) *[]computed.Composite {
			return &s.Composites
		}).engine(),
	}
}

// entryAt is what list says of the entry at index, the list repeated to reach
// it; initial for a longhand the element does not set.
func entryAt[T any](list []T, index int, initial T) T {
	if len(list) == 0 {
		return initial
	}

	return list[index%len(list)]
}

// transitionList is the transition list of an element that sets s: an entry
// for each property, the other lists repeated or cut to their number; none for
// transition-property: none.
func transitionList(s *values.Transitions) []computed.Transition {
	properties := s.Properties
	switch {
	case properties == nil:
		properties = []string{computed.WordAll}
	case len(properties) == 1 && properties[0] == computed.WordNone:
		return nil
	}

	out := make([]computed.Transition, len(properties))
	for i, property := range properties {
		out[i] = computed.Transition{
			Property: property,
			Duration: max(entryAt(s.Durations, i, 0), 0),
			Easing:   entryAt(s.Easings, i, computed.Easing{}),
			Delay:    entryAt(s.Delays, i, 0),
			Discrete: entryAt(s.Discrete, i, false),
		}
	}

	return out
}

// animationList is the animation list of an element that sets s: an entry for
// each name but none, the other lists repeated or cut to the names' number.
func animationList(s *values.Animations) []computed.Animation {
	var out []computed.Animation
	for i, given := range s.Names {
		if given.None {
			continue
		}

		out = append(out, computed.Animation{
			Name:       given.Name,
			Duration:   max(entryAt(s.Durations, i, 0), 0),
			Easing:     entryAt(s.Easings, i, computed.Easing{}),
			Delay:      entryAt(s.Delays, i, 0),
			Iterations: entryAt(s.Iterations, i, 1),
			Direction:  entryAt(s.Directions, i, computed.AnimateNormal),
			Fill:       entryAt(s.Fills, i, computed.FillNone),
			Paused:     entryAt(s.Paused, i, false),
			Composite:  entryAt(s.Composites, i, computed.ComposeReplace),
		})
	}

	return out
}

// keyframeEasing is the easing d, a keyframe's animation-timing-function,
// gives the interval the keyframe begins: ease where it is not one easing.
func keyframeEasing(d *rules.Declaration) computed.Easing {
	specified, _ := d.Specified()
	easings, _ := specified.([]computed.Easing)
	if len(easings) != 1 {
		return computed.Easing{}
	}

	return easings[0]
}

// keyframeComposite is how d, a keyframe's animation-composition, has the
// keyframe's values combine: the first it lists, replace where it lists none.
func keyframeComposite(d *rules.Declaration) computed.Composite {
	specified, _ := d.Specified()
	composites, _ := specified.([]computed.Composite)

	return entryAt(composites, 0, computed.ComposeReplace)
}
