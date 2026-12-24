//ember:token-free
package css

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/rules"
)

// registeredProperties is what the engine reads of the custom properties a
// page registers, by its @property rules and by its scripts. The language
// builds it (registrar.registry); nil while nothing is registered.
type registeredProperties interface {
	// registered reports whether the custom property name is registered.
	registered(name string) bool
	// motion is how the registered property name moves between two of its
	// computed values.
	motion(name string) computed.CustomMove
	// inheritedCustoms is what an element's custom properties start from:
	// its parent's, the registered ones that don't inherit at their initial
	// values, or, for the root, every registered one's initial value.
	inheritedCustoms(parent computed.Customs, root bool) computed.Customs
}

// registrar is how the language reads what a page registers: the
// @property rules of its sheets that stand for a medium, and what its
// scripts registered (defined, the language's own list, which the
// Transitions keep as it is given). The language plugs its own in at init
// (registrarPlug); at the cut it goes with styletext.Language.
type registrar interface {
	// on says, rule by rule, which definitions under media query lists
	// stand, holds saying which lists hold for the medium: a change of it
	// changes the registry.
	on(sheets []*rules.Sheet, holds func(*conditions.List) bool) []bool
	// registry is the custom properties registered by the sheets' rules
	// standing and by defined; nil when none is.
	registry(sheets []*rules.Sheet, defined any, holds func(*conditions.List) bool) registeredProperties
}

// holdsFor says which media query lists hold for m.
func holdsFor(m conditions.Media) func(*conditions.List) bool {
	return func(l *conditions.List) bool { return conditions.MatchesMedium(l, m) }
}

//nolint:gochecknoglobals // set once at init by the language, as styletext.Plug
var registrarPlug registrar = noRegistrar{}

// noRegistrar registers nothing: HTML without CSS, until the language
// plugs in.
type noRegistrar struct{}

func (noRegistrar) on([]*rules.Sheet, func(*conditions.List) bool) []bool { return nil }

func (noRegistrar) registry([]*rules.Sheet, any, func(*conditions.List) bool) registeredProperties {
	return nil
}

// customMotion is how the custom property name moves between two of its
// computed values: as its registration says, or flipping halfway, as a
// discrete property does, where it is not registered.
func (t *Transitions) customMotion(name string) computed.CustomMove {
	if t.env.props != nil && t.env.props.registered(name) {
		return t.env.props.motion(name)
	}

	return flipCustom
}

// flipCustom is the motion of an unregistered custom property: the end
// nearer t, never moving.
func flipCustom(a, b any, t float32, _, _ *computed.Computed) (any, bool) {
	if t < 0.5 {
		return a, false
	}

	return b, false
}

// redefine changes what the page's scripts registered, the language's list:
// define is given the list as it stands and answers the next one, or why it
// refuses, which changes nothing. The whole tree is styled again with the
// registry the new list makes, once there are sheets.
func (t *Transitions) redefine(define func(defined any) (any, error)) error {
	defined, err := define(t.defined)
	if err != nil {
		return err
	}

	t.touch()
	t.defined = defined
	if t.all == nil {
		return nil
	}

	t.env.props = registrarPlug.registry(t.all, t.defined, holdsFor(t.media))
	t.rekey = true
	t.restyleWhole(WholeProperty)

	return nil
}
