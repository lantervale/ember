package wordlist

import "slices"

// trie reads a list of words kept as ICU's BytesTrie, the form its gendict makes of them: a byte a
// character, how far it is from the first one of the list's script.
//
// A node is one of these, by its first byte:
//   - below minMatch, a branch, to one of several bytes;
//   - below minValue, a run of bytes, one after the other;
//   - else a value, which ends a word; the last bit says that nothing follows.
type trie []byte

const (
	minMatch = 0x10
	minValue = 0x20

	// maxLinear is the most bytes a branch lists one by one: above it the branch splits in two.
	maxLinear = 5

	// The first bytes of a value, its last bit left out, by how many more bytes it takes.
	minOneByteValue   = 0x10
	minTwoByteValue   = 0x51
	minThreeByteValue = 0x6c
	fourByteValue     = 0x7e

	// The first bytes of a jump, by how many more bytes it takes.
	minTwoByteJump   = 0xc0
	minThreeByteJump = 0xf0
	fourByteJump     = 0xfe
)

// cursor is a place in a trie: at, the next byte to read, and left, how many bytes of a run are
// still to match there.
type cursor struct {
	at, left int
}

// next goes on from c by the byte b, and reports whether a word goes on so.
func (t trie) next(c *cursor, b byte) bool {
	if c.left > 0 {
		return t.match(c, b)
	}

	for {
		node := int(t[c.at])
		c.at++

		switch {
		case node < minMatch:
			return t.branch(c, node, b)
		case node < minValue:
			c.left = node - minMatch + 1
			return t.match(c, b)
		case node&1 != 0:
			return false
		}
		c.at += valueBytes(node >> 1)
	}
}

// ends reports whether a word ends at c.
func (t trie) ends(c cursor) bool { return c.left == 0 && t[c.at] >= minValue }

// over reports a word's end at c that nothing goes on from.
func (t trie) over(c cursor) bool { return t.ends(c) && t[c.at]&1 != 0 }

func (t trie) match(c *cursor, b byte) bool {
	if t[c.at] != b {
		return false
	}
	c.at++
	c.left--

	return true
}

// branch takes the way of b out of a branch of length bytes and one more, 0 for a length written
// after it.
func (t trie) branch(c *cursor, length int, b byte) bool {
	if length == 0 {
		length = int(t[c.at])
		c.at++
	}
	length++

	for length > maxLinear {
		split := t[c.at]
		c.at++
		if b < split {
			length >>= 1
			c.at = t.jump(c.at)

			continue
		}
		length -= length >> 1
		c.at += jumpBytes(t[c.at])
	}

	for ; length > 1; length-- {
		listed := t[c.at]
		c.at++
		if listed != b {
			c.at += 1 + valueBytes(int(t[c.at])>>1)

			continue
		}
		t.follow(c)

		return true
	}
	listed := t[c.at]
	c.at++

	return listed == b
}

// follow goes where the value at c leads: it is a word's own where its last bit says so, and else
// how far to jump.
func (t trie) follow(c *cursor) {
	node := int(t[c.at])
	if node&1 != 0 {
		return
	}
	after := c.at + 1 + valueBytes(node>>1)
	c.at = after + t.value(c.at)
}

// value is the value at the place at.
func (t trie) value(at int) int {
	lead := int(t[at]) >> 1
	rest := t[at+1:]

	switch {
	case lead < minTwoByteValue:
		return lead - minOneByteValue
	case lead < minThreeByteValue:
		return (lead-minTwoByteValue)<<8 | int(rest[0])
	case lead < fourByteValue:
		return (lead-minThreeByteValue)<<16 | int(rest[0])<<8 | int(rest[1])
	case lead == fourByteValue:
		return int(rest[0])<<16 | int(rest[1])<<8 | int(rest[2])
	}

	return int(rest[0])<<24 | int(rest[1])<<16 | int(rest[2])<<8 | int(rest[3])
}

// valueBytes is how many bytes follow the first of a value, lead being that one without its last
// bit.
func valueBytes(lead int) int {
	switch {
	case lead < minTwoByteValue:
		return 0
	case lead < minThreeByteValue:
		return 1
	case lead < fourByteValue:
		return 2
	case lead == fourByteValue:
		return 3
	}

	return 4
}

// jump is where the jump at the place at leads.
func (t trie) jump(at int) int {
	lead := int(t[at])
	rest := t[at+1:]
	after := at + jumpBytes(t[at])

	switch {
	case lead < minTwoByteJump:
		return after + lead
	case lead < minThreeByteJump:
		return after + (lead-minTwoByteJump)<<8 + int(rest[0])
	case lead < fourByteJump:
		return after + (lead-minThreeByteJump)<<16 + int(rest[0])<<8 + int(rest[1])
	case lead == fourByteJump:
		return after + int(rest[0])<<16 + int(rest[1])<<8 + int(rest[2])
	}

	return after + int(rest[0])<<24 + int(rest[1])<<16 + int(rest[2])<<8 + int(rest[3])
}

// jumpBytes is how many bytes a jump takes, by its first.
func jumpBytes(lead byte) int {
	switch {
	case lead < minTwoByteJump:
		return 1
	case lead < minThreeByteJump:
		return 2
	case lead < fourByteJump:
		return 3
	case lead == fourByteJump:
		return 4
	}

	return 5
}

// after are the words that go on from c, before being what leads there.
func (t trie) after(c cursor, before []byte) []string {
	var words []string
	for b := range 256 {
		there := c
		if !t.next(&there, byte(b)) {
			continue
		}
		word := slices.Concat(before, []byte{byte(b)})
		if t.ends(there) {
			words = append(words, string(word))
		}
		if !t.over(there) {
			words = append(words, t.after(there, word)...)
		}
	}

	return words
}
