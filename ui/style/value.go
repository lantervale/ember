package style

import "github.com/lantervale/ember/ui/internal/rules"

// Keyword is a keyword of the cascade, which any property takes in place of a
// value of its own: Inherit, Initial, Unset, Revert, RevertLayer; NoKeyword
// for a value that is none.
type Keyword = rules.Keyword

// The keywords of the cascade.
const (
	NoKeyword   = rules.NoKeyword
	Inherit     = rules.Inherit
	Initial     = rules.Initial
	Unset       = rules.Unset
	Revert      = rules.Revert
	RevertLayer = rules.RevertLayer
)

// Value is what a declaration gives a property: a specified value in the
// property's own type, a keyword of the cascade, or a late value, one only
// an element can settle (decision 0299).
type Value[Specified any] struct {
	Specified Specified
	Keyword   Keyword
	Late      *Late[Specified]
}

// Late is a value only an element can settle: var(), attr(), env(), the
// sibling functions, random(). For gives it there, a specified value or a
// keyword of the cascade, never late again; false where it is invalid on
// that element, and the property is then unset. revert and revert-layer
// reached through a variable are Unset.
type Late[Specified any] struct {
	For func(el Element) (Value[Specified], bool)
}
