//ember:token-free
package css

import "github.com/lantervale/ember/internal/computed"

// Motion is how the custom property name moves between two of its
// computed values: item by item where both are the same part of its
// registered syntax, of a type that moves, with as many items; flipping
// halfway otherwise. An unregistered one flips (Transitions.customMotion).
func (g *registry) Motion(name string) computed.CustomMove {
	r := g.get(name)

	return func(a, b any, t float32, from, to *computed.Computed) (any, bool) {
		va := r.current(customValueText(a), from)
		vb := r.current(customValueText(b), to)
		if v, ok := r.lerp(va, vb, t); ok {
			return r.kept(v), true
		}
		if t < 0.5 {
			return r.kept(va, a), false
		}

		return r.kept(vb, b), false
	}
}
