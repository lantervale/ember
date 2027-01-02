package layout

import (
	"strings"
	"unicode/utf8"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/box"
)

// noBreakSpace holds the words round it on one line, and justify widens it as it does a
// space, as Chrome does.
const noBreakSpace = "\u00a0"

// widens reports whether justify shares the room of its line out to p.
func (p *piece) widens() bool { return p.kind == gap && !p.still || p.bound }

// widensNoBreakSpaces reports whether the no-break spaces of a text of style st are to be
// pieces of their own: in content that justify may spread.
func (c *inlineContent) widensNoBreakSpaces(st *computed.Computed) bool {
	return st.Justify != computed.JustifyNone && c.justifies()
}

// addBound adds the word p in parts, each of its no-break spaces apart from the rest. No
// line breaks among them, as words side by side stay together.
func (c *inlineContent) addBound(fonts box.Fonts, st *computed.Computed, p piece) {
	add := func(text string) {
		if text == "" {
			return
		}
		part := p
		part.text = text
		part.bound = text == noBreakSpace
		c.measure(fonts, st, &part)
		c.pieces = append(c.pieces, part)
		p.at += int32(utf8.RuneCountInString(text)) //nolint:gosec // a text node's length
	}

	rest := p.text
	for {
		before, after, found := strings.Cut(rest, noBreakSpace)
		add(before)
		if !found {
			return
		}
		add(noBreakSpace)
		rest = after
	}
}

// markBound marks the no-break spaces among pieces of a word already in parts.
func markBound(pieces []piece) {
	for i := range pieces {
		pieces[i].bound = pieces[i].kind == word && pieces[i].text == noBreakSpace
	}
}

// boundAtEdge is the index among pieces, those line l shows, of the no-break space at the
// line's right edge, where there is one: justify leaves it as it is, as Chrome does. It is
// the last of the line, or the first where lines run from right to left. -1 for none.
func (c *inlineContent) boundAtEdge(l line, pieces []piece) int {
	if !c.justifies() {
		return -1
	}

	rtl := c.direction(c.owner.st, l) == computed.RTL
	for k := range pieces {
		i := len(pieces) - 1 - k
		if rtl {
			i = k
		}
		switch pieces[i].kind {
		case edge, anchor, breakHere, emergency, newline:
			continue
		case gap:
			if pieces[i].still {
				continue
			}
		case word, atomic, marker, tab, softHyphen:
		}
		if pieces[i].bound {
			return i
		}

		return -1
	}

	return -1
}
