package cascade

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
)

// The variables declared in Go (decision 0304): custom properties that hold a
// value of their kind. The engine learns them from the rules and the elements that
// name them, and sets them on an element itself, before the language works out the
// text ones.

// learnedVariables are the variables a Document knows, one for each name: the first
// learned.
type learnedVariables struct {
	list   []*rules.Variable
	byName map[string]*rules.Variable
	// fresh is set by one learned since the registry was last made.
	fresh bool
	// said are the warnings given, by name, and waiting those to give.
	said    map[string]rules.Warning
	waiting []rules.Warning
}

// learn adds the variables of given, and those they follow, whose names are free. One of another kind than
// the holder of its name is left out, with a warning.
func (l *learnedVariables) learn(given []*rules.Variable) {
	for _, named := range given {
		for v := range named.Chain() {
			l.learnOne(v)
		}
	}
}

func (l *learnedVariables) learnOne(v *rules.Variable) {
	held, taken := l.byName[v.Name()]
	switch {
	case !taken:
		l.add(v)
	case held.Kind() != v.Kind():
		l.warn(v.Name(), rules.Warning{
			File: "variable",
			Msg: v.Name() + " is declared twice in Go, as a " + held.Kind().String() + " and as a " +
				v.Kind().String() + ": the first keeps the name",
		})
	}
}

func (l *learnedVariables) add(v *rules.Variable) {
	if l.byName == nil {
		l.byName = map[string]*rules.Variable{}
	}

	l.byName[v.Name()] = v
	l.list = append(l.list, v)
	l.fresh = true
}

// warn has w given with the next warnings, once.
func (l *learnedVariables) warn(name string, w rules.Warning) {
	if l.said[name] == w {
		return
	}
	if l.said == nil {
		l.said = map[string]rules.Warning{}
	}

	l.said[name] = w
	l.waiting = append(l.waiting, w)
}

// warnings takes the warnings to give.
func (l *learnedVariables) warnings() []rules.Warning {
	waiting := l.waiting
	l.waiting = nil

	return waiting
}

// takes reports whether a value of v goes under its name: another variable of
// another kind may hold it.
func (l *learnedVariables) takes(v *rules.Variable) bool {
	if l == nil {
		return true
	}
	held, taken := l.byName[v.Name()]

	return !taken || held.Kind() == v.Kind()
}

// learnSheets learns the variables the rules and the keyframes of sheets name.
func (l *learnedVariables) learnSheets(sheets []*rules.Sheet) {
	for _, s := range sheets {
		l.learn(s.Variables())
	}
}

// register is the registry the sheets, the variables learned and what the scripts
// defined make, a warning waiting for each registration a variable wins over.
func (t *Transitions) register() RegisteredProperties {
	t.variables.fresh = false
	props := RegistrarPlug.Registry(t.all, t.defined, t.variables.list, holdsFor(t.media))
	if props == nil {
		return nil
	}
	if keeper, ok := props.(copyKeeper); ok && t.env.props != nil {
		keeper.AdoptCopies(t.env.props)
	}
	for _, v := range t.variables.list {
		if w, refused := props.Refused(v.Name()); refused {
			t.variables.warn(v.Name(), w)
		}
	}

	return props
}

// registerLearned makes the registry again when an element named a variable no rule
// did, true when the tree is to be styled again for it: without the language, no
// text reads or sets one.
func (t *Transitions) registerLearned() bool {
	if !t.variables.fresh {
		return false
	}
	t.env.props = t.register()
	if t.env.props == nil {
		return false
	}

	t.rekey = true
	if !t.stale {
		t.wholes = append(t.wholes, WholeProperty)
	}
	t.cache.open(t.all, true)
	t.vars.clear()

	return true
}

// setVariables sets the variables decls give a value of Go, over those the element
// starts from, and is what is left for the language: the text ones no variable after
// them wins over, and the variables in the element's font, which a font-size may read
// as text.
func (x *ctx) setVariables(casc cascaded, decls []*rules.Declaration) []*rules.Declaration {
	if !slices.ContainsFunc(decls, setsVariable) {
		return decls
	}

	var left []*rules.Declaration
	var from map[string]*rules.Declaration
	size := casc.longhands[properties.Index[computed.PropFontSize]]
	own := x.c.Customs.Edit(len(decls))
	for _, d := range decls {
		if !setsVariable(d) {
			left = append(left, d)
			continue
		}
		if !x.env.variables.takes(d.Variables()[0]) {
			continue
		}

		left = withoutName(left, d.Name())
		delete(from, d.Name())
		if d.SetFrom() != nil {
			own.Unset(d.Name())
			if custom, inherited := x.c.Customs.Get(d.Name()); inherited {
				own.Set(d.Name(), custom)
			}
			if from == nil {
				from = map[string]*rules.Declaration{}
			}
			from[d.Name()] = d
			continue
		}
		value := givenValue(d)
		inFont := x.readsFont(value)
		if inFont && names(size, d.Name()) {
			x.font.SizeCycle = true
			continue
		}
		if inFont {
			x.font.Size = true
			left = append(left, d)
		}
		own.Set(d.Name(), computed.Custom{Value: x.settledVariable(value)})
	}
	x.c.Customs = own.Customs()

	return x.setFrom(from, left)
}

// withoutName is decls without those of the custom property name, which one after them
// wins over.
func withoutName(decls []*rules.Declaration, name string) []*rules.Declaration {
	return slices.DeleteFunc(decls, func(d *rules.Declaration) bool { return d.Name() == name })
}

// setsVariable reports whether d gives a variable a value of Go, or another variable's.
func setsVariable(d *rules.Declaration) bool { return givenValue(d) != nil || d.SetFrom() != nil }

// givenValue is the value of Go d gives a variable, nil for any other declaration.
func givenValue(d *rules.Declaration) *computed.Settled {
	specified, _ := d.Specified()
	value, _ := specified.(*computed.Settled)

	return value
}

// names reports whether the value of d, nil for none, reads the variable name.
func names(d *rules.Declaration, name string) bool {
	if d == nil {
		return false
	}

	for _, read := range d.Variables() {
		for v := range read.Chain() {
			if v.Name() == name {
				return true
			}
		}
	}

	return false
}

// measured reports whether value is in a unit an element gives.
func measured(value *computed.Settled) bool {
	size, sized := value.Value.(values.Size)

	return sized && (size.Em() != 0 || size.Rem() != 0)
}

// summed reports whether value is a calculation below 0, which a registered property
// holds as the length it came to.
func summed(value *computed.Settled) bool {
	size, sized := value.Value.(values.Size)

	return sized && size.IsSummed()
}

// readsFont reports whether value is in a unit of the element's own font.
func (x *ctx) readsFont(value *computed.Settled) bool {
	size, sized := value.Value.(values.Size)

	return sized && (size.Em() != 0 || x.root && size.Rem() != 0)
}

// settledVariable is value on the element: itself when it reads nothing of it, its
// ems and rems in pixels otherwise.
func (x *ctx) settledVariable(value *computed.Settled) *computed.Settled {
	if !measured(value) && !summed(value) {
		return value
	}

	size, _ := value.Value.(values.Size)

	return &computed.Settled{Value: size.InPixels(float64(x.em), float64(x.rem))}
}
