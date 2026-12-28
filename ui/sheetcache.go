package ui

import (
	"container/list"
	"sync"

	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/internal/rules"
)

// DefaultKeptSheets is how many bytes the parsed sheets kept for every Document take in
// memory, at most, until KeepParsedSheets says otherwise: the sheets of a few large sites.
const DefaultKeptSheets = 64 << 20

// parsedSheets are the stylesheets read lately, by their text and how
// they were read, shared by every Document: a sheet a page brings again,
// on another page of its site or the same page loaded again, is not
// parsed twice. A parsed sheet is read-only (its index is built once),
// so Documents share one.
var parsedSheets = sharedSheetCache() //nolint:gochecknoglobals // shared by every Document, see above

// sharedSheetCache is the parsed sheets every Document shares, listed in caches.Shared.
func sharedSheetCache() *sheetCache {
	c := newSheetCache(DefaultKeptSheets)
	caches.Shared.Add(c)

	return c
}

// KeepParsedSheets sets how many bytes the parsed sheets kept for every Document may take,
// DefaultKeptSheets until it is called: memory against the time a sheet seen before takes to
// parse again. A sheet takes many times its text (rules.Sheet.Weight). 0 keeps none, and the
// sheets kept beyond a smaller limit leave at once, the least recently read first.
func KeepParsedSheets(limit int) {
	parsedSheets.setLimit(limit)
}

// KeptSheets is the limit KeepParsedSheets set, and about how many bytes the kept sheets
// take now.
func KeptSheets() (int, int) {
	_, held := parsedSheets.size()

	return parsedSheets.limitNow(), held
}

// sheetKey tells a parsed sheet from another: the text, the address
// its url() resolve from, and whether a browser read it.
type sheetKey struct {
	text, from string
	browser    bool
}

// parsedSheet is one sheet kept, with the warnings its reading gave,
// told to each Document that takes it.
type parsedSheet struct {
	key   sheetKey
	sheet *rules.Sheet
	warns []rules.Warning
	// weight is about how many bytes the sheet takes, worked out once.
	weight int
}

// sheetCache keeps parsed sheets up to limit bytes of memory, the least
// recently read leaving first.
type sheetCache struct {
	mu      sync.Mutex
	limit   int
	held    int
	entries map[sheetKey]*list.Element
	order   *list.List
	// hits and misses count the sheets asked for that were held and were not, drops
	// those that left over the limit.
	hits, misses, drops uint64
}

func newSheetCache(limit int) *sheetCache {
	return &sheetCache{limit: limit, entries: map[sheetKey]*list.Element{}, order: list.New()}
}

// read is the sheet of key, parsed by parse when the cache holds it not;
// a sheet larger than the whole cache is parsed and not kept.
func (c *sheetCache) read(key sheetKey, parse func() (*rules.Sheet, []rules.Warning)) (*rules.Sheet, []rules.Warning) {
	if sheet, warns, ok := c.get(key); ok {
		return sheet, warns
	}
	sheet, warns := parse()
	c.put(key, sheet, warns)

	return sheet, warns
}

// get is the sheet kept for key, now the most recently read.
func (c *sheetCache) get(key sheetKey) (*rules.Sheet, []rules.Warning, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	if !ok {
		c.misses++
		return nil, nil, false
	}
	c.hits++
	c.order.MoveToFront(e)
	kept, _ := e.Value.(*parsedSheet)

	return kept.sheet, kept.warns, true
}

// put keeps sheet for key, the least recently read leaving while those
// held are over the limit; a key kept meanwhile keeps its own.
func (c *sheetCache) put(key sheetKey, sheet *rules.Sheet, warns []rules.Warning) {
	kept := &parsedSheet{
		key:    key,
		sheet:  sheet,
		warns:  warns,
		weight: sheet.Weight(),
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.entries[key]; ok || kept.weight > c.limit {
		return
	}
	c.entries[key] = c.order.PushFront(kept)
	c.held += kept.weight
	c.evict()
}

// setLimit changes the limit, the sheets beyond it leaving.
func (c *sheetCache) setLimit(limit int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.limit = max(limit, 0)
	c.evict()
}

// limitNow is the limit as it stands.
func (c *sheetCache) limitNow() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.limit
}

// evict has the least recently read sheets leave while those held are
// over the limit; the caller holds the lock.
func (c *sheetCache) evict() {
	for c.held > c.limit {
		last := c.order.Back()
		kept, _ := last.Value.(*parsedSheet)
		c.order.Remove(last)
		delete(c.entries, kept.key)
		c.held -= kept.weight
		c.drops++
	}
}

// Stats is what the cache holds and did (caches.Cache): the limit is bytes of memory.
func (c *sheetCache) Stats() caches.Stats {
	c.mu.Lock()
	defer c.mu.Unlock()

	return caches.Stats{Name: "parsed sheets", Entries: len(c.entries), Bytes: c.held, Limit: c.limit, LimitBytes: true,
		Hits: c.hits, Misses: c.misses, Drops: c.drops}
}

// Empty drops every sheet kept and starts the counts over: a sheet brought again is
// parsed again, to the same rules.
func (c *sheetCache) Empty() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries, c.order, c.held = map[sheetKey]*list.Element{}, list.New(), 0
	c.hits, c.misses, c.drops = 0, 0, 0
}

// size is how many sheets the cache holds, and about how many bytes they take.
func (c *sheetCache) size() (int, int) {
	c.mu.Lock()
	defer c.mu.Unlock()

	return len(c.entries), c.held
}
