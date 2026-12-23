package rules

// PositionTry is an @position-try rule: the insets, margins, sizes,
// self-alignment, position-anchor and position-area a fallback of
// position-try-fallbacks naming it gives the element.
type PositionTry struct {
	name         string
	declarations []Declaration
}

// NewPositionTry is the rule named name, a dashed name, of declarations.
func NewPositionTry(name string, declarations []Declaration) PositionTry {
	return PositionTry{name: name, declarations: declarations}
}

// Name is what a fallback names it by.
func (p *PositionTry) Name() string { return p.name }

// Declarations are its declarations, in the order written.
func (p *PositionTry) Declarations() []Declaration { return p.declarations }
