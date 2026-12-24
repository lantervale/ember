//ember:token-free
package css

import "github.com/lantervale/ember/internal/computed"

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

// lateProp is d met with its language l, in the table's shape, as
// described.lateProp is.
func (d timed[T]) lateProp(l language[[]T]) prop {
	return prop{engineProp: d.engine(), languageProp: l.prop()}
}

// timesProps are the longhands of transition and animation.
func timesProps() map[string]prop {
	return map[string]prop{
		propTransitionProperty: transitionTimes(func(x *ctx) *[]string { return &x.trans.Properties }).
			lateProp(entriesOf(readTransitionTarget)),
		propTransitionDuration: transitionTimes(func(x *ctx) *[]float32 { return &x.trans.Durations }).
			lateProp(entriesOf(readTime)),
		propTransitionTiming: transitionTimes(func(x *ctx) *[]computed.Easing { return &x.trans.Easings }).
			lateProp(entriesOf(readEasing)),
		propTransitionDelay: transitionTimes(func(x *ctx) *[]float32 { return &x.trans.Delays }).
			lateProp(entriesOf(readTime)),
		propTransitionBehavior: transitionTimes(func(x *ctx) *[]bool { return &x.trans.Discrete }).
			lateProp(entriesOf(readDiscrete)),
		propAnimationName: animationTimes(func(x *ctx) *[]specifiedAnimationName { return &x.anims.Names }).
			lateProp(entriesOf(readAnimationName)),
		propAnimationDuration: animationTimes(func(x *ctx) *[]float32 { return &x.anims.Durations }).
			lateProp(entriesOf(readTime)),
		propAnimationTiming: animationTimes(func(x *ctx) *[]computed.Easing { return &x.anims.Easings }).
			lateProp(entriesOf(readEasing)),
		propAnimationDelay: animationTimes(func(x *ctx) *[]float32 { return &x.anims.Delays }).
			lateProp(entriesOf(readTime)),
		propAnimationCount: animationTimes(func(x *ctx) *[]float32 { return &x.anims.Iterations }).
			lateProp(entriesOf(readIterations)),
		propAnimationDir: animationTimes(func(x *ctx) *[]computed.AnimationDirection { return &x.anims.Directions }).
			lateProp(entriesOf(readPlayDirection)),
		propAnimationFill: animationTimes(func(x *ctx) *[]computed.AnimationFill { return &x.anims.Fills }).
			lateProp(entriesOf(readFill)),
		propAnimationPlay: animationTimes(func(x *ctx) *[]bool { return &x.anims.Paused }).
			lateProp(entriesOf(readPaused)),
		propAnimationComposition: animationTimes(func(x *ctx) *[]computed.Composite { return &x.anims.Composites }).
			lateProp(entriesOf(readComposite)),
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
func transitionList(s *specifiedTransitions) []computed.Transition {
	properties := s.Properties
	switch {
	case properties == nil:
		properties = []string{kwAll}
	case len(properties) == 1 && properties[0] == kwNone:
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
func animationList(s *specifiedAnimations) []computed.Animation {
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
func keyframeEasing(d *Declaration) computed.Easing {
	specified, _ := d.Specified()
	easings, _ := specified.([]computed.Easing)
	if len(easings) != 1 {
		return computed.Easing{}
	}

	return easings[0]
}

// keyframeComposite is how d, a keyframe's animation-composition, has the
// keyframe's values combine: the first it lists, replace where it lists none.
func keyframeComposite(d *Declaration) computed.Composite {
	specified, _ := d.Specified()
	composites, _ := specified.([]computed.Composite)

	return entryAt(composites, 0, computed.ComposeReplace)
}
