package rules

import (
	"iter"
	"slices"

	"github.com/lantervale/ember/internal/computed"
)

// VariableKind is what a Variable holds.
type VariableKind uint8

const (
	// ColourVariable holds a values.ColourValue.
	ColourVariable VariableKind = iota
	// SizeVariable holds a values.Size.
	SizeVariable
)

func (k VariableKind) String() string {
	if k == SizeVariable {
		return "size"
	}

	return "colour"
}

// Variable is a custom property declared in Go: its name, "--" included, its kind,
// and the value it has where nothing sets it (decision 0304).
type Variable struct {
	name  string
	kind  VariableKind
	first *computed.Settled
	// follows is the variable it is where nothing sets it, nil for one that is first.
	follows *Variable
}

// NewVariable is the variable name of a kind, first its value where nothing sets it.
func NewVariable(name string, kind VariableKind, first any) *Variable {
	return &Variable{
		name:  name,
		kind:  kind,
		first: &computed.Settled{Value: first},
	}
}

// NewFollower is the variable name that is, where nothing sets it, what followed is
// there.
func NewFollower(name string, followed *Variable) *Variable {
	return &Variable{
		name:    name,
		kind:    followed.kind,
		first:   followed.first,
		follows: followed,
	}
}

// Name is its name in a sheet, "--" included.
func (v *Variable) Name() string { return v.name }

// Kind is what it holds.
func (v *Variable) Kind() VariableKind { return v.kind }

// Follows is the variable v is where nothing sets it, nil for one with a first value.
func (v *Variable) Follows() *Variable { return v.follows }

// Chain is v, then the variable it follows, and so on to the one with a first value.
func (v *Variable) Chain() iter.Seq[*Variable] {
	return func(yield func(*Variable) bool) {
		for at := v; at != nil; at = at.follows {
			if !yield(at) {
				return
			}
		}
	}
}

// Reading is what var() holds to read v: its name, and for one that follows another,
// that one's reading.
func (v *Variable) Reading() string {
	if v.follows == nil {
		return v.name
	}

	return v.name + ", var(" + v.follows.Reading() + ")"
}

// First is its value where nothing sets it, nor one it follows.
func (v *Variable) First() *computed.Settled { return v.first }

// LateOver is a late value that settle works out from variables.
func LateOver[Specified any](
	variables []*Variable,
	settle func(el Element) (Value[Specified], bool),
) *Late[Specified] {
	return &Late[Specified]{
		For:       settle,
		variables: variables,
	}
}

// WrittenBy is l, a function of its variables, with written its value where each is
// its name alone: for a language to write, never for an element.
func (l *Late[Specified]) WrittenBy(written func() Specified) *Late[Specified] {
	l.written = written

	return l
}

// Written is what WrittenBy gave, false for a late value that is its variable alone.
func (l *Late[Specified]) Written() (any, bool) {
	if l.written == nil {
		return nil, false
	}

	return l.written(), true
}

// Variables are the variables of Go it reads.
func (l *Late[Specified]) Variables() []*Variable { return l.variables }

// Variables are the variables of Go the declarations of s name, its keyframes'
// included, read once.
func (s *Sheet) Variables() []*Variable {
	s.named.Do(func() {
		for i := range s.Rules {
			s.nameThose(s.Rules[i].Declarations())
		}
		for i := range s.Keyframes {
			for _, frame := range s.Keyframes[i].Frames() {
				s.nameThose(frame.Declarations())
			}
		}
	})

	return s.variables
}

func (s *Sheet) nameThose(declarations []Declaration) {
	for i := range declarations {
		for _, v := range declarations[i].Variables() {
			if !slices.Contains(s.variables, v) {
				s.variables = append(s.variables, v)
			}
		}
	}
}
