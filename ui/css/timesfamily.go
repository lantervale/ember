//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/computed"

// specifiedTransitions are the lists the transition longhands of one element
// give, nil for one it does not set. The five are one list of the computed
// style, put together once all are known (transitionList).
type specifiedTransitions struct {
	properties []string
	durations  []float32
	easings    []computed.Easing
	delays     []float32
	discrete   []bool
}

// given reports whether the element sets a transition longhand.
func (s *specifiedTransitions) given() bool {
	return s.properties != nil ||
		s.durations != nil ||
		s.easings != nil ||
		s.delays != nil ||
		s.discrete != nil
}

// specifiedAnimations are the lists the animation longhands of one element
// give, nil for one it does not set (animationList).
type specifiedAnimations struct {
	names      []specifiedAnimationName
	durations  []float32
	easings    []computed.Easing
	delays     []float32
	iterations []float32
	directions []computed.AnimationDirection
	fills      []computed.AnimationFill
	paused     []bool
	composites []computed.Composite
}

// timesProps are the longhands of transition and animation.
func timesProps() map[string]prop {
	transitions := func(dst, src *computed.Computed) { dst.Transitions = src.Transitions }
	animations := func(dst, src *computed.Computed) { dst.Animations = src.Animations }

	return map[string]prop{
		propTransitionProperty: describedTimes(
			readTransitionTarget,
			func(x *ctx) *[]string { return &x.trans.properties },
			transitions,
		),
		propTransitionDuration: describedTimes(
			readTime,
			func(x *ctx) *[]float32 { return &x.trans.durations },
			transitions,
		),
		propTransitionTiming: describedTimes(
			readEasing,
			func(x *ctx) *[]computed.Easing { return &x.trans.easings },
			transitions,
		),
		propTransitionDelay: describedTimes(
			readTime,
			func(x *ctx) *[]float32 { return &x.trans.delays },
			transitions,
		),
		propTransitionBehavior: describedTimes(
			readDiscrete,
			func(x *ctx) *[]bool { return &x.trans.discrete },
			transitions,
		),
		propAnimationName: describedTimes(
			readAnimationName,
			func(x *ctx) *[]specifiedAnimationName { return &x.anims.names },
			animations,
		),
		propAnimationDuration: describedTimes(
			readTime,
			func(x *ctx) *[]float32 { return &x.anims.durations },
			animations,
		),
		propAnimationTiming: describedTimes(
			readEasing,
			func(x *ctx) *[]computed.Easing { return &x.anims.easings },
			animations,
		),
		propAnimationDelay: describedTimes(
			readTime,
			func(x *ctx) *[]float32 { return &x.anims.delays },
			animations,
		),
		propAnimationCount: describedTimes(
			readIterations,
			func(x *ctx) *[]float32 { return &x.anims.iterations },
			animations,
		),
		propAnimationDir: describedTimes(
			readPlayDirection,
			func(x *ctx) *[]computed.AnimationDirection { return &x.anims.directions },
			animations,
		),
		propAnimationFill: describedTimes(
			readFill,
			func(x *ctx) *[]computed.AnimationFill { return &x.anims.fills },
			animations,
		),
		propAnimationPlay: describedTimes(
			readPaused,
			func(x *ctx) *[]bool { return &x.anims.paused },
			animations,
		),
		propAnimationComposition: describedTimes(
			readComposite,
			func(x *ctx) *[]computed.Composite { return &x.anims.composites },
			animations,
		),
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
	properties := s.properties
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
			Duration: max(entryAt(s.durations, i, 0), 0),
			Easing:   entryAt(s.easings, i, computed.Easing{}),
			Delay:    entryAt(s.delays, i, 0),
			Discrete: entryAt(s.discrete, i, false),
		}
	}

	return out
}

// animationList is the animation list of an element that sets s: an entry for
// each name but none, the other lists repeated or cut to the names' number.
func animationList(s *specifiedAnimations) []computed.Animation {
	var out []computed.Animation
	for i, given := range s.names {
		if given.none {
			continue
		}

		out = append(out, computed.Animation{
			Name:       given.name,
			Duration:   max(entryAt(s.durations, i, 0), 0),
			Easing:     entryAt(s.easings, i, computed.Easing{}),
			Delay:      entryAt(s.delays, i, 0),
			Iterations: entryAt(s.iterations, i, 1),
			Direction:  entryAt(s.directions, i, computed.AnimateNormal),
			Fill:       entryAt(s.fills, i, computed.FillNone),
			Paused:     entryAt(s.paused, i, false),
			Composite:  entryAt(s.composites, i, computed.ComposeReplace),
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
