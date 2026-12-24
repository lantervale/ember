package css

import (
	"github.com/lantervale/ember/internal/documents"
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
	element := door.Inside(d).Styled(n)

	return css.Inspect(element).Matched()
}

// ComputedStyle is every property of n after the cascade.
func ComputedStyle(d *ui.Document, n *ui.Node) []Property {
	inside := door.Inside(d)
	properties := css.Inspect(inside.Restyled(n)).Computed()
	for i, property := range properties {
		if value, resolved := resolvedValue(inside, n, property.Name); resolved {
			properties[i].Value = value
		}
	}

	return properties
}

// ComputedValue is the property name of n as getComputedStyle gives it; false for
// one ui does not know.
func ComputedValue(d *ui.Document, n *ui.Node, name string) (string, bool) {
	inside := door.Inside(d)
	element := inside.Restyled(n)
	if value, resolved := resolvedValue(inside, n, name); resolved {
		return value, true
	}

	return css.Inspect(element).ComputedValue(name)
}

// ComputedValueBeforeLayout is ComputedValue before layout resolves it.
func ComputedValueBeforeLayout(d *ui.Document, n *ui.Node, name string) (string, bool) {
	element := door.Inside(d).Restyled(n)

	return css.Inspect(element).ComputedValue(name)
}

// ComputedPseudoValue is ComputedValue for a pseudo-element of n.
func ComputedPseudoValue(d *ui.Document, n *ui.Node, pseudo, name string) (string, bool) {
	element := door.Inside(d).Restyled(n)

	return css.Inspect(element).PseudoValue(pseudo, name)
}

// resolvedValue is the property name of n as layout resolves it, a transform as the
// matrix its functions make on the border box; false where its computed value
// stands.
func resolvedValue(inside documents.Document, n *ui.Node, name string) (string, bool) {
	if name != "transform" {
		return inside.Resolved(n, name)
	}
	shown, size, hasBox := inside.Transformed(n)
	if !hasBox {
		return "", false
	}

	return css.TransformAt(shown, size), true
}

// RegisterProperty registers a custom property as CSS.registerProperty does.
func RegisterProperty(d *ui.Document, def PropertyDefinition) error {
	return door.Inside(d).Register(def, css.Defining(def))
}

// RegisteredProperties are the custom properties RegisterProperty registered, in
// order.
func RegisteredProperties(d *ui.Document) []PropertyDefinition {
	registered := door.Inside(d).Registered()
	if len(registered) == 0 {
		return nil
	}

	definitions := make([]PropertyDefinition, len(registered))
	for i, one := range registered {
		definitions[i], _ = one.(PropertyDefinition)
	}

	return definitions
}
