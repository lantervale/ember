package selector

import "github.com/lantervale/ember/ui/internal/selectors"

// Subject is what a selector designates: the elements of a Selector, or a
// PseudoElement of each.
type Subject = selectors.Subject

// PseudoElement is a part of the elements of a selector, such as their
// placeholder. It ends the selector: what the element must be is asked before.
type PseudoElement = selectors.PseudoElement

// GeneratedBox is a ::before or an ::after, a PseudoElement that can have a
// marker.
type GeneratedBox = selectors.GeneratedBox

// BarState is what a part of a scrollbar can be asked to be: a BarPlace or a
// PointerState.
type BarState = selectors.BarState

// BarPlace is where a part of a scrollbar stands.
type BarPlace = selectors.BarPlace

const (
	Vertical   = selectors.Vertical
	Horizontal = selectors.Horizontal
	// AtStart and AtEnd are the side of the thumb a button or a piece of the
	// track is on.
	AtStart = selectors.AtStart
	AtEnd   = selectors.AtEnd
	// Decrement and Increment are what a button, or a press on a piece of the
	// track, does to the scroll.
	Decrement = selectors.Decrement
	Increment = selectors.Increment
	// NoButton is a piece of the track with no button at its end.
	NoButton = selectors.NoButton
	// CornerPresent is a bar that leaves a corner to the other.
	CornerPresent = selectors.CornerPresent
)

// PointerState is what the pointer does to a part of a scrollbar or of a
// control.
type PointerState = selectors.PointerState

const (
	Hovered = selectors.Hovered
	Pressed = selectors.Pressed
)
