//ember:token-free
package css

import (
	"encoding/binary"
	"hash/maphash"
	"reflect"
	"unsafe"
)

// varsCache shares the custom property maps of the elements that set the
// same custom properties under the same inherited ones (decision 0285,
// step 5): an element setting one copies its parent's map, two hundred
// entries on a page of design tokens, and a page has many such elements
// alike. The key is the inherited map itself (its identity: the parent's,
// or the registry's copy of it), the inherited taint and the custom
// declarations; an element whose values read the element itself (attr(),
// sibling-index(), an element's random()) or a registered property, whose
// units are the element's, shares nothing. The cache lives beside the
// style cache in Transitions and empties with it.
type varsCache struct {
	entries map[varsKey][]*varsEntry
	count   int
	hits    int
	seed    maphash.Seed
	// subs shares the substituted values by declaration and map
	// (subcache.go).
	subs subCache
}

type varsKey struct {
	inherited, taint uintptr
	hash             uint64
}

type varsEntry struct {
	decls []*Declaration
	vars  map[string]string
	taint map[string]bool
}

// varsCap is how many entries the cache holds before it starts over.
const varsCap = 4096

// varsCacheOff turns the cache off, for the tests comparing with it and without.
//
//nolint:gochecknoglobals // swapped by tests
var varsCacheOff = false

func mapIdentity[V any](m map[string]V) uintptr {
	return reflect.ValueOf(m).Pointer()
}

func (c *varsCache) keyOf(inherited map[string]string, taint map[string]bool, decls []*Declaration) varsKey {
	if c.entries == nil {
		c.entries = map[varsKey][]*varsEntry{}
		c.seed = maphash.MakeSeed()
	}
	var h maphash.Hash
	h.SetSeed(c.seed)
	var b [8]byte
	for _, d := range decls {
		binary.LittleEndian.PutUint64(b[:], uint64(uintptr(unsafe.Pointer(d))))
		_, _ = h.Write(b[:])
	}

	return varsKey{inherited: mapIdentity(inherited), taint: mapIdentity(taint), hash: h.Sum64()}
}

// find is the entry of key made for decls, nil without one.
func (c *varsCache) find(key varsKey, decls []*Declaration) *varsEntry {
	for _, e := range c.entries[key] {
		if sameDecls(e.decls, decls) {
			c.hits++
			return e
		}
	}
	return nil
}

func sameDecls(a, b []*Declaration) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// store keeps vars and taint as what decls give under key's inherited
// ones.
func (c *varsCache) store(key varsKey, decls []*Declaration, vars map[string]string, taint map[string]bool) {
	if c.count >= varsCap {
		c.clear()
	}
	e := &varsEntry{decls: append([]*Declaration(nil), decls...), vars: vars, taint: taint}

	c.entries[key] = append(c.entries[key], e)
	c.count++
}

func (c *varsCache) clear() {
	clear(c.entries)
	c.count = 0
	c.subs.clear()
}

// sharable reports whether the custom properties decls set on the
// element are the same on every element setting them under the same
// inherited ones: none is registered (its units are the element's), and
// the element's animations set none.
func (x *ctx) sharable(decls []*Declaration) bool {
	if x.varsCache == nil || varsCacheOff {
		return false
	}
	for _, d := range decls {
		if x.env.props.get(d.Name()) != nil {
			return false
		}
	}
	for _, o := range x.over {
		if o.custom != "" {
			return false
		}
	}
	return true
}

// sharedVars is the custom property map, and taint, of an element
// setting decls under x's inherited ones, when one was kept.
func (x *ctx) sharedVars(decls []*Declaration) (*varsEntry, bool) {
	if !x.sharable(decls) {
		return nil, false
	}
	x.varsKey, x.varsKeyed = x.varsCache.keyOf(x.inherited, x.c.Tainted, decls), true
	e := x.varsCache.find(x.varsKey, decls)

	return e, e != nil
}

// keepVars keeps the map and taint x worked out for decls, unless a
// value read the element itself (perNode).
func (x *ctx) keepVars(decls []*Declaration, perNodeBefore bool, vars map[string]string, taint map[string]bool) {
	if !x.varsKeyed || x.perNode && !perNodeBefore {
		return
	}
	x.varsCache.store(x.varsKey, decls, vars, taint)
}
