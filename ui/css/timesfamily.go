//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/computed"

// specifiedTransitions are the lists the transition longhands of one element
// give, nil for one it does not set. The five are one list of the computed
// style, put together once all are known (transitionList).
type specifiedTransitions struct {
	Properties []string
	Durations  []float32
	Easings    []computed.Easing
	Delays     []float32
	Discrete   []bool
}

// given reports whether the element sets a transition longhand.
func (s *specifiedTransitions) given() bool {
	return s.Properties != nil ||
		s.Durations != nil ||
		s.Easings != nil ||
		s.Delays != nil ||
		s.Discrete != nil
}

// specifiedAnimations are the lists the animation longhands of one element
// give, nil for one it does not set (animationList).
type specifiedAnimations struct {
	Names      []specifiedAnimationName
	Durations  []float32
	Easings    []computed.Easing
	Delays     []float32
	Iterations []float32
	Directions []computed.AnimationDirection
	Fills      []computed.AnimationFill
	Paused     []bool
	Composites []computed.Composite
}

// timesProps are the longhands of transition and animation.
func timesProps() map[string]prop {
	transitions := func(dst, src *computed.Computed) { dst.Transitions = src.Transitions }
	animations := func(dst, src *computed.Computed) { dst.Animations = src.Animations }

	return map[string]prop{
		propTransitionProperty: describedTimes(
			readTransitionTarget,
			func(x *ctx) *[]string { return &x.trans.Properties },
			transitions,
		),
		propTransitionDuration: describedTimes(
			readTime,
			func(x *ctx) *[]float32 { return &x.trans.Durations },
			transitions,
		),
		propTransitionTiming: describedTimes(
			readEasing,
			func(x *ctx) *[]computed.Easing { return &x.trans.Easings },
			transitions,
		),
		propTransitionDelay: describedTimes(
			readTime,
			func(x *ctx) *[]float32 { return &x.trans.Delays },
			transitions,
		),
		propTransitionBehavior: describedTimes(
			readDiscrete,
			func(x *ctx) *[]bool { return &x.trans.Discrete },
			transitions,
		),
		propAnimationName: describedTimes(
			readAnimationName,
			func(x *ctx) *[]specifiedAnimationName { return &x.anims.Names },
			animations,
		),
		propAnimationDuration: describedTimes(
			readTime,
			func(x *ctx) *[]float32 { return &x.anims.Durations },
			animations,
		),
		propAnimationTiming: describedTimes(
			readEasing,
			func(x *ctx) *[]computed.Easing { return &x.anims.Easings },
			animations,
		),
		propAnimationDelay: describedTimes(
			readTime,
			func(x *ctx) *[]float32 { return &x.anims.Delays },
			animations,
		),
		propAnimationCount: describedTimes(
			readIterations,
			func(x *ctx) *[]float32 { return &x.anims.Iterations },
			animations,
		),
		propAnimationDir: describedTimes(
			readPlayDirection,
			func(x *ctx) *[]computed.AnimationDirection { return &x.anims.Directions },
			animations,
		),
		propAnimationFill: describedTimes(
			readFill,
			func(x *ctx) *[]computed.AnimationFill { return &x.anims.Fills },
			animations,
		),
		propAnimationPlay: describedTimes(
			readPaused,
			func(x *ctx) *[]bool { return &x.anims.Paused },
			animations,
		),
		propAnimationComposition: describedTimes(
			readComposite,
			func(x *ctx) *[]computed.Composite { return &x.anims.Composites },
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
