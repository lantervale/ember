//ember:token-free
package css

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/selectors"
)

// longhandNames are the longhands by name.
//
//nolint:gochecknoglobals // derived from the properties
var longhandNames = slices.Sorted(func(yield func(string) bool) {
	for name := range properties.Known {
		if !yield(name) {
			return
		}
	}
})

// Computed is every longhand of the element after the cascade, by
// name, then its custom properties: see Property for what a value is.
// It is empty for no element.
func (ins Inspector) Computed() []Property {
	if !ins.of.Styled() {
		return nil
	}
	values := ins.cascaded(longhandNames)
	out := make([]Property, 0, len(longhandNames))
	for _, name := range longhandNames {
		out = append(out, Property{
			Name:     name,
			Value:    unsetColourText(name, values[name].text, ins.of.Style()),
			Declared: values[name].declared,
		})
	}
	customs := ins.of.Style().Customs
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
// for on the element; false for another name and where Computed is empty.
// It costs the cascade of the element alone unless the property is inherited.
func (ins Inspector) ComputedValue(name string) (string, bool) {
	if !ins.of.Styled() {
		return "", false
	}
	if strings.HasPrefix(name, "--") {
		v, ok := ins.of.Style().Customs.Get(name)
		return customValueText(v.Value), ok
	}
	if _, ok := shorthandText[name]; ok {
		return ins.shorthandValue(name)
	}
	name = plainName(name)
	if _, ok := properties.Logical[name]; ok {
		f := properties.FlowOf(ins.of.Style())
		name = properties.Physical(name, f)
	}
	if _, ok := properties.Known[name]; !ok {
		return "", false
	}

	text := ins.cascaded([]string{name})[name].text

	return unsetColourText(name, text, ins.of.Style()), true
}

type cascadedValue struct {
	text     string
	declared bool
}

// cascaded is the value of each of names on the element: its own where a
// declaration of it gives one, its parent's where it inherits. One
// inspection is a pass of its own: a rule's :has() on an ancestor is
// answered once and the places of 50,000 siblings found once, as in a
// restyle, where getComputedStyle asks for one property.
func (ins Inspector) cascaded(names []string) map[string]cascadedValue {
	selectors.BeginPass()
	defer selectors.EndPass()

	set := ins.of.Inspected()
	on := set.Read()
	out, inherited := valuesOf(on, set, names)
	inherit(set, inherited, out)
	inlinifiedFixed(out, on.Style())
	blockifiedFixed(out, on.Style())
	scrollingFixed(on, set, out)
	ins.moved(names, out)
	if set.InTopLayer() {
		topLayerFixed(out)
	}
	return out
}

// PseudoValue is ComputedValue for the element's pseudo-element pseudo, named
// without its colons: what its own rules give the longhands it takes,
// the others the element's where they inherit, initial otherwise. False for a
// pseudo-element ui does not know, a shorthand and a custom property.
func (ins Inspector) PseudoValue(pseudo, name string) (string, bool) {
	if _, known := properties.PseudoElements[pseudo]; !known || !ins.of.Styled() {
		return "", false
	}
	name = plainName(name)
	if _, ok := properties.Known[name]; !ok {
		return "", false
	}
	return ins.pseudoCascaded(pseudo, []string{name})[name].text, true
}

// pseudoCascaded is cascaded for the element's pseudo-element pseudo, whose
// parent is the element.
func (ins Inspector) pseudoCascaded(pseudo string, names []string) map[string]cascadedValue {
	selectors.BeginPass()
	defer selectors.EndPass()

	set := ins.of.InspectedPseudo(pseudo)
	on := set.Read()
	out, inherited := valuesOf(on, set, names)
	inherit(set, inherited, out)
	if pseudo == kwBefore || pseudo == kwAfter {
		blockifiedFixed(out, on.Style())
	}
	if pseudo == kwMarker {
		markerDisplayFixed(out, on.Style())
		for name, text := range markerFixed {
			if _, asked := out[name]; asked {
				out[name] = cascadedValue{text: text}
			}
		}
	}
	if pseudo == kwFirstLine {
		firstLineFixed(out)
	}
	if pseudo == kwFirstLetter {
		floated, _ := valuesOf(on, set, []string{cssFloat})
		firstLetterFixed(out, floated[cssFloat].text)
	}
	if pseudo == kwBackdrop {
		topLayerFixed(out)
	}
	for name, value := range out {
		value.text = unsetColourText(name, value.text, on.Style())
		out[name] = value
	}
	return out
}

// inherit writes into out the value of each of names on the element set
// inherits from: their initial values where there is none.
func inherit(set *cascade.InspectedElement, names []string, out map[string]cascadedValue) {
	above := set.InheritsFrom()
	switch {
	case len(names) == 0:
	case !above.Styled():
		for _, name := range names {
			out[name] = cascadedValue{text: initialTextOn(set.OwnInitial(), name)}
			if isAlignLonghand(name) {
				out[name] = cascadedValue{text: alignComputed(properties.Known[name].Initial)}
			}
		}
	default:
		from := inspect(above).cascaded(names)
		for _, name := range names {
			out[name] = from[name]
			if hasCurrentColour(above, name) {
				out[name] = cascadedValue{text: elementColour(set.Read().Style())}
			}
		}
	}
}

// currentColours are the longhands of one colour, each with the mark of a style that has it
// as currentcolor.
//
//nolint:gochecknoglobals,goconst // lookup table
var currentColours = map[string]computed.CurrentColorFields{
	"background-color":           computed.BackgroundCurrent,
	"border-top-color":           computed.BorderTopCurrent,
	"border-right-color":         computed.BorderRightCurrent,
	"border-bottom-color":        computed.BorderBottomCurrent,
	"border-left-color":          computed.BorderLeftCurrent,
	"outline-color":              computed.OutlineCurrent,
	"text-decoration-color":      computed.DecorationCurrent,
	"-webkit-text-stroke-color":  computed.StrokeCurrent,
	"caret-color":                computed.CaretCurrent,
	"accent-color":               computed.AccentCurrent,
	computed.PropColumnRuleColor: computed.ColumnRuleCurrent,
	computed.PropRowRuleColor:    computed.RowRuleCurrent,
	computed.PropEmphasisColor:   computed.EmphasisCurrent,
}

// hasCurrentColour reports whether the element shows the longhand name as currentcolor. One
// that inherits it has its own colour there, whatever the element's is.
func hasCurrentColour(element cascade.StyledElement, name string) bool {
	style := element.Style()
	if shown, moves := element.MovingStyle(name); moves {
		style = shown
	}
	if name == "-webkit-text-fill-color" { //nolint:goconst // the property alone
		return !style.TextFilled
	}

	return style.CurrentColor&currentColours[name] != 0
}

// moved writes into out the value of each of names a transition or an
// animation of the element moves.
func (ins Inspector) moved(names []string, out map[string]cascadedValue) {
	for _, name := range names {
		text, ok := ins.movingValue(name)
		if ok {
			out[name] = cascadedValue{text: text, declared: true}
		}
	}
}

// movingValue is the value of the longhand name on the element while a transition
// or an animation moves it, false while none does or it cannot be
// written.
func (ins Inspector) movingValue(name string) (string, bool) {
	shown, moves := ins.of.MovingStyle(name)
	if !moves {
		return "", false
	}
	text := textOf(name, shown)

	return text, text != ""
}

// writtenMoving is the value c holds of the longhand name as
// getComputedStyle writes it while the longhand moves, "" for one with no text.
func writtenMoving(name string, c *computed.Computed) string {
	value, kept := cascade.HeldValue(name, c)
	if !kept {
		return ""
	}

	return longhandLanguages[properties.Index[name]].moving(value)
}
