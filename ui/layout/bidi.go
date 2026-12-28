package layout

import (
	"slices"
	"strings"
	"unicode/utf8"

	xbidi "golang.org/x/text/unicode/bidi"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/ui/internal/bidi"
)

// The bidi controls an inline element's unicode-bidi stands for (CSS Writing Modes 3, 2.4.2).
const (
	lre, rle, pdf = rune(0x202a), rune(0x202b), rune(0x202c)
	lro, rlo      = rune(0x202d), rune(0x202e)
	lri, rli, fsi = rune(0x2066), rune(0x2067), rune(0x2068)
	pdi           = rune(0x2069)
	objectChar    = rune(0xfffc)
	// firstRTL is where the characters of a right-to-left script or a bidi control
	// begin: text below it is left to right throughout.
	firstRTL = rune(0x0590)
)

// baseLevel is the paragraph level of a block container of style st: Auto under
// unicode-bidi: plaintext.
func baseLevel(st *computed.Computed) bidi.Level {
	switch {
	case st.Bidi == computed.BidiPlaintext:
		return bidi.Auto
	case st.Dir == computed.RTL:
		return 1
	default:
		return 0
	}
}

// mixed reports whether the content may need reordering: its owner or one of its
// inline elements is right to left or orders its content apart, or its text has a
// right-to-left character or a bidi control.
func (c *inlineContent) mixed() bool {
	if c.owner.st.Dir == computed.RTL || c.owner.st.Bidi == computed.BidiPlaintext || c.owner.st.Bidi.Overrides() {
		return true
	}
	for _, s := range c.spans {
		if s.st.Dir == computed.RTL || s.st.Bidi.Overrides() {
			return true
		}
	}
	for _, r := range c.runs {
		for _, ch := range r.text {
			if ch >= firstRTL {
				return true
			}
		}
	}
	return false
}

// opening is what an inline element of style st opens in the bidi text, its
// unicode-bidi as controls.
func opening(st *computed.Computed) []rune {
	rtl := st.Dir == computed.RTL
	pick := func(l, r rune) rune {
		if rtl {
			return r
		}
		return l
	}
	switch st.Bidi {
	case computed.BidiEmbed:
		return []rune{pick(lre, rle)}
	case computed.BidiIsolate:
		return []rune{pick(lri, rli)}
	case computed.BidiOverride:
		return []rune{pick(lro, rlo)}
	case computed.BidiIsolateOverride:
		return []rune{pick(lri, rli), pick(lro, rlo)}
	case computed.BidiPlaintext:
		return []rune{fsi}
	case computed.BidiNormal:
	}
	return nil
}

// closing is what an inline element of style st closes in the bidi text.
func closing(st *computed.Computed) []rune {
	switch st.Bidi {
	case computed.BidiEmbed, computed.BidiOverride:
		return []rune{pdf}
	case computed.BidiIsolate, computed.BidiPlaintext:
		return []rune{pdi}
	case computed.BidiIsolateOverride:
		return []rune{pdf, pdi}
	case computed.BidiNormal:
	}
	return nil
}

// levels resolves the content's bidi levels, the runs read as one text, atoms as
// U+FFFC and each inline element's unicode-bidi as controls round its runs, a paragraph
// to each forced break or paragraph separator, each opened by the override of an owner
// of unicode-bidi bidi-override or isolate-override (CSS 2.1 §9.10): per run, the level
// of each character of its text as cut reads it, the one of an atom. nil when the
// content needs no reordering.
func (c *inlineContent) levels() [][]bidi.Level {
	c.base, c.bases = 0, c.bases[:0]
	if !c.mixed() {
		return nil
	}
	var text []rune
	starts := make([]int, len(c.runs))
	initiators := map[int]int{}
	open := func(i int) {
		for k := len(c.spans) - 1; k >= 0; k-- {
			if s := c.spans[k]; s.first == i {
				if s.st.Bidi.Isolates() {
					initiators[k] = len(text)
				}
				text = append(text, opening(s.st)...)
				if s.end == i {
					text = append(text, closing(s.st)...)
				}
			}
		}
	}
	for i, r := range c.runs {
		open(i)
		starts[i] = len(text)
		if r.atomic != nil {
			text = append(text, objectChar)
		} else {
			text = append(text, []rune(collapsedBlanks(r.text, r.st.WhiteSpace))...)
		}
		for _, s := range c.spans {
			if s.end == i+1 && s.first <= i {
				text = append(text, closing(s.st)...)
			}
		}
	}
	open(len(c.runs))
	levels := c.paragraphLevels(text)
	c.isolated = make(map[int]bidi.Level, len(initiators))
	for k, at := range initiators {
		c.isolated[k] = levels[at]
	}
	out := make([][]bidi.Level, len(c.runs))
	for i, r := range c.runs {
		n := 1
		if r.atomic == nil {
			n = utf8.RuneCountInString(collapsedBlanks(r.text, r.st.WhiteSpace))
		}
		out[i] = levels[starts[i] : starts[i]+n]
	}
	return out
}

