package rules

import (
	"slices"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/selectors"
)

// Scope is an @scope rule: its rules apply to the elements under a root its
// start matches, the root included, down to those its end matches, which it
// leaves out.
type Scope struct {
	written string
	start   []selectors.Selector
	end     []selectors.Selector
	parent  *Scope
}

// ScopeParts are what a Scope is made of.
type ScopeParts struct {
	// Written is the rule's prelude as its author wrote it.
	Written string
	// Start is nil for a scope of no start: it is rooted at the root element,
	// as a sheet of no element's is in Chrome, or at the roots of Parent.
	Start []selectors.Selector
	End   []selectors.Selector
	// Parent is the scope it stands in, nil for none.
	Parent *Scope
}

// NewScope is the scope of p.
func NewScope(p ScopeParts) *Scope {
	return &Scope{
		written: p.Written,
		start:   p.Start,
		end:     p.End,
		parent:  p.Parent,
	}
}

// Written is the rule's prelude as its author wrote it.
func (s *Scope) Written() string { return s.written }

// Parent is the scope s stands in, nil for none.
func (s *Scope) Parent() *Scope { return s.parent }

// ScopeChain is s and the scopes it stands in, the outermost first; none for
// a nil s.
func ScopeChain(s *Scope) []*Scope {
	if s == nil {
		return nil
	}

	return append(ScopeChain(s.parent), s)
}

// ScopeSelectors are those of s's start, then of its end.
func ScopeSelectors(s *Scope) []selectors.Selector {
	return slices.Concat(s.start, s.end)
}

// MatchesInScope reports whether e matches sel, a selector of a rule in s, and
// how many generations e is under the root it matches through: the nearest it
// can.
func MatchesInScope(s *Scope, sel selectors.Selector, e *dom.Node) (int, bool) {
	for _, r := range s.roots(e) {
		if !s.limited(e, r.node) && sel.MatchesIn(e, r.node) {
			return r.near, true
		}
	}

	return 0, false
}

// scopeRoot is a root of a scope, near generations above the element its roots
// were found from.
type scopeRoot struct {
	node *dom.Node
	near int
}

// roots are the roots of s among e and its ancestors, the nearest first. Each
// scope it stands in finds its own roots once, so nested scopes cost the
// product of their depth and e's, never a power of it.
func (s *Scope) roots(e *dom.Node) []scopeRoot {
	var outer []scopeRoot
	if s.parent != nil {
		outer = s.parent.roots(e)
		if len(outer) == 0 {
			return nil
		}
	}

	var found []scopeRoot
	near := 0
	for a := e; a != nil; a = dom.ParentOf(a) {
		if s.rootedAt(a, near, outer) {
			found = append(found, scopeRoot{node: a, near: near})
		}
		near++
	}

	return found
}

// rootedAt reports whether a, near generations up, is a root of s, whose
// parent's roots are outer.
func (s *Scope) rootedAt(a *dom.Node, near int, outer []scopeRoot) bool {
	if s.parent == nil {
		return s.startsAt(a, nil)
	}

	for _, r := range outer {
		if r.near >= near && !s.parent.limited(a, r.node) && s.startsAt(a, r.node) {
			return true
		}
	}

	return false
}

// startsAt reports whether a is a root of s in the scope of root, its parent's
// root, nil for s outermost.
func (s *Scope) startsAt(a, root *dom.Node) bool {
	if s.start == nil {
		return a == root || root == nil && dom.ParentOf(a) == nil
	}

	return matchesOne(s.start, a, root)
}

// limited reports whether e, under root, is out of its scope: e or an element
// between them, root included, matches s's end.
func (s *Scope) limited(e, root *dom.Node) bool {
	if len(s.end) == 0 {
		return false
	}

	for a := e; a != nil; a = dom.ParentOf(a) {
		if matchesOne(s.end, a, root) {
			return true
		}
		if a == root {
			return false
		}
	}

	return false
}

func matchesOne(sels []selectors.Selector, e, root *dom.Node) bool {
	for _, sel := range sels {
		if sel.MatchesIn(e, root) {
			return true
		}
	}

	return false
}
