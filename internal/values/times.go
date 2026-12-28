package values

import "github.com/lantervale/ember/internal/computed"

// AnimationName is one entry of animation-name: a name, or none, which a
// name in quotes can also read.
type AnimationName = computed.AnimationName

// Transitions are the lists the transition longhands of one element give,
// nil for one it does not set. The five are one list of the computed style,
// put together once all are known (transitionList).
type Transitions = computed.TransitionLists

// Animations are the lists the animation longhands of one element give, nil
// for one it does not set (animationList).
type Animations = computed.AnimationLists
