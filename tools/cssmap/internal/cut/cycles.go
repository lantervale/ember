package cut

import "slices"

// Cycles are the groups of all that reach each other through next, the
// largest first. A thing in no cycle is in no group.
func Cycles[T comparable](all []T, next func(T) []T) [][]T {
	w := &walk[T]{
		next: next,
		seen: map[T]int{},
		low:  map[T]int{},
		open: map[T]bool{},
	}
	for _, t := range all {
		if w.seen[t] == 0 {
			w.visit(t)
		}
	}

	slices.SortStableFunc(w.groups, func(a, b []T) int { return len(b) - len(a) })

	return w.groups
}

// walk is Tarjan's search for strongly connected components.
type walk[T comparable] struct {
	next func(T) []T
	// seen numbers what was visited, from 1, and low is the first number
	// each reaches.
	seen, low map[T]int
	// open is what is on the stack: visited, its group not known yet.
	open   map[T]bool
	stack  []T
	groups [][]T
}

func (w *walk[T]) visit(t T) {
	number := len(w.seen) + 1
	w.seen[t] = number
	w.low[t] = number
	w.stack = append(w.stack, t)
	w.open[t] = true

	for _, n := range w.next(t) {
		if w.seen[n] == 0 {
			w.visit(n)
			w.low[t] = min(w.low[t], w.low[n])
		} else if w.open[n] {
			w.low[t] = min(w.low[t], w.seen[n])
		}
	}

	if w.low[t] == number {
		w.close(t)
	}
}

// close takes the group that t was the first of off the stack.
func (w *walk[T]) close(t T) {
	at := slices.Index(w.stack, t)
	group := slices.Clone(w.stack[at:])
	w.stack = w.stack[:at]
	for _, g := range group {
		w.open[g] = false
	}

	if len(group) > 1 {
		w.groups = append(w.groups, group)
	}
}
