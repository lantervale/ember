package style

import (
	"unicode"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
)

// VariableValue is what a Variable may hold.
type VariableValue interface {
	AnyColor | Size
}

// Variable is a value rules share by name: Custom declares it, Set gives it a value
// on an element and everything below, Var reads it. It is the custom property of its
// name, which a sheet reads and sets too, and behaves as one that @property
// registers with its kind (decision 0304).
type Variable[T VariableValue] struct {
	of   *rules.Variable
	read *Late[T]
}

// Custom declares the variable name, "--" left out, whose value is first where
// nothing sets it. It is for variables of a package: it panics on a name no sheet can
// write, and on a first value in Em or Rem, which has no element to be measured on.
func Custom[T VariableValue](name string, first T) *Variable[T] {
	if !variableName(name) {
		panic("style: " + name + " is no name of a variable: it is a word, without its --")
	}
	if size, sized := any(first).(Size); sized && (size.Em() != 0 || size.Rem() != 0) {
		panic("style: the first value of " + name + " is in em or rem, and has no element to be measured on")
	}

	declared := rules.NewVariable("--"+name, variableKind(first), computedFirst(first))

	return &Variable[T]{
		of:   declared,
		read: reading[T](declared),
	}
}

// CustomFrom declares the variable name, "--" left out, that is what followed is on the
// element that reads it, until something sets it: a colour of buttons that is the kit's
// own colour, wherever that one is set, unless the program gives the buttons another. A
// sheet that reads it writes both, var(--name, var(--followed)).
func CustomFrom[T VariableValue](name string, followed *Variable[T]) *Variable[T] {
	if !variableName(name) {
		panic("style: " + name + " is no name of a variable: it is a word, without its --")
	}

	declared := rules.NewFollower("--"+name, followed.of)

	return &Variable[T]{
		of:   declared,
		read: reading[T](declared),
	}
}

// Var is the value of v on the element that reads it: the one set nearest above it, or
// on itself. An Em in it was measured on the element that set it.
func Var[T VariableValue](v *Variable[T]) *Late[T] { return v.read }

// VarInto is a value made of v's: a shadow in its colour, a column as wide as it.
//
//	style.BoxShadow(style.VarInto(Accent, func(c style.AnyColor) []style.Shadow { … }))
//
// The function only builds with what it is given, it never asks what that holds: it is
// also given a stand-in, whose value is written var(--accent-color) in a page or a
// report. Each call makes a new value, so keep the Declaration that is given to
// ui.SetStyled every frame.
func VarInto[T VariableValue, Specified any](v *Variable[T], made func(value T) Specified) *Late[Specified] {
	return Into(v.read, made)
}

// Into is VarInto for a function that is given a late value, such as Var(Accent), and
// not the variable: what takes a colour or a late one makes its value of either.
func Into[Given VariableValue, Specified any](
	late *Late[Given],
	made func(value Given) Specified,
) *Late[Specified] {
	settle := func(el Element) (Value[Specified], bool) {
		given, valid := late.For(el)
		if !valid || given.Keyword != NoKeyword {
			return Value[Specified]{Keyword: given.Keyword}, valid
		}
		value, valid := madeOf(made, given.Specified)

		return Value[Specified]{Specified: value}, valid
	}

	into := rules.LateOver(late.Variables(), settle)
	if len(late.Variables()) == 0 {
		return into
	}

	return into.WrittenBy(func() Specified {
		return made(standIn(late))
	})
}

// standIn is the value a language writes as late: what late is made of, or the name of
// the variable it reads alone.
func standIn[T VariableValue](late *Late[T]) T {
	written, ofFunction := late.Written()
	if !ofFunction {
		return nameOf[T](late.Variables()[0])
	}
	given, _ := written.(T)

	return given
}

// madeOf is what made gives of value, false where it adds a keyword the variable holds,
// which a sheet may have set: calc() of it is invalid there too.
func madeOf[T, Specified any](made func(T) Specified, value T) (Specified, bool) {
	var given Specified
	valid := false

	func() {
		defer catchNoSum()
		given = made(value)
		valid = true
	}()

	return given, valid
}

// catchNoSum is deferred: it stops the panic of a Sum of a keyword, and no other.
func catchNoSum() {
	thrown := recover()
	if thrown != nil && thrown != errNoSum {
		panic(thrown)
	}
}

// nameOf is the value a language writes as a reading of v.
func nameOf[T VariableValue](v *rules.Variable) T {
	var stand any = values.ColourValue{Name: v.Reading()}
	if v.Kind() == rules.SizeVariable {
		stand = values.NewSize(computed.Fixed, values.VariableName(v.Reading()))
	}
	named, _ := stand.(T)

	return named
}

// Set gives v a value on the elements of its rule and everything below them.
func Set[T VariableValue](v *Variable[T], value T) Declaration {
	return rules.NewDeclaration(rules.Parts{
		Name:      v.of.Name(),
		Specified: &computed.Settled{Value: value},
		Read:      true,
		Variables: []*rules.Variable{v.of},
	})
}

// SetFrom gives v the value source has on the elements of its rule, for them and
// everything below: a selected row that hands its cells a colour the program may set.
// Variables set from one another in a circle on one element keep what they are above it.
func SetFrom[T VariableValue](v, source *Variable[T]) Declaration {
	return rules.NewSetFrom(v.of, source.of)
}

func reading[T VariableValue](v *rules.Variable) *Late[T] {
	first, _ := v.First().Value.(T)
	settle := func(el Element) (Value[T], bool) {
		for at := range v.Chain() {
			value, set := settledOn[T](el, at)
			if set {
				return Value[T]{Specified: value}, true
			}
		}

		return Value[T]{Specified: first}, true
	}

	return rules.LateOver([]*rules.Variable{v}, settle)
}

// settledOn is the value v is set to for el, false where nothing sets it to one of its
// kind.
func settledOn[T VariableValue](el Element, v *rules.Variable) (T, bool) {
	var none T
	kept, _ := el.Custom(v.Name())
	custom, _ := kept.(computed.Custom)
	settled, typed := custom.Value.(*computed.Settled)
	if !typed {
		return none, false
	}
	value, ofKind := settled.Value.(T)

	return value, ofKind
}

// computedFirst is first as a registered property holds it: a sum is the length it
// comes to.
func computedFirst(first any) any {
	if size, sized := first.(values.Size); sized {
		return size.InPixels(0, 0)
	}

	return first
}

func variableKind(value any) rules.VariableKind {
	if _, sized := value.(values.Size); sized {
		return rules.SizeVariable
	}

	return rules.ColourVariable
}

// variableName reports whether name is a word a sheet can write after "--".
func variableName(name string) bool {
	for i, r := range name {
		letter := r == '_' || r >= utf8Letters || unicode.IsLetter(r)
		inside := i > 0 && (r == '-' || unicode.IsDigit(r))
		if !letter && !inside {
			return false
		}
	}

	return name != ""
}

// utf8Letters is the first character past ASCII: a word takes any from there.
const utf8Letters = '\u0080'
