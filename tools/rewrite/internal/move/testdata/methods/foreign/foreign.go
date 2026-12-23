//go:build cgo

// Package foreign has constants only a C compiler knows.
package foreign

// enum { FIRST = 1, SECOND = 2 };
import "C"

const (
	First  = uint32(C.FIRST)
	Second = uint32(C.SECOND)
)
