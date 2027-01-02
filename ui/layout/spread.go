package layout

import (
	"slices"
	"unicode"
	"unicode/utf8"

	"github.com/rivo/uniseg"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/box"
)

// spread finds the places where a justified line takes room, as Chrome does: at its spaces,
// and on each side of an ideograph or of a box, once between two of them.
type spread struct {
	places int
	// taken is set where the last thing met left a place after it: what follows adds none
	// before itself.
	taken bool
	// open is the piece whose place after its last character ends the line so far, nil for
	// none: at the line's end it takes no room.
	open *piece
}

// spreadOn marks on the pieces of line l the places that take its room, and counts them.
func (c *inlineContent) spreadOn(l line) int {
	s := spread{taken: true}
	hanging := c.hangingOn(l)
	for i, shown := range c.shown(l) {
		p := &c.pieces[l.from+i]
		p.room = nil
		if l.from+i >= hanging {
			continue
		}

		switch shown.kind {
		case gap, word:
			s.text(p, &shown, c.runs[p.run].st.Justify)
		case atomic:
			// a ruby's column is one with the text beside it
			column := c.runs[p.run].atomic.node.column != nil
			if column {
				s.pass()
				continue
			}
			s.around(p, 0, 1)
		case tab:
			s.taken, s.open = true, nil
		case edge, breakHere, emergency, softHyphen, marker, anchor, newline:
		}
	}
	if s.open != nil {
		s.places--
		s.open.room = s.open.room[:len(s.open.room)-1]
	}

	return s.places
}

// hangingOn is the piece of line l from which it holds nothing but the spaces hanging at its end, and
// what stands among them. The spaces break-spaces holds there take their room, and do not hang.
func (c *inlineContent) hangingOn(l line) int {
	hangs := func(i int) bool {
		if c.spaceAt(i) {
			return c.hangs(i) && !c.held(i)
		}
		kind := c.pieces[i].kind

		return kind == newline || trailing(kind)
	}

	from := l.to
	for from > l.from && hangs(from-1) {
		from--
	}

	return from
}

// text goes over the word or the space p, shown on its line as shown.
func (s *spread) text(p, shown *piece, method string) {
	if shown.widens() {
		if shown.wide && !s.taken {
			p.room = []int{0} // an ideographic space is a sign
			s.places++
		}
		s.places++
		s.taken, s.open = true, nil

		return
	}

	betweenWords := method == computed.JustifyNone || method == computed.JustifyInterWord
	if betweenWords || !mayHide(shown.text) {
		s.pass()

		return
	}

	at, state := 0, -1
	for rest := shown.text; rest != ""; {
		var cluster string
		cluster, rest, _, state = uniseg.FirstGraphemeClusterInString(rest, state)
		first, _ := utf8.DecodeRuneInString(cluster)
		end := at + len(cluster)

		switch {
		case unicode.Is(unicode.Cf, first):
			// a bidi control and its like show nothing, and part no signs
		case unicode.Is(spreading, first):
			s.around(p, at, end)
		default:
			s.pass()
		}
		at = end
	}
}

// pass goes over what takes no room beside it.
func (s *spread) pass() { s.taken, s.open = false, nil }

// around takes a place before what stands in p from from to to, and one after it.
func (s *spread) around(p *piece, from, to int) {
	if !s.taken {
		p.room = append(p.room, from)
		s.places++
	}

	p.room = append(p.room, to)
	s.places++
	s.taken, s.open = true, p
}

// roomBefore is how many of p's places stand before it: one or none.
func (p *piece) roomBefore() int {
	if len(p.room) > 0 && p.room[0] == 0 {
		return 1
	}

	return 0
}

// roomSpacing is spacing, that of the characters of text, with perGap more after each that
// a place of pieces follows: the pieces of one fragment, whose text is text.
func roomSpacing(spacing []box.Spacing, text string, pieces []piece, perGap float32) []box.Spacing {
	if perGap <= 0 {
		return spacing
	}

	from := 0
	for _, p := range pieces {
		if p.kind != word && p.kind != gap {
			continue
		}
		for _, at := range p.room {
			spacing = widenedBefore(spacing, text, from+len(unshown(p.text[:at])), perGap)
		}
		from += len(unshown(p.text))
	}

	return spacing
}

// widenedBefore is spacing with room more after the character of text that ends at end;
// the start of a fragment has none before it, and stands where the pen put it.
func widenedBefore(spacing []box.Spacing, text string, end int, room float32) []box.Spacing {
	if end == 0 {
		return spacing
	}

	_, length := utf8.DecodeLastRuneInString(text[:end])
	at := end - length
	i, found := slices.BinarySearchFunc(spacing, at, func(s box.Spacing, at int) int { return s.At - at })
	if !found {
		spacing = slices.Insert(spacing, i, box.Spacing{At: at})
	}
	spacing[i].Space += room

	return spacing
}
