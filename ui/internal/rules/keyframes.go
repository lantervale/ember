package rules

// Keyframes is an @keyframes rule: what the animations naming it run through, a
// keyframe for each offset its selectors give.
type Keyframes struct {
	name   string
	frames []Keyframe
}

// NewKeyframes is the rule named name of frames, in the order written.
func NewKeyframes(name string, frames []Keyframe) Keyframes {
	return Keyframes{name: name, frames: frames}
}

// Name is what an animation names it by.
func (k *Keyframes) Name() string { return k.name }

// Frames are its keyframes, in the order written.
func (k *Keyframes) Frames() []Keyframe { return k.frames }

// Keyframe is the declarations of one offset of an @keyframes rule, with the
// animation-timing-function of the interval it begins among them.
type Keyframe struct {
	at           float32
	declarations []Declaration
}

// NewKeyframe is the keyframe of declarations at the offset at, from 0 to 1.
func NewKeyframe(at float32, declarations []Declaration) Keyframe {
	return Keyframe{at: at, declarations: declarations}
}

// At is its offset, from 0 to 1.
func (k *Keyframe) At() float32 { return k.at }

// Declarations are its declarations, in the order written.
func (k *Keyframe) Declarations() []Declaration { return k.declarations }
