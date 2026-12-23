package rules

// Setting is what a rule is given: one declaration, or several that go
// together, as those of a shorthand.
type Setting interface {
	// Settings are its declarations, in the order they are applied.
	Settings() []Declaration
}

// Settings is d alone.
func (d Declaration) Settings() []Declaration { return []Declaration{d} }

// Group is several declarations given to a rule as one.
type Group []Declaration

// Settings are the declarations of g.
func (g Group) Settings() []Declaration { return g }
