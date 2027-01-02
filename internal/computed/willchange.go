package computed

import "strings"

// WillChange is will-change: the properties an element's page says will move, and what
// naming them does now, as in Chrome, whatever values they have.
type WillChange struct {
	// Names are the properties as written, none for auto.
	Names []string
	// Does is what the names do together.
	Does WillChangeEffects
}

// WillChangeEffects are the effects of properties named in will-change.
type WillChangeEffects uint8

const (
	// WillTransform has the element hold its fixed and absolute boxes as a transform does.
	WillTransform WillChangeEffects = 1 << iota
	// WillFilter has it hold them as a filter does.
	WillFilter
	// WillContain has it hold them as contain: layout does.
	WillContain
	// WillPosition has it hold its absolute boxes as a positioned element does.
	WillPosition
	// WillStack has it paint as a stacking context.
	WillStack
	// WillPaintApart is WillStack for an inline element too, by an animation alone: it is
	// Look.Stacks on the shown style, and never on WillChange.
	WillPaintApart
	// WillReshape has it stand on a whole pixel, as a box that is scaled or turned does.
	WillReshape
)

// NewWillChange is will-change naming names.
func NewWillChange(names []string) WillChange {
	w := WillChange{Names: names}
	for _, name := range names {
		w.Does |= willChangeOf(strings.ToLower(name))
	}

	return w
}

// willChangeOf is what naming a property, in lower case, does: measured in Chrome 158 for
// every property its styles know (ember#1827).
func willChangeOf(name string) WillChangeEffects {
	switch strings.TrimPrefix(name, "-webkit-") {
	case PropTransform, "rotate", "scale", "perspective", "transform-style":
		return WillTransform | WillStack | WillReshape
	case "translate", "offset", "offset-path", "offset-position":
		return WillTransform | WillStack
	case "filter", "backdrop-filter":
		return WillFilter | WillStack
	case "contain":
		return WillContain | WillStack
	case "position":
		return WillPosition | WillStack
	case "opacity", "clip-path", "mask", "mask-image", "mix-blend-mode", "isolation", "view-transition-name":
		return WillStack
	}

	switch name {
	case "-webkit-box-reflect", "-webkit-mask-box-image", "-webkit-mask-box-image-source":
		return WillStack
	}

	return 0
}

// StacksByWillChange reports whether what the element names in will-change has it paint as a
// stacking context, which naming a transform does to no inline element.
func (s *Computed) StacksByWillChange() bool {
	return s.Display != Inline && s.WillChange.Does&WillStack != 0
}
