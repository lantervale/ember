package cascade

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/rules"
)

// RegisteredProperties is what the engine reads of the custom properties a
// page registers, by its @property rules and by its scripts. The language
// builds it (registrar.registry); nil while nothing is registered.
type RegisteredProperties interface {
	// Registered reports whether the custom property name is registered.
	Registered(name string) bool
	// Motion is how the registered property name moves between two of its
	// computed values.
	Motion(name string) computed.CustomMove
	// InheritedCustoms is what an element's custom properties start from:
	// its parent's, the registered ones that don't inherit at their initial
	// values, or, for the root, every registered one's initial value.
	InheritedCustoms(parent computed.Customs, root bool) computed.Customs
	// Refused is the warning of the registration of name left out because a
	// variable of Go holds the name; false for none.
	Refused(name string) (rules.Warning, bool)
}

// copyKeeper is a registry that keeps the copies InheritedCustoms made
// for the elements under each parent, and takes an earlier registry's
// where its resets are the same: a sheet landing remakes the registry, and
// the elements keep sharing their maps across it.
type copyKeeper interface {
	AdoptCopies(from any)
}

// registrar is how the language reads what a page registers: the
// @property rules of its sheets that stand for a medium, and what its
// scripts registered (defined, the language's own list, which the
// Transitions keep as it is given). The language plugs its own in at init
// (registrarPlug); at the cut it goes with styletext.Language.
type registrar interface {
	// On says, rule by rule, which definitions under media query lists
	// stand, holds saying which lists hold for the medium: a change of it
	// changes the registry.
	On(sheets []*rules.Sheet, holds func(*conditions.List) bool) []bool
	// Registry is the custom properties registered by the sheets' rules
	// standing, by defined and by variables, those of Go, which win; nil when
	// none is.
	Registry(
		sheets []*rules.Sheet,
		defined any,
		variables []*rules.Variable,
		holds func(*conditions.List) bool,
	) RegisteredProperties
}

// holdsFor says which media query lists hold for m.
func holdsFor(m conditions.Media) func(*conditions.List) bool {
	return func(l *conditions.List) bool { return conditions.MatchesMedium(l, m) }
}

//nolint:gochecknoglobals // set once at init by the language, as styletext.Plug
var RegistrarPlug registrar = noRegistrar{}

// noRegistrar registers nothing: HTML without CSS, until the language
// plugs in.
type noRegistrar struct{}

func (noRegistrar) On([]*rules.Sheet, func(*conditions.List) bool) []bool { return nil }

func (noRegistrar) Registry(
	[]*rules.Sheet,
	any,
	[]*rules.Variable,
	func(*conditions.List) bool,
) RegisteredProperties {
	return nil
}

// customMotion is how the custom property name moves between two of its
// computed values: as its registration says, or flipping halfway, as a
// discrete property does, where it is not registered.
func (t *Transitions) customMotion(name string) computed.CustomMove {
	if t.env.props != nil && t.env.props.Registered(name) {
		return t.env.props.Motion(name)
	}

	return flipCustom
}

// flipCustom is the motion of an unregistered custom property: the end
// nearer t, never moving.
func flipCustom(from, to computed.CustomEnd, t float32) (any, bool) {
	if t < 0.5 {
		return from.Value, false
	}

	return to.Value, false
}

// Redefine changes what the page's scripts registered, the language's list:
// define is given the list as it stands and answers the next one, or why it
// refuses, which changes nothing. The whole tree is styled again with the
// registry the new list makes, once there are sheets.
func (t *Transitions) Redefine(define func(defined any) (any, error)) error {
	defined, err := define(t.defined)
	if err != nil {
		return err
	}

	if refused := t.refusedBy(defined); refused != nil {
		return refused
	}

	t.touch()
	t.defined = defined
	if t.all == nil {
		return nil
	}

	t.env.props = t.register()
	t.rekey = true
	t.restyleWhole(WholeProperty)

	return nil
}

// refusedBy is why defined, the language's next list, registers nothing more: a
// variable of Go holds the name it adds. The names the list had are warned of
// already.
func (t *Transitions) refusedBy(defined any) error {
	if len(t.variables.list) == 0 {
		return nil
	}
	props := RegistrarPlug.Registry(nil, defined, t.variables.list, holdsFor(t.media))
	before := RegistrarPlug.Registry(nil, t.defined, t.variables.list, holdsFor(t.media))
	if props == nil || before == nil {
		return nil
	}
	for _, v := range t.variables.list {
		_, already := before.Refused(v.Name())
		if w, refused := props.Refused(v.Name()); refused && !already {
			return w
		}
	}

	return nil
}
