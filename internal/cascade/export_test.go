package cascade

// What the benchmarks of cascade_test need of the engine, and no program: they read
// sheets as text, so they cannot be in the package.

// Stale has the next Compute restyle the whole tree, as a change of the medium that
// crosses a rule's boundary does.
func (t *Transitions) Stale() { t.stale = true }

// SubstitutedValues is how many late values the last Compute kept, and how many times
// one was found again.
func (t *Transitions) SubstitutedValues() (int, int) {
	return len(t.vars.subs.entries), t.vars.subs.hits
}

// SetCacheOff turns the style cache off or on.
func SetCacheOff(off bool) { cacheOff = off }
