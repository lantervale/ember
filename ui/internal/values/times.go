package values

import "github.com/lantervale/ember/ui/internal/computed"

// AnimationName is one entry of animation-name: a name, or none, which a
// name in quotes can also read.
type AnimationName struct {
	Name string
	None bool
}

// Transitions are the lists the transition longhands of one element give,
// nil for one it does not set. The five are one list of the computed style,
// put together once all are known (transitionList).
type Transitions struct {
	Properties []string
	Durations  []float32
	Easings    []computed.Easing
	Delays     []float32
	Discrete   []bool
}

// Given reports whether the element sets a transition longhand.
func (s *Transitions) Given() bool {
	return s.Properties != nil ||
		s.Durations != nil ||
		s.Easings != nil ||
		s.Delays != nil ||
		s.Discrete != nil
}

// Animations are the lists the animation longhands of one element give, nil
// for one it does not set (animationList).
type Animations struct {
	Names      []AnimationName
	Durations  []float32
	Easings    []computed.Easing
	Delays     []float32
	Iterations []float32
	Directions []computed.AnimationDirection
	Fills      []computed.AnimationFill
	Paused     []bool
	Composites []computed.Composite
}
