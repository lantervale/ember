package cascade

import (
	"encoding/binary"
	"hash/maphash"
	"slices"
	"unsafe"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/selectors"
)

// styleCache answers an element matched by the same declarations as an
// earlier one, under the same parent, with that one's style (decision
// 0285): with the parent's style and the element's tag, the cascaded
// declarations decide everything a cacheable element's style is made of.
// An element whose style reads something else of its own (a lang,
// attr(), container or viewport units, a running animation or
// transition, the viewport's scrollbars, a scrollbar rule
// matching it…) is never cached (cacheable, perNode); a style attribute or presentational attributes count as
// declarations once parsed once per text (inlineOf, hintsOf), which
// keeps their pointers stable. The cache lives in
// Transitions, empties with its sheets, media and fonts (open) and with the
// root's font (deepUnder), and lets go of the entries a restyle did not use once it holds too many (sweep).
type styleCache struct {
	entries map[cacheKey][]*cacheEntry
	count   int
	// gen is the restyle under way, which the entries it stored or
	// answered carry.
	gen  int
	hits int
	seed maphash.Seed
	// sheets are the ones the entries were computed under.
	sheets []*rules.Sheet
}

// cacheKey is the parent's style, the element's tag and a hash of the
// cascaded declarations; the entries under one key hold the declarations
// themselves, compared on a hit.
type cacheKey struct {
	parent *computed.Computed
	tag    dom.Tag
	// unusual tells apart the elements known by name alone, of one tag, that
	// display: contents hides (showsMoreThanContents).
	unusual bool
	hash    uint64
}

type cacheEntry struct {
	set       []setDecl
	custom    []*rules.Declaration
	selection []*rules.Declaration
	flow      properties.Flow
	style     *computed.Computed
	gen       int
}

// setDecl is a declaration of the cascade, by the longhand it sets.
type setDecl struct {
	index int32
	decl  *rules.Declaration
}

// cacheCap is how many entries the cache holds before a restyle's end
// lets go of those it did not use.
const cacheCap = 8192

// cacheOff turns the cache off, for the tests comparing with it and without.
//
//nolint:gochecknoglobals // swapped by tests
var cacheOff = false

func (c *styleCache) keyOf(parent *computed.Computed, tag dom.Tag, casc cascaded) cacheKey {
	if c.entries == nil {
		c.entries = map[cacheKey][]*cacheEntry{}
		c.seed = maphash.MakeSeed()
	}
	var h maphash.Hash
	h.SetSeed(c.seed)
	for i, d := range casc.longhands {
		if d != nil {
			writeWord(&h, uint64(i))
			writeWord(&h, uint64(uintptr(unsafe.Pointer(d))))
		}
	}
	for _, d := range casc.custom {
		writeWord(&h, uint64(uintptr(unsafe.Pointer(d))))
	}
	for _, d := range casc.selection {
		writeWord(&h, uint64(uintptr(unsafe.Pointer(d))))
	}
	writeWord(&h, uint64(casc.flow.Mode)<<1|boolWord(casc.flow.RTL))

	return cacheKey{parent: parent, tag: tag, hash: h.Sum64()}
}

// pseudoKeyOf is the key of the pseudo-element name of an element of
// tag whose style is parent: its cascaded declarations, under the
// element's style, decide it as an element's decide its own.
func (c *styleCache) pseudoKeyOf(parent *computed.Computed, tag dom.Tag, name string, casc cascaded) cacheKey {
	key := c.keyOf(parent, tag, casc)
	key.hash ^= maphash.String(c.seed, name)

	return key
}

func writeWord(h *maphash.Hash, w uint64) {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], w)
	_, _ = h.Write(b[:])
}

func boolWord(b bool) uint64 {
	if b {
		return 1
	}
	return 0
}

// find is the entry of key holding casc's declarations, nil without one.
func (c *styleCache) find(key cacheKey, casc cascaded) *cacheEntry {
	for _, e := range c.entries[key] {
		if e.holds(casc) {
			c.hits++
			e.gen = c.gen
			return e
		}
	}
	return nil
}

// holds reports whether e was stored for casc's declarations.
func (e *cacheEntry) holds(casc cascaded) bool {
	if e.flow != casc.flow || !sameDecls(e.custom, casc.custom) || !sameDecls(e.selection, casc.selection) {
		return false
	}
	at := 0
	for i, d := range casc.longhands {
		if d == nil {
			continue
		}
		if at == len(e.set) || e.set[at].index != int32(i) || e.set[at].decl != d {
			return false
		}
		at++
	}
	return at == len(e.set)
}

// store keeps s as the style of casc's declarations under key, and is
// its entry.
func (c *styleCache) store(key cacheKey, casc cascaded, s *computed.Computed) *cacheEntry {
	count := 0
	for _, d := range casc.longhands {
		if d != nil {
			count++
		}
	}
	set := make([]setDecl, 0, count)
	for i, d := range casc.longhands {
		if d != nil {
			set = append(set, setDecl{index: int32(i), decl: d})
		}
	}
	e := &cacheEntry{set: set, flow: casc.flow, style: s, gen: c.gen}
	if len(casc.custom) > 0 {
		e.custom = append([]*rules.Declaration(nil), casc.custom...)
	}
	if len(casc.selection) > 0 {
		e.selection = slices.Clone(casc.selection)
	}

	c.entries[key] = append(c.entries[key], e)
	c.count++

	return e
}

