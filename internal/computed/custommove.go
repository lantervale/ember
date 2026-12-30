package computed

import "github.com/lantervale/ember/color"

// CustomEnd is one end of a custom property's move: a computed value of it and the style
// that was computed for.
type CustomEnd struct {
	Value any
	On    *Computed
	// Colour is what currentcolor is in Value: nil for the colour of On.
	Colour func() color.Color
	// Under is what a keyframe lays Value on as How says, nil for one that stands alone.
	Under *CustomEnd
	How   Composite
	// Refused is set for what stands in for a value the property did not take: nothing moves
	// from it nor to it, and it adds to nothing.
	Refused bool
	// Implicit is set for an end no keyframe gives: Value is what is under the other.
	Implicit bool
}

// CustomMove moves a custom property between two ends: the value t of the way
// from one to the other where the property's registration has them move, true;
// the end nearer t where they flip instead, as a discrete property does, false.
// The language gives the engine one for each registered property.
type CustomMove func(from, to CustomEnd, t float32) (any, bool)

// Refusal is why a registered custom property has not the value declared.
type Refusal uint8

const (
	// NotRefused is a property that has it, or one of its keywords.
	NotRefused Refusal = iota
	// WrongType is a value its syntax does not take.
	WrongType
	// ReadsItself is a value that comes back to the property.
	ReadsItself
)
