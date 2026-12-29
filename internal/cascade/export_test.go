package cascade

import "github.com/lantervale/ember/internal/dom"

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

// SetMapSharingOff turns the sharing of the custom property maps off or on.
func SetMapSharingOff(off bool) { varsCacheOff = off }

// KeyframesAgain works the keyframes of n's animations out again, as a restyle of n
// does.
func (t *Transitions) KeyframesAgain(n *dom.Node) {
	t.matchAnimations(n, t.anims[n], false)
}

// MapsKept is how many custom property maps are kept for the elements alike.
func (t *Transitions) MapsKept() int { return t.vars.count }

// Rounds is how many times the last Compute restyled what the animations set.
func (t *Transitions) Rounds() int { return t.rounds }

// SetMatchedAgain has each control that lost its look matched a second time, or not.
func SetMatchedAgain(again bool) { matchedAgain = again }

// Matches is how many times an element was matched against the sheets.
func (t *Transitions) Matches() int { return t.m.matches }
