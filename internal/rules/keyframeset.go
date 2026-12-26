package rules

import "slices"

// KeyframeSet is the frames an animation runs through, under the name its events and
// warnings go by. It is never changed: a copy is the same set, and the zero value is
// none.
type KeyframeSet struct {
	name   string
	frames []ProgramKeyframe
}

// NewKeyframeSet is the set of frames named name.
func NewKeyframeSet(name string, frames []ProgramKeyframe) KeyframeSet {
	return KeyframeSet{
		name:   name,
		frames: slices.Clone(frames),
	}
}

// Name is what an animation names it by, "" for none.
func (s KeyframeSet) Name() string { return s.name }

// FramesOf are the frames of s, in the order given.
func FramesOf(s KeyframeSet) []ProgramKeyframe { return s.frames }