// paragraphLevels resolves the levels of text, a paragraph to each forced break or
// paragraph separator, each opened by the owner's override, and sets their base
// levels.
func (c *inlineContent) paragraphLevels(text []rune) []bidi.Level {
	levels := make([]bidi.Level, len(text))
	base := baseLevel(c.owner.st)
	var override []rune
	if c.owner.st.Bidi.Overrides() {
		override = []rune{lro}
		if c.owner.st.Dir == computed.RTL {
			override = []rune{rlo}
		}
	}
	for from := 0; from < len(text); {
		to := from
		for to < len(text) && text[to] != '\n' && text[to] != paragraphSeparator {
			to++
		}
		to = min(to+1, len(text))
		p := bidi.Levels(append(slices.Clip(override), text[from:to]...), base)
		if from == 0 {
			c.base = p.Base()
		}
		c.bases = append(c.bases, p.Base())
		for i := from; i < to; i++ {
			levels[i] = p.Level(i - from + len(override))
		}
		from = to
	}
	openersJoinTheirText(text, levels)
	return levels
}

// openersJoinTheirText gives each embedding or override control of text the level of the
// first character after it in its paragraph that X9 keeps, where UAX #9 leaves it the
// level of the one before: it stands with the text it opens, so an element holding it
// and that text is not cut in two round the text between.
func openersJoinTheirText(text []rune, levels []bidi.Level) {
	next, known := bidi.Level(0), false
	for i := len(text) - 1; i >= 0; i-- {
		switch ch := text[i]; {
		case ch == '\n':
			known = false
		case ch == lre || ch == rle || ch == lro || ch == rlo:
			if known {
				levels[i] = next
			}
		case ch == pdf || bidi.Class(ch) == xbidi.BN:
		default:
			next, known = levels[i], true
		}
	}
}

// basePieces gives each piece the base level of its paragraph.
func (c *inlineContent) basePieces() {
	paragraph := 0
	for i := range c.pieces {
		p := &c.pieces[i]
		p.base = c.base
		if paragraph < len(c.bases) {
			p.base = c.bases[paragraph]
		}
		if p.closes {
			paragraph++
		}
	}
}

// levelEdges gives the pieces that hold no text of their own a level: a span's start
// edge that of the first piece inside it, its end edge that of the last, so neither cuts
// the text round them in two, the edges of one that isolates its content that of its
// isolate initiator, so they part what it holds from what is round it; an anchor that of the text after it, as Chrome's
// out-of-flow placeholder takes the level of the run at its offset; the others that of
// the piece before them.
func (c *inlineContent) levelEdges() {
	inside := func(i int, step int) (bidi.Level, bool) {
		for k := i + step; k >= 0 && k < len(c.pieces); k += step {
			switch c.pieces[k].kind {
			case word, gap, atomic, newline:
				return c.pieces[k].level, true
			case edge:
				if c.pieces[k].start == (step < 0) {
					return 0, false
				}
			case breakHere, emergency, marker, anchor, tab, softHyphen:
			}
		}
		return 0, false
	}
	c.basePieces()
	prev := c.base
	for i := range c.pieces {
		p := &c.pieces[i]
		switch p.kind {
		case word, gap, atomic, newline, tab, softHyphen:
		case marker:
			p.level = p.base
		case edge:
			p.level = prev
			step := 1
			if !p.start {
				step = -1
			}
			l, ok := c.isolated[p.span]
			if !ok {
				l, ok = inside(i, step)
			}
			if ok {
				p.level = l
			}
		case anchor:
			p.level = prev
			if l, ok := c.nextLevel(i); ok {
				p.level = l
			}
		case breakHere, emergency:
			p.level = prev
		}
		prev = p.level
	}
}

