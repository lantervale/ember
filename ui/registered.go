package ui

import (
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/css"
)

// RegisterProperty registers a custom property as a page's
// CSS.registerProperty does, over any @property rule of its name: its
// values compute as its syntax's type, which transitions and animations
// interpolate, and it inherits only as def says. A name registered so
// before, or an invalid definition, is an error.
func (d *Document) RegisterProperty(def css.PropertyDefinition) error {
	return d.register(def, css.Defining(def))
}

// RegisteredProperties are the custom properties RegisterProperty
// registered, in order.
func (d *Document) RegisteredProperties() []css.PropertyDefinition {
	if len(d.registered) == 0 {
		return nil
	}

	definitions := make([]css.PropertyDefinition, len(d.registered))
	for i, one := range d.registered {
		definitions[i], _ = one.(css.PropertyDefinition)
	}

	return definitions
}

// register changes the registered properties by define, and keeps definition among
// them.
func (d *Document) register(definition any, define func(defined any) (any, error)) error {
	if err := d.trans.Redefine(define); err != nil {
		return err
	}
	d.registered = append(d.registered, definition)
	dom.Data(d.html).Dirty |= dom.DirtyStyle

	return nil
}
