package selectors

import "slices"

// DropHas leaves the selectors holding a :has() out of the :is() and :where()
// of s, a selector a :has() is given, and reports whether none stands elsewhere
// in it: a :has() inside another is refused, as in Chrome.
func DropHas(s Selector) bool {
	for i := range s.compounds {
		for j := range s.compounds[i].pseudos {
			if !s.compounds[i].pseudos[j].dropHas() {
				return false
			}
		}
	}

	return true
}

func (p *PseudoClass) dropHas() bool {
	holdsHas := func(s Selector) bool { return !DropHas(s) }

	switch p.kind { //nolint:exhaustive // the others hold no selector
	case KindHas:
		return false
	case KindIs, KindWhere:
		p.sels = slices.DeleteFunc(p.sels, holdsHas)
	case KindNot, KindNthChild, KindNthLastChild:
		return !slices.ContainsFunc(p.sels, holdsHas)
	}

	return true
}
