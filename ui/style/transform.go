package style

import (
	"slices"

	"github.com/lantervale/ember/internal/values"
)

// TransformFunction is one change to where an element is drawn: RotateZ.
type TransformFunction = values.TransformOp

// RotateZ turns an element in its own plane, round its transform origin: rotate() in
// CSS.
func RotateZ(angle Angle) TransformFunction {
	return TransformFunction{
		Name: values.TransformRotate,
		Args: []values.Dim{angle},
		Raw:  []float32{float32(angle.Value())},
	}
}

// TransformValue is what Transform is given: one function, several, each applied in
// the space the ones before it left, a keyword of the cascade, or a late value.
type TransformValue interface {
	TransformFunction | []TransformFunction | Keyword | *Late[[]TransformFunction]
}

// Transform is how an element is drawn away from its place in the layout, which keeps
// its room. An empty list leaves it there.
func Transform[V TransformValue](value V) Declaration {
	functions := any(value)
	switch given := functions.(type) {
	case TransformFunction:
		functions = []TransformFunction{given}
	case []TransformFunction:
		functions = transformList(given)
	}

	return declare[[]TransformFunction]("transform", functions)
}

// transformList is a copy of functions, nil for an empty list, which is none.
func transformList(functions []TransformFunction) []TransformFunction {
	if len(functions) == 0 {
		return nil
	}

	return slices.Clone(functions)
}
