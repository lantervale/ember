package computed

import "reflect"

// Settled is the value of a custom property that has a type, a variable declared
// in Go, as the element that set it settled it. An element's Customs hold a pointer
// to it: a value may hold a slice, which == panics on.
type Settled struct {
	Value any
}

// SameCustom reports whether a and b, values of a custom property, are the same.
func SameCustom(a, b any) bool {
	first, typed := a.(*Settled)
	if !typed {
		return a == b
	}

	second, typed := b.(*Settled)
	if !typed || first == second {
		return typed
	}

	return reflect.DeepEqual(first.Value, second.Value)
}