// nextLevel is the level of the first piece holding text after piece i.
func (c *inlineContent) nextLevel(i int) (bidi.Level, bool) {
	for _, p := range c.pieces[i+1:] {
		switch p.kind {
		case word, gap, atomic, newline, tab:
			return p.level, true
		case edge, breakHere, emergency, marker, anchor, softHyphen:
		}
	}
	return 0, false
}

// visual is a line's pieces as shown in the order they stand from the left, and the
// place of each in pieces: its spaces at its end at the paragraph's level (L1), then
// reordered by level (L2), each at the level it is shown at. Without reordering, pieces
// themselves.
func (c *inlineContent) visual(pieces []piece) ([]piece, []int) {
	if !c.reorders {
		return pieces, nil
	}
	hanging := c.hangingFrom(pieces)
	if !c.anyOdd(pieces, hanging) {
		return pieces, nil
	}
	levels := make([]bidi.Level, len(pieces))
	leveled := true
	for i := range pieces {
		levels[i] = c.levelOn(pieces, i, hanging)
		leveled = leveled && levels[i] == pieces[i].level
	}
	order := bidi.Reorder(levels)
	if leveled && inOrder(order) {
		return pieces, order
	}
	out := make([]piece, len(pieces))
	for i, k := range order {
		out[i] = pieces[k]
		out[i].level = levels[k]
	}

	return out, order
}

// tabsLaid is pieces, those of line l, with each tab as wide as the line laid in its own
// order makes it, where the line may be reordered: a tab reaches a stop from where it
// stands in the text, wherever the line shows it. Its stop is then 0, its width set.
func (c *inlineContent) tabsLaid(l line, pieces []piece) []piece {
	if !c.reorders || !slices.ContainsFunc(pieces, func(p piece) bool { return p.kind == tab }) {
		return pieces
	}
	out := slices.Clone(pieces)
	walk := c.penOn(l, 0)
	for i := range out {
		at := walk.step(out[i], 0)
		if out[i].kind == tab {
			out[i].width, out[i].stop = walk.at()-at, 0
		}
	}

	return out
}

// hangingFrom is where the pieces after a line's last content start: its trailing
// spaces, with the edges, anchors and breaks among them.
func (c *inlineContent) hangingFrom(pieces []piece) int {
	from := len(pieces)
	for from > 0 && trailing(pieces[from-1].kind) {
		from--
	}

	return from
}

// levelOn is the level piece i of a line's pieces is shown at: its own, but for a space
// kept after the line's last content (from hanging on), at the paragraph's (L1), as a
// tab is wherever it stands. A collapsible space dropped there, a break of no width,
// keeps its own: it takes no room, and the edge of a span after it stays by the span's
// content, as Chrome has it.
func (c *inlineContent) levelOn(pieces []piece, i, hanging int) bidi.Level {
	if i < hanging && pieces[i].kind != tab {
		return pieces[i].level
	}
	switch pieces[i].kind {
	case gap, emergency, tab:
		return pieces[i].base
	case word, atomic, newline, marker, softHyphen, breakHere, anchor, edge:
	}

	return pieces[i].level
}

// anyOdd reports whether a piece is shown at an odd level, the only ones the reordering
// moves: a line of even levels alone is shown in its own order.
func (c *inlineContent) anyOdd(pieces []piece, hanging int) bool {
	for i := range pieces {
		if c.levelOn(pieces, i, hanging)%2 == 1 {
			return true
		}
	}

	return false
}

// inPlace is the order of n pieces each in its place.
func inPlace(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}

	return out
}

// inOrder reports whether order leaves every piece where it is.
func inOrder(order []int) bool {
	for i, k := range order {
		if k != i {
			return false
		}
	}

	return true
}

// ordered is line l's pieces as shown, in visual order, their spans' edges placed, and
// the place of each in the line (visual's). The pieces are the content's own where
// nothing moves them, copied before an edge is.
func (c *inlineContent) ordered(l line) ([]piece, []int) {
	shown := c.shown(l)
	shared := len(shown) > 0 && &shown[0] == &c.pieces[l.from]
	if laid := c.tabsLaid(l, shown); len(laid) > 0 && &laid[0] != &shown[0] {
		shown, shared = laid, false
	}
	shown, order := c.visual(shown)
	shown, order = c.placeEdges(shown, order, l.from, shared)
	return shown, order
}

