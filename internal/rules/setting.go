package rules

// Setting is what a rule is given: one declaration, or several that go
// together, as those of a shorthand. A Style takes it too, and an element alone.
type Setting interface {
	Part
	Given
	// Settings are its declarations, in the order they are applied.
	Settings() []Declaration
}

// Settings is d alone.
func (d Declaration) Settings() []Declaration { return []Declaration{d} }

// StyleParts is d alone, whatever the element's states.
func (d Declaration) StyleParts() []Conditional { return unconditional(d) }

// Own is d alone.
func (d Declaration) Own() Piece { return pieceOf(d) }

// Group is several declarations given to a rule as one.
type Group []Declaration

// Settings are the declarations of g.
func (g Group) Settings() []Declaration { return g }

// StyleParts are the declarations of g, whatever the element's states.
func (g Group) StyleParts() []Conditional { return unconditional(g...) }

// Own is the declarations of g.
func (g Group) Own() Piece { return pieceOf(g...) }

func unconditional(declarations ...Declaration) []Conditional {
	return []Conditional{{Declarations: pointersTo(declarations)}}
}

func pieceOf(declarations ...Declaration) Piece {
	return Piece{Plain: pointersTo(declarations)}
}

func pointersTo(declarations []Declaration) []*Declaration {
	list := make([]*Declaration, len(declarations))
	for i, d := range declarations {
		list[i] = &d
	}

	return list
}
