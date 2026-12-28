package layout

import "math"

// cache is Taffy's per-node layout cache: one final layout, and nine measured sizes at most,
// reused second-chance style.
const (
	cacheSize = 9
	// firstMeasures is the room made for a node's measured sizes with the first of them: a
	// block is measured never or once, a flex item two or three times, a table's cell more.
	firstMeasures = 3
)

const (
	infinityBits    = uint32(0x7f800000)
	negInfinityBits = uint32(0xff800000)
	signBit1        = uint64(1) << 63
	signBit2        = uint64(1) << 31
	bothSignBits    = signBit1 | signBit2
	nonSignBits     = ^bothSignBits
	xAxisValueMask  = uint64(math.MaxUint32) << 32
)

func optionKey(v float32) uint32 {
	if some(v) {
		return math.Float32bits(v)
	}
	return infinityBits
}

func spaceKey(s space) uint32 {
	switch s.kind {
	case minContent:
		return negInfinityBits
	case maxContent:
		return infinityBits
	case definite:
	}
	return math.Float32bits(-s.v)
}

func mixedKey(known float32, s space) uint32 {
	if some(known) {
		return math.Float32bits(known)
	}
	return spaceKey(s)
}

type cacheKey struct {
	knownAvail      uint64
	parent          uint64
	knownIsDefinite bools
	mode            cacheMode
	clamp           clampIn
}

func keyOf(in input) cacheKey {
	var extra uint64
	switch in.axis {
	case axisHorizontal:
		extra = signBit1
	case axisVertical:
		extra = signBit2
	case axisBoth:
		extra = bothSignBits
	}
	parent := uint64(optionKey(in.parent.w))<<32 | uint64(optionKey(in.parent.h))
	return cacheKey{
		knownAvail: uint64(mixedKey(in.known.w, in.avail.w))<<32 | uint64(mixedKey(in.known.h, in.avail.h)),
		parent:     parent&nonSignBits | extra,
		knownIsDefinite: bools{
			w: in.knownIsDefinite.w || !some(in.known.w),
			h: in.knownIsDefinite.h || !some(in.known.h),
		},
		mode:  modeOf(in),
		clamp: in.clamp,
	}
}

func (k cacheKey) parentSize() uint64    { return k.parent & nonSignBits }
func (k cacheKey) requestedBits() uint64 { return k.parent & bothSignBits }

func (k cacheKey) sizeValidFor(o cacheKey) bool {
	a := k.requestedBits()
	return a == bothSignBits || a == o.requestedBits()
}

type cacheMode uint8

func modeOf(in input) cacheMode {
	var m cacheMode
	if in.sizing == inherentSize {
		m |= 1
	}
	if in.collapsible[0] {
		m |= 2
	}
	if in.collapsible[1] {
		m |= 4
	}
	if in.trimEnd {
		m |= 8
	}
	return m
}

type cacheEntry struct {
	key  cacheKey
	size size
	// seen is the floats the size was measured among, nil for none, from reach below
	// the block's top (reachOf).
	seen  *floatsSeen
	reach float32
	// moved is how far the layout moved its context's place (output.moved): a size
	// from the cache moves it as far.
	moved float32
}

// floatsView is the floats a block's layout can see from its place in its formatting
// context as it enters it, none when among is unset: at gives those its content
// reaches, from reach below its top. The context is copied, since the layout moves it.
type floatsView struct {
	ctx   blockContext
	among bool
}

func (v floatsView) at(reach float32) *floatsSeen {
	if !v.among {
		return nil
	}

	return v.ctx.seenFrom(reach)
}

// reachOf is how far below its top a block's layout out reaches, from where it reads
// its formatting context's floats: above it, negative, when its children's margins
// place one above it, its own margins collapse through its top, or its content
// overflows there.
func reachOf(out output) float32 {
	return min(0, out.reach, out.moved+min(0, out.overflow.rect.t))
}

