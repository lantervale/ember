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

	declared := rules.NewVariable("--"+name, variableKind(first), first)

	return &Variable[T]{
		of:   declared,
		read: reading[T](declared),
	}
}

// Var is the value of v on the element that reads it: the one set nearest above it, or
// on itself. An Em in it was measured on the element that set it.
func Var[T VariableValue](v *Variable[T]) *Late[T] { return v.read }

// Set gives v a value on the elements of its rule and everything below them.
func Set[T VariableValue](v *Variable[T], value T) Declaration {
	return rules.NewDeclaration(rules.Parts{
		Name:      v.of.Name(),
		Specified: &computed.Settled{Value: value},
		Read:      true,
		Variables: []*rules.Variable{v.of},
	})
}

func reading[T VariableValue](v *rules.Variable) *Late[T] {
	first, _ := v.First().Value.(T)
	settle := func(el Element) (Value[T], bool) {
		kept, _ := el.Custom(v.Name())
		custom, _ := kept.(computed.Custom)
		settled, typed := custom.Value.(*computed.Settled)
		if !typed {
			return Value[T]{Specified: first}, true
		}

		value, ofKind := settled.Value.(T)
		if !ofKind {
			value = first
		}

		return Value[T]{Specified: value}, true
	}

	return rules.LateOver([]*rules.Variable{v}, settle)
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
