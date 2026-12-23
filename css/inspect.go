package css

import (
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/css"
)

type (
	// Match is a rule that applies to an element.
	Match = css.Match
	// MatchedDeclaration is a declaration of a Match.
	MatchedDeclaration = css.MatchedDeclaration
	// Origin is where a Match comes from.
	Origin = css.Origin
	// Property is one property of an element after the cascade.
	Property = css.Property
	// PropertyDefinition is what a custom property is registered with.
	PropertyDefinition = css.PropertyDefinition
)

// The origins of a Match.
const (
	Author = css.Author
	Agent  = css.Agent
	Inline = css.Inline
	Hint   = css.Hint
)

// MatchedRules are the rules that apply to n, the strongest first.
func MatchedRules(d *ui.Document, n *ui.Node) []Match {
	return d.MatchedRules(n)
}

// ComputedStyle is every property of n after the cascade.
func ComputedStyle(d *ui.Document, n *ui.Node) []Property {
	return d.ComputedStyle(n)
}

// ComputedValue is the property name of n as getComputedStyle gives it; false for
// one ui does not know.
func ComputedValue(d *ui.Document, n *ui.Node, name string) (string, bool) {
	return d.ComputedValue(n, name)
}

// ComputedValueBeforeLayout is ComputedValue before layout resolves it.
func ComputedValueBeforeLayout(d *ui.Document, n *ui.Node, name string) (string, bool) {
	return d.ComputedValueBeforeLayout(n, name)
}

// ComputedPseudoValue is ComputedValue for a pseudo-element of n.
func ComputedPseudoValue(d *ui.Document, n *ui.Node, pseudo, name string) (string, bool) {
	return d.ComputedPseudoValue(n, pseudo, name)
}

// RegisterProperty registers a custom property as CSS.registerProperty does.
func RegisterProperty(d *ui.Document, def PropertyDefinition) error {
	return d.RegisterProperty(def)
}

// RegisteredProperties are the custom properties RegisterProperty registered, in
// order.
func RegisteredProperties(d *ui.Document) []PropertyDefinition {
	return d.RegisteredProperties()
}
