package ui

import (
	"github.com/lantervale/ember/internal/dom"
)

// register changes the registered properties by define, and keeps definition among
// them.
func (d *Document) register(definition any, define func(defined any) (any, error)) error {
	if err := d.trans.Redefine(define); err != nil {
		return err
	}
	d.registered = append(d.registered, definition)
	dom.Data(d.top()).Dirty |= dom.DirtyStyle

	return nil
}
