package computed

// CustomEnd is one end of a custom property's move: a computed value of it and the style
// that was computed for.
type CustomEnd struct {
	Value any
	On    *Computed
	// Under is what a keyframe lays Value on as How says, nil for one that stands alone.
	Under *CustomEnd
	How   Composite
}

// CustomMove moves a custom property between two ends: the value t of the way
// from one to the other where the property's registration has them move, true;
// the end nearer t where they flip instead, as a discrete property does, false.
// The language gives the engine one for each registered property.
type CustomMove func(from, to CustomEnd, t float32) (any, bool)
