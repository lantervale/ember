package computed

import (
	"iter"
	"maps"
	"reflect"
)

// Custom is one custom property's value: what the language that computed
// it keeps, opaque to the engine, which passes it down and compares it
// with ==; and whether attr() made it, which the language remembers to
// refuse a url built from it (CSS Values 5, attr() security).
type Custom struct {
	Value   any
	Tainted bool
}

// Customs are an element's custom properties (--name), set and inherited
// by css, each with its taint. A Customs is never changed once an element
// holds it: an element that sets one gets another (Edit, With, Without),
// and the elements alike share one, told apart by its Identity. The zero
// Customs holds none. Inside, the values and the taints are two maps, the
// taints nil while none is tainted, as the two fields they replace were.
type Customs struct {
	values   map[string]any
	taints   map[string]bool
	identity *Identity
}

// Identity is what one Customs and its copies point to, and no other
// Customs. Who remembers one holds it, so its address is given to no other
// meanwhile, as that of the values could be once the elements drop them.
// It has a size for each to have an address of its own.
type Identity struct{ _ byte }

// NewCustoms holds values and taints as an element's custom properties,
// taking both maps as its own.
func NewCustoms(values map[string]any, taints map[string]bool) Customs {
	made := Customs{
		values: values,
		taints: taints,
	}
	if values != nil {
		made.identity = new(Identity)
	}

	return made
}

// Get is the custom property name, false when the element has none.
func (c Customs) Get(name string) (Custom, bool) {
	value, has := c.values[name]

	return Custom{Value: value, Tainted: c.taints[name]}, has
}

// Len is how many custom properties the element has.
func (c Customs) Len() int {
	return len(c.values)
}

// Identity tells the Customs the elements alike share from one holding
// the same values of its own: the two differ in it, and a copy of one is
// the same. Those holding none share nil.
func (c Customs) Identity() *Identity { return c.identity }

// Names are the custom properties' names, in no order.
func (c Customs) Names() iter.Seq[string] {
	return func(yield func(string) bool) {
		for name := range c.values {
			if !yield(name) {
				return
			}
		}
	}
}

// All are the custom properties with their values, in no order.
func (c Customs) All() iter.Seq2[string, Custom] {
	return func(yield func(string, Custom) bool) {
		for name, value := range c.values {
			if !yield(name, Custom{Value: value, Tainted: c.taints[name]}) {
				return
			}
		}
	}
}

// Equal reports whether c and o hold the same custom properties with the
// same taints: at once for one shared by both, and the zero Customs equal
// to one holding none.
func (c Customs) Equal(o Customs) bool {
	same := func(a, b bool) bool { return a == b }

	return sameEntries(c.values, o.values, SameCustom) && sameEntries(c.taints, o.taints, same)
}

// sameEntries is true at once for one map held by both, and for two
// empty ones, nil or not.
func sameEntries[V any](a, b map[string]V, same func(a, b V) bool) bool {
	if len(a) != len(b) {
		return false
	}

	return len(a) == 0 || reflect.ValueOf(a).Pointer() == reflect.ValueOf(b).Pointer() || maps.EqualFunc(a, b, same)
}

// Editing is a copy of a Customs being changed, before an element holds
// it: Set and Unset, then Customs. Its zero value edits none.
type Editing struct {
	values map[string]any
	taints map[string]bool
}

// Edit is a copy of c to change, with room for extra more.
func (c Customs) Edit(extra int) Editing {
	e := Editing{values: make(map[string]any, len(c.values)+extra)}
	maps.Copy(e.values, c.values)
	e.taints = maps.Clone(c.taints)

	return e
}

// Set gives name the value v.
func (e *Editing) Set(name string, v Custom) {
	if e.values == nil {
		e.values = map[string]any{}
	}
	e.values[name] = v.Value
	e.taint(name, v.Tainted)
}

// Unset takes name away.
func (e *Editing) Unset(name string) {
	delete(e.values, name)
	e.taint(name, false)
}

// taint marks name tainted or not, the taints map made on the first taint
// and left nil until then.
func (e *Editing) taint(name string, on bool) {
	switch {
	case on && e.taints == nil:
		e.taints = map[string]bool{name: true}
	case on:
		e.taints[name] = true
	default:
		delete(e.taints, name)
	}
}

// Customs is what the editing made, an element's own.
func (e Editing) Customs() Customs {
	return NewCustoms(e.values, e.taints)
}

// With is a copy of c with name set to v.
func (c Customs) With(name string, v Custom) Customs {
	e := c.Edit(1)
	e.Set(name, v)

	return e.Customs()
}

// Without is a copy of c with name taken away.
func (c Customs) Without(name string) Customs {
	e := c.Edit(0)
	e.Unset(name)

	return e.Customs()
}
