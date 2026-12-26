package values

import "hash/fnv"

// ElementKey is a random()'s sharing key made an element's own: the path that tells
// the element from the others of its document, added to it.
func ElementKey(key string, path string) string {
	return key + "@" + path
}

// RandomBase is the number in [0, 1) the key stands for: its FNV hash,
// mixed (SplitMix64's finalizer) so that keys a character apart, as
// ua-scale-1 and ua-scale-2, are far apart.
func RandomBase(key string) float64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(key))
	z := h.Sum64()
	z ^= z >> 30
	z *= 0xbf58476d1ce4e5b9
	z ^= z >> 27
	z *= 0x94d049bb133111eb
	z ^= z >> 31
	return float64(z>>11) / (1 << 53)
}
