//ember:token-free
package css

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/selectors"
)

// longhandNames are the longhands by name.
//
//nolint:gochecknoglobals // derived from the properties
var longhandNames = slices.Sorted(func(yield func(string) bool) {
	for name := range knownProperties {
		if !yield(name) {
			return
		}
	}
})

// Computed is every longhand of the element n after the cascade, by
// name, then its custom properties: see Property for what a value is.
// It is empty for a text node and for an element Compute has not styled.
func (ins Inspector) Computed(n *dom.Node) []Property {
	if !ins.t.ready(n) {
		return nil
	}
	values := ins.cascaded(n, longhandNames)
	out := make([]Property, 0, len(longhandNames))
	for _, name := range longhandNames {
		out = append(out, Property{Name: name, Value: values[name].text, Declared: values[name].declared})
	}
	customs := dom.Data(n).Style.Customs
	for _, name := range slices.Sorted(customs.Names()) {
		custom, _ := customs.Get(name)
		out = append(out, Property{Name: name, Value: customValueText(custom.Value), Declared: true})
	}
	return out
}

// plainName is the plain property a vendor's name stands for where the
// vendor reads it so (-webkit-appearance), name as it is otherwise.
func plainName(name string) string {
	v, rest := vendorOf(name)
	if v == nil {
		return name
	}
	plain, _ := v.property(rest)
	if plain == "" {
		return name
	}
	return plain
}

// ComputedValue is the one property name of Computed, a longhand or a
// custom property, a logical longhand being the physical one it stands
// for on n; false for another name and where Computed is empty.
// It costs the cascade of n alone unless the property is inherited.
func (ins Inspector) ComputedValue(n *dom.Node, name string) (string, bool) {
	if !ins.t.ready(n) {
		return "", false
	}
	if strings.HasPrefix(name, "--") {
		v, ok := dom.Data(n).Style.Customs.Get(name)
		return customValueText(v.Value), ok
	}
	if _, ok := shorthandText[name]; ok {
		return ins.shorthandValue(n, name)
	}
	name = plainName(name)
	if _, ok := logical[name]; ok {
		f := flowOf(dom.Data(n).Style)
		name = physical(name, f)
	}
	if _, ok := knownProperties[name]; !ok {
		return "", false
	}
	return ins.cascaded(n, []string{name})[name].text, true
}

type cascadedValue struct {
	text     string
	declared bool
}

// cascaded is the value of each of names on n: its own where a
// declaration of n gives one, its parent's where it inherits. One
// inspection is a pass of its own: a rule's :has() on an ancestor is
// answered once and the places of 50,000 siblings found once, as in a
// restyle, where getComputedStyle asks for one property.
func (ins Inspector) cascaded(n *dom.Node, names []string) map[string]cascadedValue {
	selectors.BeginPass()
	defer selectors.EndPass()

	set := ins.t.inspectElement(n)
	on := set.read()
	out, inherited := valuesOf(on, set, names)
	ins.inherit(set, inherited, out)
	inlinifiedFixed(out, on.style())
	ins.moved(n, names, out)
	if set.inTopLayer() {
		topLayerFixed(out)
	}
	return out
}

// PseudoValue is ComputedValue for n's pseudo-element pseudo, named
// without its colons: what its own rules give the longhands it takes,
// the others n's where they inherit, initial otherwise. False for a
// pseudo-element ui does not know, a shorthand and a custom property.
func (ins Inspector) PseudoValue(n *dom.Node, pseudo, name string) (string, bool) {
	if _, known := properties.PseudoElements[pseudo]; !known || !ins.t.ready(n) {
		return "", false
	}
	name = plainName(name)
	if _, ok := knownProperties[name]; !ok {
		return "", false
	}
	return ins.pseudoCascaded(n, pseudo, []string{name})[name].text, true
}

// pseudoCascaded is cascaded for n's pseudo-element pseudo, whose
// parent is n.
func (ins Inspector) pseudoCascaded(n *dom.Node, pseudo string, names []string) map[string]cascadedValue {
	selectors.BeginPass()
	defer selectors.EndPass()

	set := ins.t.inspectPseudo(n, pseudo)
	out, inherited := valuesOf(set.read(), set, names)
	ins.inherit(set, inherited, out)
	if pseudo == kwMarker {
		for name, text := range markerFixed {
			if _, asked := out[name]; asked {
				out[name] = cascadedValue{text: text}
			}
		}
	}
	if pseudo == kwBackdrop {
		topLayerFixed(out)
	}
	return out
}

// inherit writes into out the value of each of names on the element set
// inherits from: their initial values where there is none.
func (ins Inspector) inherit(set *inspectedElement, names []string, out map[string]cascadedValue) {
	above := set.inheritsFrom()
	switch {
	case len(names) == 0:
	case above == nil:
		for _, name := range names {
			out[name] = cascadedValue{text: initialTextOn(set.ownInitial(), name)}
			if isAlignLonghand(name) {
				out[name] = cascadedValue{text: alignComputed(knownProperties[name].Initial)}
			}
		}
	default:
		from := ins.cascaded(above, names)
		for _, name := range names {
			out[name] = from[name]
		}
	}
}

// moved writes into out the value of each of names a transition or an
// animation of n moves.
func (ins Inspector) moved(n *dom.Node, names []string, out map[string]cascadedValue) {
	for _, name := range names {
		text, ok := ins.movingValue(n, name)
		if ok {
			out[name] = cascadedValue{text: text, declared: true}
		}
	}
}

// movingValue is the value of the longhand name on n while a transition
// or an animation moves it, false while none does or it cannot be
// written.
func (ins Inspector) movingValue(n *dom.Node, name string) (string, bool) {
	shown, moves := ins.t.movingStyle(n, name)
	if !moves {
		return "", false
	}
	write := movingText[name]
	if write == nil {
		write = func(c *computed.Computed) string { return writtenMoving(name, c) }
	}
	text := write(shown)
	return text, text != ""
}

// writtenMoving is the value c holds of the longhand name as
// getComputedStyle writes it while the longhand moves, "" for one with no text.
func writtenMoving(name string, c *computed.Computed) string {
	value, kept := heldValue(name, c)
	if !kept {
		return ""
	}

	return longhandLanguages[orderIndex[name]].moving(value)
}