// cache keeps entries of every sizing and margin-collapsing mode side by side, keyed by
// it, so a flex item measured as content and then laid out as itself keeps both.
type cache struct {
	// final is the last final layout, held in place (no copy of it a store), hasFinal
	// whether one is held.
	final    output
	hasFinal bool
	finalKey cacheKey
	// finalSeen is what final was laid out among of its formatting
	// context's floats, nil for none.
	finalSeen *floatsSeen
	// probe is the last baseline probe's layout, nil for none. A probe that runs again
	// rewrites the node's descendants, so it drops final, which then runs
	// after it and writes them back.
	probe    *probed
	measures []cacheEntry
	recent   uint16
	next     uint8
	empty    bool
}

// probed is a baseline probe's layout. Few nodes are probed.
type probed struct {
	out output
	key cacheKey
}

// get is the layout kept for in among the floats in view: the final layout kept holds
// among the same floats alone, seen from where its content reached.
func (c *cache) get(in input, floats floatsView) (output, bool) {
	key := keyOf(in)
	switch {
	case in.run == performLayout && in.probe:
		if c.probe != nil && c.probe.key == key {
			return c.probe.out, true
		}
	case in.run == performLayout:
		if c.hasFinal && c.finalKey == key && c.finalSeen.same(floats.at(reachOf(c.final))) {
			return c.final, true
		}
	case in.run == computeSize:
		for i := range c.measures {
			e := &c.measures[i]
			if e.key.knownAvail == key.knownAvail && e.key.knownIsDefinite == key.knownIsDefinite && e.key.mode == key.mode &&
				e.key.clamp == key.clamp && e.key.parentSize() == key.parentSize() && e.key.sizeValidFor(key) &&
				e.seen.same(floats.at(e.reach)) {
				c.recent |= 1 << i
				out := sizeOutput(e.size)
				out.moved = e.moved

				return out, true
			}
		}
	}
	return output{}, false
}

// store keeps out as in's layout, among the floats in view that its content reached.
func (c *cache) store(in input, out output, floats floatsView) {
	key := keyOf(in)
	reach := reachOf(out)
	seen := floats.at(reach)
	switch {
	case in.run == performLayout && in.probe:
		c.empty = false
		c.probe = &probed{out: out, key: key}
		c.hasFinal = false
	case in.run == performLayout:
		c.empty = false
		c.final, c.finalKey, c.finalSeen, c.hasFinal = out, key, seen, true
	case in.run == computeSize:
		if out.collapsesThrough || out.topMargin != (marginSet{}) || out.bottomMargin != (marginSet{}) ||
			in.clamp.lines > 0 {
			return
		}
		c.empty = false
		for i := range c.measures {
			if c.measures[i].key == key && c.measures[i].reach == reach && c.measures[i].seen.same(seen) {
				c.measures[i].size = out.size
				c.measures[i].moved = out.moved
				c.recent |= 1 << i
				return
			}
		}
		c.keep(cacheEntry{key: key, size: out.size, seen: seen, reach: reach, moved: out.moved})
	}
}

// keep puts e among the measured sizes: beside them while there are fewer than cacheSize,
// then in the place of one not asked for since the last round.
func (c *cache) keep(e cacheEntry) {
	if len(c.measures) < cacheSize {
		if c.measures == nil {
			c.measures = make([]cacheEntry, 0, firstMeasures)
		}
		c.recent |= 1 << len(c.measures)
		c.measures = append(c.measures, e)

		return
	}

	for c.recent&(1<<c.next) != 0 {
		c.recent &^= 1 << c.next
		c.next = (c.next + 1) % cacheSize
	}
	c.measures[c.next] = e
	c.recent |= 1 << c.next
	c.next = (c.next + 1) % cacheSize
}

// clear drops all that is kept. The room for the measured sizes stays, as a node measured
// once is measured again.
func (c *cache) clear() {
	clear(c.measures)
	*c = cache{empty: true, measures: c.measures[:0]}
}