// open opens a restyle under the sheets: the entries it uses carry its
// number. Those of other sheets go, and every one when the restyle is of
// the whole tree (stale): the sheets' registered properties, the media
// or the fonts the styles were computed under changed.
func (c *styleCache) open(sheets []*rules.Sheet, stale bool) bool {
	emptied := stale || !slices.Equal(c.sheets, sheets)
	if emptied {
		c.clear()
		c.sheets = slices.Clone(sheets)
	}
	c.gen++

	return emptied
}

// sweep ends a restyle: over its cap, the cache lets go of the entries
// the restyle did not use, and of every one when those alone are over it.
func (c *styleCache) sweep() {
	if c.count <= cacheCap {
		return
	}
	for key, list := range c.entries {
		kept := list[:0]
		for _, e := range list {
			if e.gen == c.gen {
				kept = append(kept, e)
			}
		}
		c.count -= len(list) - len(kept)
		if len(kept) == 0 {
			delete(c.entries, key)
			continue
		}
		c.entries[key] = kept
	}
	if c.count > cacheCap {
		c.clear()
	}
}

// clear empties the cache: its entries were computed under other sheets,
// media or fonts.
func (c *styleCache) clear() {
	clear(c.entries)
	c.count = 0
}

// cacheable reports whether n's style, once computed, is decided by its
// cascaded declarations, its tag and its parent's style alone: what
// compute reads off the element itself besides keeps it out.
func (r *restyler) cacheable(x *ctx, n *dom.Node, inline []rules.Declaration) bool {
	if r.cache == nil || cacheOff || x.root || x.toViewport || x.over != nil || x.transits || x.afterParent != nil {
		return false
	}
	if r.inlines == nil && (len(inline) > 0 || len(r.m.hints) > 0) {
		return false
	}
	if _, has := n.Attr("lang"); has {
		return false
	}
	if _, has := n.Attr("placeholder"); has {
		return false
	}
	if tag := n.Tag(); tag == dom.Progress || tag == dom.Meter || tag == dom.Input {
		return false
	}
	if closedSlot(n) || overlayOf(n) != "" || hasClass(n, "truncate-start") {
		return false
	}
	return !r.pseudoRuleMatches(n, selectors.Scrollbar)
}

// selectionRules is what the rules of n's ::selection declare, the least important
// first: part of what decides its style. The list lives until the next call.
func (r *restyler) selectionRules(n *dom.Node) []*rules.Declaration {
	if !r.may(n, "selection") {
		return nil
	}

	r.selecting = r.selecting[:0]
	for _, a := range r.pm.matchedFor(n, r.sheets, nil, "selection") {
		r.selecting = append(r.selecting, a.Decl)
	}

	return r.selecting
}

// pseudoRuleMatches reports whether a rule of the pseudo-element name
// matches n: its declarations are no part of the cache key, so such an
// element computes its own style. The buckets' maybe (may) is not
// enough: one rule with a universal subject, `.code ::selection`, would
// keep a whole page out.
func (r *restyler) pseudoRuleMatches(n *dom.Node, name string) bool {
	if !r.may(n, name) {
		return false
	}
	return len(r.pm.matchedFor(n, r.sheets, nil, name)) > 0
}

func hasClass(n *dom.Node, class string) bool {
	for _, c := range n.Classes() {
		if c == class {
			return true
		}
	}
	return false
}

// cached is the style the cache holds for n, cascaded to casc, once the
// element's transitions, if any, take it as the element's next style
// without starting one; those that start are x.pending, for cascaded to
// apply in place of asking again.
func (r *restyler) cached(x *ctx, n *dom.Node, casc cascaded, inline []rules.Declaration) (*computed.Computed, bool) {
	if !r.cacheable(x, n, inline) {
		return nil, false
	}
	x.cacheable = true
	x.key = r.cache.keyOf(x.parent, n.Tag(), casc)
	x.key.unusual = n.Tag() == dom.Unknown && showsMoreThanContents(n)
	e := r.cache.find(x.key, casc)
	if e == nil {
		return nil, false
	}
	if x.transitioning(casc) {
		if over := x.transit(n, e.style); len(over) > 0 {
			x.pending = over
			return nil, false
		}
	}
	r.inCache, r.stored = true, nil

	return e.style, true
}

// cachedPseudo is the style the cache holds for the pseudo-element name
// of n, cascaded to casc, as cached is for an element: the element's
// style is its parent, and a running animation or transition of the
// pseudo-element keeps it out.
func (r *restyler) cachedPseudo(x *ctx, n *dom.Node, casc cascaded, name string) (*computed.Computed, bool) {
	if r.cache == nil || cacheOff || x.over != nil || x.transits || x.afterParent != nil {
		return nil, false
	}
	x.cacheable = true
	x.key = r.cache.pseudoKeyOf(x.parent, n.Tag(), name, casc)
	e := r.cache.find(x.key, casc)
	if e == nil {
		return nil, false
	}
	if x.transitioning(casc) {
		if over := x.transit(x.moving, e.style); len(over) > 0 {
			x.pending = over
			return nil, false
		}
	}
	r.inCache, r.stored = true, nil

	return e.style, true
}

// remember stores c, n's computed style, when the cache may answer the
// next element like it with it: held by the cache, the style is no spare
// (restyle), unless the element keeps its old one, equal, which then
// takes the style's place in the entry.
func (r *restyler) remember(x *ctx, casc cascaded, c *computed.Computed) {
	if !x.cacheable || x.perNode || x.pending != nil || c.Resizable() {
		return
	}
	r.stored = r.cache.store(x.key, casc, c)
	r.inCache = true
}
