package css

import "maps"

// A value attr() produces is tainted: a url() built from one would send
// an element's attributes anywhere a sheet names (CSS Values 5, attr()
// security). The taint marks each component a substitution gives, takes
// a var() or if() value as a whole once any part read one, follows a
// custom property as it inherits, animates and transits (style.Computed
// Tainted), and makes a declaration invalid at computed-value time when
// a url is read from a tainted part.

// tainted is v with each of its components marked tainted.
func tainted(v []Component) []Component {
	out := make([]Component, len(v))
	for i, c := range v {
		c.Tainted = true
		out[i] = c
	}
	return out
}

// taintedWhole is v marked tainted throughout when any part of it is.
func taintedWhole(v []Component) []Component {
	if anyTainted(v) {
		return tainted(v)
	}
	return v
}

// anyTainted reports whether a component of v, at any depth, is tainted.
func anyTainted(v []Component) bool {
	for _, c := range v {
		if c.Tainted || anyTainted(c.Args) {
			return true
		}
	}
	return false
}

// urlTainted reports whether a url in v is read from a tainted part:
// a url token or a url() or src() function tainted or holding a taint,
// or a string of image-set() or image() tainted; under marks v as
// inside a tainted component.
func urlTainted(v []Component, under bool) bool {
	for _, c := range v {
		inside := under || c.Tainted
		switch {
		case c.Kind == URL:
			if inside {
				return true
			}
		case c.Kind == Function && (isFn(c, "url") || isFn(c, "src")):
			if inside || anyTainted(c.Args) {
				return true
			}
		case c.Kind == Function && (isFn(c, "image-set") || isFn(c, "image")):
			if stringTainted(c.Args, inside) {
				return true
			}
		}
		if urlTainted(c.Args, inside) {
			return true
		}
	}
	return false
}

// stringTainted reports whether a string among args, a url there, is
// tainted or under a tainted component.
func stringTainted(args []Component, under bool) bool {
	for _, a := range args {
		if a.Kind == String && (under || a.Tainted) {
			return true
		}
	}
	return false
}

// withTaint is set with name marked tainted, or not; nil once empty.
func withTaint(set map[string]bool, name string, on bool) map[string]bool {
	switch {
	case on && set == nil:
		return map[string]bool{name: true}
	case on:
		set[name] = true
	default:
		delete(set, name)
	}
	if len(set) == 0 {
		return nil
	}
	return set
}

// taintOf is a custom property's taint carried into its value v.
func taintOf(v []Component, on bool) []Component {
	if on {
		return tainted(v)
	}
	return v
}

// noteTaint notes that an if() condition read a tainted value, which
// taints what the if() gives.
func (x *ctx) noteTaint(v []Component) {
	if anyTainted(v) {
		x.readTainted = true
	}
}

// inheritedTaint is the taint an element's custom properties start with:
// the parent's, less the registered ones that don't inherit.
func (g *registry) inheritedTaint(parent map[string]bool, root bool) map[string]bool {
	if g == nil || len(parent) == 0 {
		return parent
	}
	if root {
		return nil
	}
	out := parent
	for _, r := range g.reset {
		if !out[r.name] {
			continue
		}
		if len(out) == len(parent) {
			out = maps.Clone(parent)
		}
		delete(out, r.name)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