// trailing reports whether a piece of kind k at a line's end stands at the paragraph's
// level: a space, a tab, or what holds no text.
func trailing(k pieceKind) bool {
	switch k {
	case gap, tab, breakHere, emergency, anchor, edge:
		return true
	case word, atomic, newline, marker, softHyphen:
	}
	return false
}

// logical is the place in its line of the piece shown at i, by visual's order.
func logical(order []int, i int) int {
	if order == nil {
		return i
	}
	return order[i]
}

// placeEdges moves the edges of the spans on a line, shown in visual order with order
// mapping each to its place in the line starting at piece from, to the sides of their
// span's content its direction gives them: the start edge on the right of it under rtl,
// on its left otherwise, the end edge on the other side, as Chrome draws an inline box
// whose content the line reorders. Each edge's start then marks the one on the left. It
// returns the pieces and the order as they stand after: a nil order, every piece in its
// place, is made where an edge moves, as the places then differ.
func (c *inlineContent) placeEdges(shown []piece, order []int, from int, shared bool) ([]piece, []int) {
	if !c.reorders {
		return shown, order
	}
	// own has shown be the line's own before it is written to, where it is the content's
	own := func() {
		if shared {
			shown, shared = slices.Clone(shown), false
		}
	}
	move := func(at, to int) {
		own()
		if order == nil {
			order = inPlace(len(shown))
		}
		p, o := shown[at], order[at]
		if to > at {
			copy(shown[at:to], shown[at+1:to+1])
			copy(order[at:to], order[at+1:to+1])
		} else {
			copy(shown[to+1:at+1], shown[to:at])
			copy(order[to+1:at+1], order[to:at])
		}
		shown[to], order[to] = p, o
	}
	for _, sp := range c.spans {
		rtl := sp.st.Dir == computed.RTL
		for _, edgeAt := range []int{sp.open, sp.close} {
			at, lo, hi := -1, -1, -1
			for v := range shown {
				switch i := from + logical(order, v); {
				case i == edgeAt:
					at = v
				case i > sp.open && i < sp.close:
					if lo < 0 {
						lo = v
					}
					hi = v
				}
			}
			if at < 0 {
				continue
			}
			left := (edgeAt == sp.open) != rtl
			if shown[at].start != left {
				own()
				shown[at].start = left
			}
			switch {
			case lo < 0:
			case left && at > lo:
				move(at, lo)
			case !left && at < hi:
				move(at, hi)
			}
		}
	}

	return shown, order
}

// visualText is s, one paragraph of level base, as it is drawn from the left: reordered
// by its levels, the characters at odd ones mirrored.
func visualText(s string, base bidi.Level) string {
	text := []rune(s)
	p := bidi.Levels(text, base)
	levels := make([]bidi.Level, len(text))
	for i := range text {
		levels[i] = p.Level(i)
	}
	for i := len(text) - 1; i >= 0 && bidi.Class(text[i]) == xbidi.WS; i-- {
		levels[i] = p.Base()
	}
	out := make([]rune, len(text))
	for i, k := range bidi.Reorder(levels) {
		out[i] = text[k]
		if levels[k]%2 == 1 {
			out[i], _ = bidi.Mirror(text[k])
		}
	}
	return string(out)
}

// startSides are the margin m, border b and padding p a span of style st has at its
// start, then at its end: its left then its right, the other way round under rtl.
func startSides(st *computed.Computed, m, b, p rect) (float32, float32) {
	l := m.l + b.l + p.l
	r := m.r + b.r + p.r
	if st.Dir == computed.RTL {
		return r, l
	}
	return l, r
}

// textOf writes into text the words and spaces among pieces, one run's on a line, from
// the left: those of a run shown right to left in the reverse of the text's order. It
// returns the character the first of them starts at.
func textOf(text *strings.Builder, pieces []piece, rtl bool) int32 {
	var from int32
	first := true
	add := func(p piece) {
		if p.kind != word && p.kind != gap {
			return
		}
		if first {
			from, first = p.at, false
		}
		text.WriteString(p.text)
	}
	if rtl {
		for i := len(pieces) - 1; i >= 0; i-- {
			add(pieces[i])
		}
	} else {
		for _, p := range pieces {
			add(p)
		}
	}

	return from
}
