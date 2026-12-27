package fonts

import (
	"encoding/binary"
	"math/bits"
	"strings"
)

// measures are measured texts by their packed keys (advanceKey.pack). The keys are cut from
// blocks they share, so that an entry takes little more than its text, and bytes can tell
// what all of them take.
type measures struct {
	texts map[string]measured
	// block is the block being filled, of blocks bytes with those before it.
	block  *strings.Builder
	blocks int
}

// The smallest and the largest block of keys.
const (
	smallestBlock = 1 << 10
	largestBlock  = 64 << 10
)

// keep holds m for key, unless it is held already.
func (h *measures) keep(key []byte, m measured) {
	if _, held := h.texts[string(key)]; held {
		return
	}
	if h.texts == nil {
		h.texts = map[string]measured{}
	}

	if h.block == nil || h.block.Cap()-h.block.Len() < len(key) {
		size := min(max(h.blocks, smallestBlock), largestBlock)
		h.block = &strings.Builder{}
		h.block.Grow(max(size, len(key)))
		h.blocks += h.block.Cap()
	}

	from := h.block.Len()
	h.block.Write(key)
	own := h.block.String()[from:]
	h.texts[own] = m
}

// slotCost is what a place of the map takes: a key and a value, and a byte that says
// whether it is taken.
const slotCost = 16 + 8 + 1

// bytes is what the texts take: their blocks, and the map's places. A map of Go's has a
// power of two of them, and doubles them once seven in eight are taken; a large one does it
// part by part, so that about then bytes says up to a fifth too much.
func (h *measures) bytes() int {
	if len(h.texts) == 0 {
		return 0
	}

	needed := max(len(h.texts)*8/7, 8)
	places := 1 << bits.Len(uint(needed-1)) //nolint:gosec // positive

	return places*slotCost + h.blocks
}

// pack appends k to b as measures keeps it: a text alone, as most are, takes its font and
// two bytes more. Two keys never pack the same.
func (k advanceKey) pack(b []byte) []byte {
	alone := k.before == "" && k.after == "" && k.lead == "" && k.trail == "" && k.own == all
	if alone {
		b = append(b, 0)
		b = binary.AppendUvarint(b, uint64(k.font))

		return append(b, k.text...)
	}

	b = append(b, 1)
	b = binary.AppendUvarint(b, uint64(k.font))
	b = binary.AppendVarint(b, int64(k.own.from))
	b = binary.AppendVarint(b, int64(k.own.to))
	for _, round := range []string{k.before, k.lead, k.trail, k.after} {
		b = binary.AppendUvarint(b, uint64(len(round)))
		b = append(b, round...)
	}

	return append(b, k.text...)
}
