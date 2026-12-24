package ui

import "github.com/lantervale/ember/ui/css"

// computedValue is the property name of n as css.ComputedValue gives it, for the
// tests inside this package, which ember/css imports; empty for a name it does not
// know.
func computedValue(d *Document, n *Node, name string) string {
	inside := insideDocument{d}
	element := inside.Restyled(n)
	if value, resolved := inside.Resolved(n, name); resolved {
		return value
	}

	value, _ := css.Inspect(element).ComputedValue(name)

	return value
}
