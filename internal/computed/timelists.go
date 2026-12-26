package computed

// AnimationName is one entry of animation-name: a name, or none, which a
// name in quotes can also read.
type AnimationName struct {
	Name string
	None bool
}

// TransitionLists are the lists the transition longhands of one element
// give, nil for one it does not set. The five are one list of the computed
// style, put together once all are known (Transitions); the style keeps
// them so that a child given inherit on one longhand takes that one alone.
type TransitionLists struct {
	Properties []string
	Durations  []float32
	Easings    []Easing
	Delays     []float32
	Discrete   []bool
}

// Given reports whether the element sets a transition longhand.
func (s *TransitionLists) Given() bool {
	return s.Properties != nil ||
		s.Durations != nil ||
		s.Easings != nil ||
		s.Delays != nil ||
		s.Discrete != nil
}

// AnimationLists are the lists the animation longhands of one element give,
// nil for one it does not set, kept as TransitionLists are.
type AnimationLists struct {
	Names      []AnimationName
	Durations  []float32
	Easings    []Easing
	Delays     []float32
	Iterations []float32
	Directions []AnimationDirection
	Fills      []AnimationFill
	Paused     []bool
	Composites []Composite
}

// Given reports whether the element sets an animation longhand.
func (s *AnimationLists) Given() bool {
	return s.Names != nil ||
		s.Durations != nil ||
		s.Easings != nil ||
		s.Delays != nil ||
		s.Iterations != nil ||
		s.Directions != nil ||
		s.Fills != nil ||
		s.Paused != nil ||
		s.Composites != nil
}

// sameTransitionLists reports whether a and b give the same lists: both none,
// or one list for the other's.
func sameTransitionLists(a, b *TransitionLists) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil {
		return false
	}

	return sameSlice(a.Properties, b.Properties) &&
		sameSlice(a.Durations, b.Durations) &&
		sameSlice(a.Easings, b.Easings) &&
		sameSlice(a.Delays, b.Delays) &&
		sameSlice(a.Discrete, b.Discrete)
}

// sameAnimationLists is sameTransitionLists for the animation longhands.
func sameAnimationLists(a, b *AnimationLists) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil {
		return false
	}

	return sameSlice(a.Names, b.Names) &&
		sameSlice(a.Durations, b.Durations) &&
		sameSlice(a.Easings, b.Easings) &&
		sameSlice(a.Delays, b.Delays) &&
		sameSlice(a.Iterations, b.Iterations) &&
		sameSlice(a.Directions, b.Directions) &&
		sameSlice(a.Fills, b.Fills) &&
		sameSlice(a.Paused, b.Paused) &&
		sameSlice(a.Composites, b.Composites)
}
