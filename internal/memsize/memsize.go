// Package memsize counts the bytes that Go's heap holds for a value, for the figure a cache tells of
// itself (caches.Stats). The room the allocator adds to a struct is left out.
package memsize

import "unsafe"

// Struct is the bytes of what p points to, not of what that points to, 0 for nil.
func Struct[T any](p *T) int {
	if p == nil {
		return 0
	}

	return int(unsafe.Sizeof(*p))
}

// Slice is the bytes of the array under s, with the room past its length.
func Slice[T any](s []T) int {
	var one T

	return cap(s) * int(unsafe.Sizeof(one))
}

// Map is about the bytes of m: Go holds the pairs of a map in groups of eight, and doubles the groups
// before more than seven in eight are taken.
func Map[K comparable, V any](m map[K]V) int {
	if m == nil {
		return 0
	}

	const (
		header   = 48
		group    = 8
		controls = 8
	)
	groups := 1
	for len(m) > group && len(m) > groups*(group-1) {
		groups *= 2
	}

	var key K
	var value V
	pair := int(unsafe.Sizeof(key) + unsafe.Sizeof(value))

	return header + groups*(controls+group*pair)
}
