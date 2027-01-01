package fonts

// SameFont reports whether a and b are names of one font: a short one and a long, as Noto's have.
func (idx *Installed) SameFont(a, b string) bool {
	one, other := idx.family(a), idx.family(b)
	if one == nil || other == nil {
		return false
	}
	for _, f := range one.faces {
		for _, g := range other.faces {
			if f.path == g.path && f.offset == g.offset {
				return true
			}
		}
	}

	return false
}
