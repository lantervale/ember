package values

import "github.com/lantervale/ember/ui/internal/computed"

// Display is display as a declaration says it, and as the computed style keeps
// it: the display type the element lays out as, and what its word says beside
// it. The zero value is inline.
type Display struct {
	parts DisplayParts
}

// DisplayParts are what a Display is made of.
type DisplayParts struct {
	// Type is what the element lays out as: a list item, a flow root, a table
	// and its parts are blocks, with their flag beside.
	Type      computed.Display
	ListItem  bool
	FlowRoot  bool
	Table     bool
	TablePart computed.TablePart
	Ruby      computed.RubyPart
	// WebkitBox is a flex container written -webkit-box or -webkit-inline-box.
	WebkitBox bool
}

// NewDisplay is the display made of parts.
func NewDisplay(parts DisplayParts) Display { return Display{parts: parts} }

// Parts are what d is made of.
func (d Display) Parts() DisplayParts { return d.parts }
