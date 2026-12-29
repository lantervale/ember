package main

import (
	"fmt"
	"maps"
	"slices"
)

// The forms of a node, as package wordlist reads them: ICU's BytesTrie.
const (
	minMatch   = 0x10
	maxMatch   = 0x10
	wordGoesOn = 0x20 // a word ends here and others go on
	wordEnds   = 0x21

	maxLinear = 5

	oneByteValue   = 0x10
	twoByteValue   = 0x51
	threeByteValue = 0x6c
	fourByteValue  = 0x7e

	twoByteJump   = 0xc0
	threeByteJump = 0xf0
	fourByteJump  = 0xfe
)

// node is what the words with one beginning go on with. Nodes that go on alike are one.
type node struct {
	number int
	ends   bool
	letter []byte
	to     []*node
}

// alike gives one node for all those that go on alike.
type alike map[string]*node

// nodeOf is the node of words, sorted, whose first depth bytes are the same.
func (a alike) nodeOf(words []string, depth int) *node {
	n := &node{}
	if len(words[0]) == depth {
		n.ends = true
		words = words[1:]
	}

	for len(words) > 0 {
		letter := words[0][depth]
		same := slices.IndexFunc(words, func(w string) bool { return w[depth] != letter })
		if same < 0 {
			same = len(words)
		}

		n.letter = append(n.letter, letter)
		n.to = append(n.to, a.nodeOf(words[:same], depth+1))
		words = words[same:]
	}

	return a.one(n)
}

func (a alike) one(n *node) *node {
	key := fmt.Sprintf("%t %q", n.ends, n.letter)
	for _, to := range n.to {
		key += fmt.Sprint(" ", to.number)
	}
	if known, ok := a[key]; ok {
		return known
	}
	n.number = len(a)
	a[key] = n

	return n
}

// writer writes a trie from its end to its beginning, so that every jump is to what is written
// already, and a node that several go on to is written once where it can be.
type writer struct {
	// back is what is written, the last byte first.
	back []byte
	// at is where a node written begins, counted from the end.
	at map[*node]int
}

// makeTrie is the trie of words, each a byte a character.
func makeTrie(words []string) []byte {
	sorted := slices.Sorted(maps.Keys(set(words)))
	w := &writer{at: map[*node]int{}}
	w.node(alike{}.nodeOf(sorted, 0))
	slices.Reverse(w.back)

	return w.back
}

func set(words []string) map[string]bool {
	in := map[string]bool{}
	for _, word := range words {
		in[word] = true
	}

	return in
}

// put writes b before what is written.
func (w *writer) put(b ...byte) {
	for _, one := range slices.Backward(b) {
		w.back = append(w.back, one)
	}
}

// place is where n begins, written first where it is not yet.
func (w *writer) place(n *node) int {
	if at, ok := w.at[n]; ok {
		return at
	}

	return w.node(n)
}

// node writes n, and is where it begins.
func (w *writer) node(n *node) int {
	switch {
	case len(n.to) == 0:
		w.put(wordEnds)
	case len(n.to) == 1:
		w.run(n)
	default:
		w.branch(n.letter, n.to)
		w.length(len(n.to))
	}
	if n.ends && len(n.to) > 0 {
		w.put(wordGoesOn)
	}
	w.at[n] = len(w.back)

	return w.at[n]
}

// run writes the letters that follow n one after the other, up to a word's end or a branch.
func (w *writer) run(n *node) {
	letters := []byte{n.letter[0]}
	last := n.to[0]
	for len(last.to) == 1 && !last.ends && len(letters) < maxMatch {
		letters = append(letters, last.letter[0])
		last = last.to[0]
	}

	w.node(last)
	w.put(letters...)
	w.put(low(minMatch + len(letters) - 1))
}

// length writes how many ways a branch has.
func (w *writer) length(ways int) {
	if ways-1 < minMatch {
		w.put(low(ways - 1))
		return
	}
	w.put(0, low(ways-1))
}

// branch writes the ways of a branch: the letters one by one, or two halves where they are many.
func (w *writer) branch(letters []byte, to []*node) {
	if len(letters) > maxLinear {
		half := len(letters) / 2
		w.branch(letters[:half], to[:half])
		less := len(w.back)
		w.branch(letters[half:], to[half:])
		w.put(jump(len(w.back) - less)...)
		w.put(letters[half])

		return
	}

	last := len(letters) - 1
	for _, n := range to[:last] {
		if len(n.to) > 0 {
			w.place(n)
		}
	}
	w.node(to[last])
	w.put(letters[last])

	for i := last - 1; i >= 0; i-- {
		if len(to[i].to) == 0 {
			w.put(wordEnds)
		} else {
			w.put(value(len(w.back) - w.at[to[i]])...)
		}
		w.put(letters[i])
	}
}

// value is v as a value that is no word's own.
func value(v int) []byte {
	switch {
	case v < twoByteValue-oneByteValue:
		return []byte{low((oneByteValue + v) << 1)}
	case v < (threeByteValue-twoByteValue)<<8:
		return []byte{low((twoByteValue + v>>8) << 1), low(v)}
	case v < (fourByteValue-threeByteValue)<<16:
		return []byte{low((threeByteValue + v>>16) << 1), low(v >> 8), low(v)}
	}

	return []byte{fourByteValue << 1, low(v >> 16), low(v >> 8), low(v)}
}

// jump is by as a jump.
func jump(by int) []byte {
	switch {
	case by < twoByteJump:
		return []byte{low(by)}
	case by < (threeByteJump-twoByteJump)<<8:
		return []byte{low(twoByteJump + by>>8), low(by)}
	case by < (fourByteJump-threeByteJump)<<16:
		return []byte{low(threeByteJump + by>>16), low(by >> 8), low(by)}
	}

	return []byte{fourByteJump, low(by >> 16), low(by >> 8), low(by)}
}

// low is the lowest byte of v.
func low(v int) byte { return byte(v & 0xff) }
