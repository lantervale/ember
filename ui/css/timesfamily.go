//ember:token-free
package css

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
)

// timed is the engine's half of a longhand of comma-separated entries that is
// one part of a list of the computed style: list is where the element keeps
// them until the longhands beside it are known, and inherit copies the whole
// list of the computed style. It never moves.
type timed[T any] struct {
	list    func(x *ctx) *[]T
	inherit func(dst, src *computed.Computed)
}

// transitionTimes is a part of the element's transitions.
func transitionTimes[T any](list func(x *ctx) *[]T) timed[T] {
	inherit := func(dst, src *computed.Computed) { dst.Transitions = src.Transitions }

	return timed[T]{list: list, inherit: inherit}
}

// animationTimes is a part of the element's animations.
func animationTimes[T any](list func(x *ctx) *[]T) timed[T] {
	inherit := func(dst, src *computed.Computed) { dst.Animations = src.Animations }

	return timed[T]{list: list, inherit: inherit}
}

// engine is d as the table holds it, as described.engine is.
func (d timed[T]) engine() engineProp {
	place := func(x *ctx, entries []T) {
		*d.list(x) = entries
	}

	return engineProp{
		inherit: d.inherit,
		anim:    anim{kind: still},
		place:   placing(place),
		settle:  settlesTo[[]T],
	}
}

// timesProps are the longhands of transition and animation.
func timesProps() map[string]engineProp {
	return map[string]engineProp{
		computed.PropTransitionProperty: transitionTimes(func(x *ctx) *[]string { return &x.trans.Properties }).engine(),
		computed.PropTransitionDuration: transitionTimes(func(x *ctx) *[]float32 { return &x.trans.Durations }).engine(),
		computed.PropTransitionTiming: transitionTimes(func(x *ctx) *[]computed.Easing { return &x.trans.Easings }).
			engine(),
		computed.PropTransitionDelay:    transitionTimes(func(x *ctx) *[]float32 { return &x.trans.Delays }).engine(),
		computed.PropTransitionBehavior: transitionTimes(func(x *ctx) *[]bool { return &x.trans.Discrete }).engine(),
		computed.PropAnimationName: animationTimes(func(x *ctx) *[]values.AnimationName { return &x.anims.Names }).
			engine(),
		computed.PropAnimationDuration: animationTimes(func(x *ctx) *[]float32 { return &x.anims.Durations }).engine(),
		computed.PropAnimationTiming:   animationTimes(func(x *ctx) *[]computed.Easing { return &x.anims.Easings }).engine(),
		computed.PropAnimationDelay:    animationTimes(func(x *ctx) *[]float32 { return &x.anims.Delays }).engine(),
		computed.PropAnimationCount:    animationTimes(func(x *ctx) *[]float32 { return &x.anims.Iterations }).engine(),
		computed.PropAnimationDir: animationTimes(func(x *ctx) *[]computed.AnimationDirection {
			return &x.anims.Directions
		}).engine(),
		computed.PropAnimationFill: animationTimes(func(x *ctx) *[]computed.AnimationFill { return &x.anims.Fills }).
			engine(),
		computed.PropAnimationPlay: animationTimes(func(x *ctx) *[]bool { return &x.anims.Paused }).engine(),
		computed.PropAnimationComposition: animationTimes(func(x *ctx) *[]computed.Composite { return &x.anims.Composites }).
			engine(),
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
