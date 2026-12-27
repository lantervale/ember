package layout

import "strings"

// ideographicSpace is U+3000, as wide as an ideograph. It never collapses, a line may break
// after it, and it hangs at a line's end, but under white-space: pre and break-spaces.
const ideographicSpace = "\u3000"

// breaksAfterWide reports whether a line may break after the ideographic spaces of run i's
// text shown from byte at on: soft says, run by run, where one breaks between two
// characters. One that may not, as before a closing bracket, is a character of its word,
// also where the bracket is in another element.
func (c *inlineContent) breaksAfterWide(shown string, soft []map[int]bool, i, at int) bool {
	rest := strings.TrimLeft(shown[at:], ideographicSpace)
	for rest == "" {
		i++
		if i == len(c.runs) || c.runs[i].atomic != nil {
			return true
		}
		shown = collapsedBlanks(c.runs[i].text, c.runs[i].st.WhiteSpace)
		rest = strings.TrimLeft(shown, ideographicSpace)
	}
	if strings.HasPrefix(rest, zeroWidthSpace) || strings.ContainsRune(" \t\n", rune(rest[0])) {
		return true
	}

	return soft[i][len(shown)-len(rest)]
}

// joinWide has the collapsible spaces that end the pieces hang with the ideographic space
// before them, as one comes after them.
func (c *inlineContent) joinWide() {
	k := len(c.pieces) - 1
	for k >= 0 && (c.pieces[k].kind == edge || c.pieces[k].kind == gap && !c.pieces[k].wide) {
		k--
	}
	if !c.wideAt(k) {
		return
	}

	for j := k + 1; j < len(c.pieces); j++ {
		c.pieces[j].between = c.pieces[j].kind == gap
	}
}

// wideAt reports whether piece i is an ideographic space a line may break after.
func (c *inlineContent) wideAt(i int) bool {
	return i >= 0 && i < len(c.pieces) && c.pieces[i].wide
}

// alwaysHangs reports whether piece i is an ideographic space that hangs at a line's end
// even where it fits, and with it the spaces before it: one of text whose spaces collapse.
func (c *inlineContent) alwaysHangs(i int) bool {
	return c.wideAt(i) && collapses(c.runs[c.pieces[i].run].st.WhiteSpace)
}

// endsHanging reports whether the last of the spaces from piece i on always hangs.
func (c *inlineContent) endsHanging(i int) bool {
	last := i
	for last+1 < len(c.pieces) && c.pieces[last+1].kind == gap {
		last++
	}

	return i >= 0 && c.alwaysHangs(last)
}

// drops reports whether p, a space, is one CSS drops at a line's start and end.
func (c *inlineContent) drops(p piece) bool {
	return !p.wide && !p.between && collapses(c.runs[p.run].st.WhiteSpace)
}

// endOfWide is where the pieces [from, end) end without the spaces dropped after the
// others.
func (c *inlineContent) endOfWide(from, end int) int {
	last := end
	for last > from && c.pieces[last-1].kind == gap && c.drops(c.pieces[last-1]) {
		last--
	}
	if last == from {
		return end
	}

	return last
}

// wideWraps reports whether the open line ends before piece i, an ideographic space after
// a space that collapses, as before a word: it hangs only after a word or another.
func (b *breaker) wideWraps(i int, width float32) bool {
	c := b.c
	if !c.wideAt(i) || b.blank || b.pending < 0 || c.hangs(i-1) || !c.drops(c.pieces[i-1]) || !c.wrapsAt(b.pending) {
		return false
	}

	at := b.at
	for _, p := range c.pieces[b.pending : i+1] {
		at.step(p, 0)
	}

	return at.end() > width
}
