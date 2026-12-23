//ember:token-free
package css

import "github.com/lantervale/ember/ui/internal/computed"

// inheritedCustoms is what an element's custom properties start from: its
// parent's, the registered ones that don't inherit at their initial
// values and untainted, or, for the root, every registered one's initial
// value. The parent's own are given back as they are, so the elements
// under one parent share them.
func (g *registry) inheritedCustoms(parent computed.Customs, root bool) computed.Customs {
	if g == nil {
		return parent
	}
	if root {
		return g.initials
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

	return edit.Customs()
}
