//ember:token-free
package css

import "github.com/lantervale/ember/internal/computed"

// InheritedCustoms is what an element's custom properties start from: its
// parent's, the registered ones that don't inherit at their initial
// values and untainted, or, for the root, every registered one's initial
// value. The parent's own are given back as they are, so the elements
// under one parent share them; where one is reset, they share the one
// copy made for that parent.
func (g *registry) InheritedCustoms(parent computed.Customs, root bool) computed.Customs {
	if root {
		return g.initials
	}
	if kept, ok := g.copies[parent.Identity()]; ok {
		return kept
	}
	var edit computed.Editing
	copied := false
	for _, r := range g.reset {
		have, has := parent.Get(r.name)
		if has == !r.unset && have.Value == r.initial && !have.Tainted {
			continue
		}
		if !copied {
			copied = true
			edit = parent.Edit(0)
		}
		if r.unset {
			edit.Unset(r.name)
		} else {
			edit.Set(r.name, computed.Custom{Value: r.initial})
		}
	}
	if !copied {
		return parent
	}

	return g.keepCopy(parent, edit.Customs())
}

// AdoptCopies takes the copies an earlier registry made, from, where its
// resets are g's: the elements under one parent go on sharing one map
// across a change of the sheets.
func (g *registry) AdoptCopies(from any) {
	earlier, ok := from.(*registry)
	if !ok || !sameResets(g.reset, earlier.reset) {
		return
	}
	g.copies = earlier.copies
}

// sameResets reports whether a and b reset the same properties to the
// same values.
func sameResets(a, b []*registration) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		same := a[i].name == b[i].name && a[i].initial == b[i].initial && a[i].unset == b[i].unset
		if !same {
			return false
		}
	}

	return true
}

// copiesCap is how many parents' copies the registry keeps before it
// starts over.
const copiesCap = 4096

// keepCopy keeps made as what the elements under parent start from.
func (g *registry) keepCopy(parent, made computed.Customs) computed.Customs {
	if g.copies == nil || len(g.copies) >= copiesCap {
		g.copies = map[*computed.Identity]computed.Customs{}
	}
	g.copies[parent.Identity()] = made

	return made
}
