//ember:token-free
package css

import (
	"github.com/lantervale/ember/internal/documents"
	"github.com/lantervale/ember/ui"
)

// MatchedRules is what the cascade found for the element n at the last frame, the
// strongest first: the rules of the sheets that match it, ember's own among them, its
// style attribute and its presentational attributes, each with its sheet, where it
// opens there, the @media rules and the layer it stands in, and its declarations,
// those a stronger one overrides marked. It is for tools that show a screen's styles;
// it works the cascade of n out again, so ask it for the element looked at, never for
// a tree every frame. Empty for a text node and for an element not yet styled.
func MatchedRules(d *ui.Document, n *ui.Node) []Match {
	element := door.Inside(d).Styled(n)

	return inspect(element).Matched()
}

// ComputedStyle is every property of the element n after the cascade, by name, its
// custom properties last: the value its winning declaration gives it with var()
// replaced and lengths in px, its parent's where it inherits, the initial value
// otherwise. Keywords, colours and percentages stay as written: what layout made of
// them is in BoxesOf, but for the values layout resolves, as ComputedValue gives them.
// As MatchedRules, it is for tools, and costs the cascade of n and of its ancestors. A
// change of n or of an element above it since the last frame, a class on the root
// redefining a custom property, is seen at once, as a browser's getComputedStyle sees
// it.
func ComputedStyle(d *ui.Document, n *ui.Node) []Property {
	inside := door.Inside(d)
	properties := inspect(inside.Restyled(n)).Computed()
	for i, property := range properties {
		if value, resolved := resolvedValue(inside, n, property.Name); resolved {
			properties[i].Value = value
		}
	}

	return properties
}

// ComputedValue is one property of ComputedStyle, false for a name that is no longhand
// of the subset or custom property of n. position, visibility, opacity, the overflows, most displays and
// other keywords and numbers are read from the style n has; any other property costs the
// cascade of n, and of its ancestors where it inherits.
//
// grid-template-columns and grid-template-rows of a grid container laid out are its
// tracks as the last layout sized them, implicit ones too, in px with the names its
// track list gives their lines, as Chrome's getComputedStyle resolves them; a laid out
// element's transform has its percentages resolved against its border box; a positioned
// element's top, right, bottom and left are in pixels as CSSOM resolves them.
func ComputedValue(d *ui.Document, n *ui.Node, name string) (string, bool) {
	inside := door.Inside(d)
	element := inside.Restyled(n)
	if value, held := heldValue(element, name); held {
		return value, true
	}
	if value, resolved := resolvedValue(inside, n, name); resolved {
		return value, true
	}

	return inspect(element).ComputedValue(name)
}

// ComputedValueBeforeLayout is ComputedValue as the cascade computes it, before layout
// resolves it: a transform's functions with their percentages, an inset auto under
// position-area, a margin's percentage, as Typed OM's computedStyleMap reads them. Where
// n's anchors placed it is part of its computed values all the same: an anchor() or an
// anchor-size() is in pixels, and a fallback taken gives its insets, sizes and margins.
func ComputedValueBeforeLayout(d *ui.Document, n *ui.Node, name string) (string, bool) {
	inside := door.Inside(d)
	element := inside.Restyled(n)
	if length, placed := inside.OptionLength(n, name); placed {
		if text := lengthValue(length); text != "" {
			return text, true
		}
	}

	return inspect(element).ComputedValue(name)
}

// ComputedPseudoValue is ComputedValue for a pseudo-element of n, named without its
// colons: the width and height of a ::before or ::after box laid out, other than an
// inline one, are the used size in px, as Chrome's getComputedStyle gives them.
func ComputedPseudoValue(d *ui.Document, n *ui.Node, pseudo, name string) (string, bool) {
	inside := door.Inside(d)
	element := inside.Restyled(n)
	if value, resolved := inside.ResolvedPseudo(n, pseudo, name); resolved {
		return value, true
	}

	return inspect(element).PseudoValue(pseudo, name)
}

// resolvedValue is the property name of n as layout resolves it, a transform as the
// matrix its functions make on the border box; false where its computed value
// stands.
func resolvedValue(inside documents.Document, n *ui.Node, name string) (string, bool) {
	if name != cssTransform {
		return inside.Resolved(n, name)
	}
	shown, size, hasBox := inside.Transformed(n)
	if !hasBox {
		return "", false
	}

	return TransformAt(shown, size), true
}

// RegisterProperty registers a custom property as CSS.registerProperty does.
func RegisterProperty(d *ui.Document, def PropertyDefinition) error {
	return door.Inside(d).Register(def, Defining(def))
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
