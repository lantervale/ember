package selectors

// BarState is what a part of a scrollbar can be asked to be: a BarPlace or a
// PointerState.
type BarState interface {
	partState() PartState
}

// BarPlace is where a part of a scrollbar stands.
type BarPlace uint8

const (
	// Vertical and Horizontal are the way of the bar.
	Vertical BarPlace = iota
	Horizontal
	// AtStart and AtEnd are the side of the thumb a button or a piece of the
	// track is on.
	AtStart
	AtEnd
	// Decrement and Increment are what a button, or a press on a piece of the
	// track, does to the scroll.
	Decrement
	Increment
	// NoButton is a piece of the track with no button at its end.
	NoButton
	// CornerPresent is a bar that leaves a corner to the other.
	CornerPresent
)

func (p BarPlace) partState() PartState {
	switch p {
	case Vertical:
		return PartVertical
	case Horizontal:
		return PartHorizontal
	case AtStart:
		return PartStart
	case AtEnd:
		return PartEnd
	case Decrement:
		return PartDecrement
	case Increment:
		return PartIncrement
	case NoButton:
		return PartNoButton
	case CornerPresent:
		return PartCornerPresent
	}

	return 0
}

// PointerState is what the pointer does to a part of a scrollbar or of a
// control.
type PointerState uint8

const (
	Hovered PointerState = iota
	Pressed
)

func (p PointerState) partState() PartState {
	if p == Pressed {
		return PartActive
	}

	return PartHover
}
