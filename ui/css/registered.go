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
	motion(name string) customMove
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
	// stand for m: a change of it changes the registry.
	on(sheets []*rules.Sheet, m conditions.Media) []bool
	// registry is the custom properties registered by the sheets' rules
	// standing for m and by defined; nil when none is.
	registry(sheets []*rules.Sheet, defined any, m conditions.Media) registeredProperties
}

//nolint:gochecknoglobals // set once at init by the language, as styletext.Plug
var registrarPlug registrar = noRegistrar{}

// noRegistrar registers nothing: HTML without CSS, until the language
// plugs in.
type noRegistrar struct{}

func (noRegistrar) on([]*rules.Sheet, conditions.Media) []bool { return nil }

func (noRegistrar) registry([]*rules.Sheet, any, conditions.Media) registeredProperties {
	return nil
}

// customMotion is how the custom property name moves between two of its
// computed values: as its registration says, or flipping halfway, as a
// discrete property does, where it is not registered.
func (t *Transitions) customMotion(name string) customMove {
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

// redefine gives the Transitions what the page's scripts registered, the
// language's list, and styles the whole tree again with the registry it
// makes, once there are sheets.
func (t *Transitions) redefine(defined any) {
	t.touch()
	t.defined = defined
	if t.all == nil {
		return
	}

	t.env.props = registrarPlug.registry(t.all, t.defined, t.media)
	t.rekey = true
	t.restyleWhole(WholeProperty)
}
