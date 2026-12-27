package cascade

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
)

// A declaration written with var() is settled for each element it applies to: on a
// page of design tokens, nearly every declaration, for every element restyled. What
// it settles to depends on the element's custom properties alone when nothing else
// was asked (lateAsks), and those are one map for the elements alike (varsCache), so
// it is kept by declaration and map, beside the maps, and shared by every element
// holding that map.
type subCache struct {
	entries map[subKey]LateEntry
	hits    int
}

type subKey struct {
	decl    *rules.Declaration
	customs *computed.Identity
}

// LateEntry is a late value settled on an element: the specified value, or
// the keyword of the cascade, or neither where it was invalid; and Reads
// the custom properties settling it asked for.
type LateEntry struct {
	Specified any
	Keyword   rules.Keyword
	Ok        bool
	Reads     []string
}

// subCap is how many entries the cache holds before it starts over.
const subCap = 8192

// find is the late value settled under key, false where none is.
func (c *subCache) find(key subKey) (LateEntry, bool) {
	settled, kept := c.entries[key]
	if kept {
		c.hits++
	}

	return settled, kept
}

// store keeps settled, a late value settled, under key.
func (c *subCache) store(key subKey, settled LateEntry) {
	if c.entries == nil {
		c.entries = map[subKey]LateEntry{}
	}
	if len(c.entries) >= subCap {
		clear(c.entries)
	}
	c.entries[key] = settled
}

func (c *subCache) clear() {
	clear(c.entries)
}

// subKeyOf is the key of what d's late value settles to on the element; keyed is
// false with the cache off.
func (x *ctx) subKeyOf(d *rules.Declaration) (subKey, bool) {
	if x.varsCache == nil || varsCacheOff {
		return subKey{}, false
	}
	key := subKey{decl: d, customs: x.c.Customs.Identity()}

	return key, true
}

// settled is d's late value settled on the element by settle, and whether it is
// kept for the elements whose custom properties are the same map, as the
// substituted values are (subCache). It is the element's own when the cache is
// off, or when an answer was not the custom properties' (lateAsks.unshared).
func (x *ctx) settled(
	settle func(x *ctx, late any) (any, rules.Keyword, bool),
	d *rules.Declaration,
	late any,
) (LateEntry, bool) {
	key, keyed := x.subKeyOf(d)
	if keyed {
		if kept, found := x.varsCache.subs.find(key); found {
			x.reads = append(x.reads, kept.Reads...)
			return kept, true
		}
	}

	x.late = lateAsks{}
	from := len(x.reads)
	specified, keyword, ok := settle(x, late)
	if len(d.Variables()) > 0 && refusesValue(d.Name(), specified) {
		ok = false
	}
	shared := keyed && !x.late.unshared
	x.late = lateAsks{}

	var reads []string
	if len(x.reads) > from {
		reads = slices.Clone(x.reads[from:])
	}
	settled := LateEntry{Specified: specified, Keyword: keyword, Ok: ok, Reads: reads}
	if shared {
		x.varsCache.subs.store(key, settled)
	}

	return settled, shared
}
