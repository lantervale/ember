package css

// A declaration written with var() is substituted for each element it
// applies to, then expanded when it is a shorthand: on a page of design
// tokens, nearly every declaration, for every element restyled. Its
// result depends on the element's custom properties alone when the
// substitution read nothing else, and those are one map for the
// elements alike (varsCache), so the result is kept by declaration and
// map, beside the maps, and shared by every element holding that map.
type subCache struct {
	entries map[subKey]*subEntry
	hits    int
}

type subKey struct {
	decl        *Declaration
	vars, taint uintptr
}

// subEntry is a substituted value, and its expansion by longhand once a
// shorthand's was asked.
type subEntry struct {
	value    []Component
	ok       bool
	long     map[string][]Component
	expanded bool
}

// subCap is how many entries the cache holds before it starts over.
const subCap = 8192

func (c *subCache) find(key subKey) *subEntry {
	e := c.entries[key]
	if e != nil {
		c.hits++
	}
	return e
}

func (c *subCache) store(key subKey, e *subEntry) {
	if c.entries == nil {
		c.entries = map[subKey]*subEntry{}
	}
	if len(c.entries) >= subCap {
		clear(c.entries)
	}
	c.entries[key] = e
}

func (c *subCache) clear() {
	clear(c.entries)
}

// subKeyOf is the key of d's substituted value on the element, keyed
// false when the value is the element's own whatever its custom
// properties: inside a custom function's call, or with the cache off.
func (x *ctx) subKeyOf(d *Declaration) (subKey, bool) {
	if x.varsCache == nil || varsCacheOff || len(x.frames) > 0 {
		return subKey{}, false
	}
	key := subKey{decl: d, vars: mapIdentity(x.c.Vars), taint: mapIdentity(x.c.Tainted)}

	return key, true
}

// substituted is d's value with its var() substituted (substituteKeyed),
// and the entry sharing it with the elements whose custom properties are
// the same map; nil when the substitution read the element itself or
// something else than its custom properties, or d has no var().
func (x *ctx) substituted(d *Declaration) ([]Component, bool, *subEntry) {
	if !hasVar(sourceOf(d).value) {
		v, ok := x.substituteKeyed(d)
		return v, ok, nil
	}
	key, keyed := x.subKeyOf(d)
	if keyed {
		if e := x.varsCache.subs.find(key); e != nil {
			return e.value, e.ok, e
		}
	}
	perNodeBefore := x.perNode
	x.beyondVars = false
	v, ok := x.substituteKeyed(d)
	elementsOwn := x.beyondVars || x.perNode && !perNodeBefore || hasRandom(v) || readsElement(v)
	x.beyondVars = false
	if !keyed || elementsOwn {
		return v, ok, nil
	}
	e := &subEntry{value: v, ok: ok}
	x.varsCache.subs.store(key, e)

	return v, ok, e
}

// expandedOf is shorthand d's value by longhand once its var() are
// substituted, nil when the value is invalid; shared as its substituted
// value is, else kept for the element (expanded).
func (x *ctx) expandedOf(d *Declaration) map[string][]Component {
	if long, done := x.expanded[d]; done {
		return long
	}
	sub, subOK, e := x.substituted(d)
	if e != nil && e.expanded {
		return e.long
	}
	var long map[string][]Component
	if subOK && !urlTainted(sub, false) {
		long, _ = expand(d.Name(), items(x.elementMath(sub, d.Name())))
	}
	if e != nil {
		e.long, e.expanded = long, true
		return long
	}
	if x.expanded == nil {
		x.expanded = map[*Declaration]map[string][]Component{}
	}
	x.expanded[d] = long

	return long
}
