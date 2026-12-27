package dom

// NameHash is a 32-bit hash of a name of the kind given, 'i' for an id,
// 'c' for a class, 'a' for an attribute's name, 't' for a type: what the
// cascade files its selectors by and tells the ancestors of an element
// apart by. Two names may share a hash: whoever reads one compares the
// names after it, a shared hash costing a comparison for nothing, never
// a match. FNV-1a, the kind first.
func NameHash(kind byte, name string) uint32 {
	h := uint32(2166136261)
	h ^= uint32(kind)
	h *= 16777619
	for i := range len(name) {
		h ^= uint32(name[i])
		h *= 16777619
	}

	return h
}

// ClassHashesOf is NameHash of each class.
func ClassHashesOf(classes []string) []uint32 {
	if len(classes) == 0 {
		return nil
	}
	hashes := make([]uint32, len(classes))
	for i, c := range classes {
		hashes[i] = NameHash('c', c)
	}

	return hashes
}
