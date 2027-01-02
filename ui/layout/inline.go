package layout

import (
	"cmp"
	"iter"
	"math"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/lantervale/ember/internal/dom"

	"github.com/rivo/uniseg"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/shape"
	"github.com/lantervale/ember/internal/wordlist"
	"github.com/lantervale/ember/ui/internal/bidi"
	"github.com/lantervale/ember/ui/internal/box"
)

// inlineContent is a block container's inline formatting context: its text, the inline
// elements around it, and its atomic inlines (inline-block, inline-flex, inline-grid),
// laid out in lines.
type inlineContent struct {
	owner *node
	// placing is set where the content shows nothing but holds, in a positioned inline
	// element, a box that element places: its one line has no height.
	placing bool
	// field is the style of a one-line field's line where it is not its owner's: with a
	// normal line-height (dropsLineHeight).
	field *computed.Computed
	runs  []*textRun
	spans []*inlineSpan
	// clones are the spans that repeat their edges on each line (cloning).
	clones []int
	// pieces is the content cut at break opportunities, text measured once.
	pieces []piece
	// splits are the words cut into a piece per grapheme.
	splits []splitText
	// parts is what the last write gathered of each span, kept for the next one's room.
	parts spanParts
	// fonts measured the pieces, and measure again what a line's ends ask (cuts).
	fonts box.Fonts
	// ties remembers, by style, whether the fonts shape a space with its words: every
	// word and space of such a style is measured amid its neighbours (amid).
	ties map[*computed.Computed]bool
	// metrics caches each style's font metrics for this layout.
	metrics map[*computed.Computed]box.Metrics
	// marker is a summary's disclosure triangle, or the ::marker of a list item whose
	// marker stands inside it, which mark draws; nil elsewhere.
	marker *box.Box
	mark   *markerContent
	// outside is set where mark is the outside marker of a list item with nothing else
	// to show: its piece takes no room on the one line it makes, the marker's line height
	// tall, as Chrome's, and markerLine and markerBaseline keep where that line went, from
	// its start to its end past the floats, for listMarker to stand the marker beside it.
	outside        bool
	markerLine     geom.Rect
	markerBaseline float32
	// oofs are the out-of-flow elements inside the content, by their node.
	oofs map[*node]*inlineOOF
	// anchors are they in the order of the document (meetings).
	anchors []anchorAt
	// unit is the layout unit, per point, that each run's text on a line rounds up to.
	unit float32
	// inWord is set while the runs gathered so far end inside a word, for capitalize.
	inWord bool
	// place is where around last looked.
	place textPlace
	// stamp counts the lines whose boxes were aligned, and pending holds the boxes of the
	// one being aligned that wait for their parent's size or the line's.
	stamp   int
	pending []pendingAlign
	// moved is set once a vertical-align has shifted a box of the content: until then
	// every run and span stands on its line's baseline.
	moved bool
	// broken are the lines last broken at brokenAt, and unbroken the lines with
	// no width to fit, kept while no piece's width changes, as a node is
	// measured and laid out at its width and at none several times.
	broken, unbroken []line
	brokenAt         float32
	// clamp is how many of the lines a line clamp shows, 0 for all.
	clamp int
	// flow is the formatting context whose floats the lines go round, set while the
	// owner is laid out among them, with where its content box starts in its border box;
	// flowed marks broken as lines broken round floats.
	flow              *blockContext
	flowTop, flowLeft float32
	flowed            bool
	// laid are the lines the owner's layout broke round floats at laidAt. They stay as the
	// owner is measured after it, away from the floats: flowAmong lets go of broken, the
	// same memory, before other lines are written over it.
	laid   []line
	laidAt float32
	// meetings are what stands between the runs, in the order of the document.
	meetings []meeting
	// clearedAfter is how far below the last of those lines a br ending them clears the
	// floats, which the owner's content holds, as Chrome's.
	clearedAfter float32
	// lineFloats are the floats after content in the lines, in order, and floatsFrom
	// the context they are placed from while pending.
	lineFloats []*lineFloat
	floatsFrom *floatsFrom
	// allWide is how wide the lines are where only forced breaks end them, and rows each of
	// them, by the breaks before it, none kept for a single one.
	allWide float32
	rows    []float32
	// placesCut has placeText gather where the lines hold the spans blocks cut, for their
	// container's layout to ask (cutEnds).
	placesCut bool
	// unindented is set where the first line is not its block container's: an anonymous
	// block after other content.
	unindented bool
	// cap is the drop cap the lines go round, nil for none: it took the first line's indent.
	// capEnd is where it ends, set as the lines are broken round it and floats of their own,
	// and capUnder where a line with no room beside it goes.
	cap              *node
	capEnd, capUnder float32
	// reorders is set when the pieces' bidi levels may order a line otherwise than its
	// text, base is the level of its first paragraph, and bases are those of all.
	reorders bool
	base     bidi.Level
	bases    []bidi.Level
	// isolated is, for each span that isolates its content (unicode-bidi isolate,
	// isolate-override or plaintext), the level it stands at in the text round it: its
	// isolate initiator's.
	isolated map[int]bidi.Level
	// line is the style of the block's first line where a ::first-line styles it, nil
	// elsewhere; firstPieces are the pieces as measured in the first line's styles, and
	// firstOn is set while they, and each run's and span's first-line style, stand in
	// for their own (useFirst). firstInWord is inWord for the first line's text.
	line        *computed.Computed
	firstPieces []piece
	firstOn     bool
	firstInWord bool
	// allFirst keeps the first line's styles on every line, as the content is measured.
	allFirst bool
	// back is the box painting the first line's background, nil without one.
	back *box.Box
	// height is the owner's content height its atomic inlines' percentages are of, none
	// where it depends on the content.
	height float32
	// widest is the content width the owner's max-width allows, none without one.
	widest float32
	// space is the advance of a space in the owner's font.
	space float32
	// lineBoxes are the tops and bottoms of the lines last placed or written.
	lineBoxes []span
	// tabbed marks content holding a ruby column whose base holds a tab,
	// which leadColumns lays out again at its line's lead.
	tabbed bool
	// ruled marks content holding a ruby column that a ::first-line styles, which
	// styleColumns lays out again on its line.
	ruled bool
}

// inlineOOF is an absolutely positioned (or fixed) element inside inline content: its
// static position, the line spot it would take, and, when the span holding it is
// positioned, the containing block that span makes. Both are in the owner's border box.
// leafChildren reads it through oofOf.
type inlineOOF struct {
	static point
	// tall is the height of its line: its static place reaches as far down.
	tall float32
	// byRight is set where it stands with its right edge there: a line set from the right
	// has got to it from that side.
	byRight bool
	// areaAt and areaSize are the containing block when positioned.
	areaAt     point
	areaSize   size
	positioned bool
	span       int
}

// anchorAt is an out-of-flow element among the runs, in the box parent: the owner's, top,
// or an inline element's.
type anchorAt struct {
	node *node
	// level is its bidi level, set where the content reorders.
	level  bidi.Level
	parent *box.Box
	top    bool
}

// meetingKind is what a meeting is: the start or the end of a span, or the place of an
// element out of the flow.
type meetingKind uint8

const (
	spanOpens meetingKind = iota
	spanCloses
	placedThere
)

// meeting is something of no text before run: of is its span, or its anchor.
type meeting struct {
	kind    meetingKind
	of, run int
}

// begin notes the start of a span whose contents are gathered next, for hold.
func (c *inlineContent) begin() int {
	c.meetings = append(c.meetings, meeting{kind: spanOpens, run: len(c.runs)})

	return len(c.meetings) - 1
}

// oofOf is k's place in c's lines when k is out of flow inside it, nil otherwise.
func (c *inlineContent) oofOf(k *node) *inlineOOF {
	if c == nil {
		return nil
	}
	return c.oofs[k]
}

// textRun is one text node, its whitespace processed, or one atomic inline.
type textRun struct {
	box    *box.Box
	parent *box.Box
	st     *computed.Computed
	text   string
	atomic *atomicInline
	// span is the innermost span holding the run, -1 for none.
	span int
	// shift is how far below the baseline of the line last given to lineBox the run's
	// own stands, vertical-align's.
	shift float32
	// skip is how many characters of the node's text stand before the run's: its first
	// letter, which a ::first-letter box holds.
	skip int32
	// lineSt and lineText are the run's style and text on its block's first line.
	lineSt   *computed.Computed
	lineText string
}

// atomicInline is an inline-level box laid out on its own and placed in a line as one piece.
type atomicInline struct {
	node          *node
	margin        rect
	width, height float32
	baseline      float32
	overflow      overflowRect
}

// inlineSpan is an inline element: its box covers the fragments of the runs inside it, and
// its margin, border and padding take room at its start and end, as edge pieces.
type inlineSpan struct {
	box    *box.Box
	parent *box.Box
	runs   []int
	st     *computed.Computed
	// first and end are the runs [first, end) inside it; open and close its edge pieces.
	first, end  int
	open, close int
	// margin, border and padding are resolved against the containing block's width.
	margin, border, padding rect
	// up is the span holding this one, -1 for none.
	up int
	// shift is how far below the baseline of the line last given to lineBox the span's
	// own stands; line is that line's stamp, and extent what the span and all it holds
	// there take around its baseline.
	shift  float32
	line   int
	extent extent
	// holds is the stamp of the last line the span holds an atomic inline on.
	holds int
	// cut is set on a part of an element blocks cut. noStart and noEnd are set on one that
	// is not its first or not its last: it has no edge there, but where each part repeats them.
	cut            *cutInline
	noStart, noEnd bool
	// lineSt is the span's style on its block's first line, and lineMargin, lineBorder and
	// linePadding its edges there.
	lineSt                              *computed.Computed
	lineMargin, lineBorder, linePadding rect
}

type pieceKind uint8

const (
	word pieceKind = iota
	gap
	breakHere
	newline
	atomic
	// edge is a span's start (margin, border and padding on its left) or end; it sticks to
	// the content beside it.
	edge
	// emergency is a break between two graphemes of a word whose run has overflow-wrap:
	// taken only when the word fits no line whole. One between two runs has start set.
	emergency
	// marker is a summary's disclosure triangle and the space after it, first on its first
	// line and stuck to what follows.
	marker
	// anchor is where an out-of-flow element sits, zero wide; span is its index in anchors.
	anchor
	// tab is a tab of text that keeps it, as wide as it takes to reach the next tab stop.
	tab
	// softHyphen is a soft hyphen a line may break after, of no width but at the end of
	// a line, where it shows its hyphen, hyphen wide.
	softHyphen
)

// piece is a word, a space, a zero-width break opportunity, a forced break, an atomic
// inline, inside run, or a span's edge (span is its index in spans, and run a run beside it).
//
// A page has one for every word: its fields go from the largest to the smallest, which leaves
// no holes between them.
type piece struct {
	run  int
	text string
	span int
	// han is what text-spacing-trim and text-autospace do to a word, in its
	// width; nil for nothing.
	han *hanSpacing
	// room are the places in the text where a justified line takes room beside an ideograph,
	// by byte; of a box, 0 is the place before it and 1 the one after (spread.go).
	room []int

	width float32
	// at is where a word's or a gap's text starts in its run's, in characters.
	at int32
	// stop is a tab's distance between tab stops, none under tab-size: 0, and least
	// the room it takes at the least.
	stop, least float32
	// hyphen is a soft hyphen's width at a line's end; shows, below, marks the one that ends
	// the line it is shown in.
	hyphen float32
	// whole numbers the text Chrome shapes as one (shapingRuns) that the piece is in,
	// 0 where it cuts it.
	whole int32
	// cutStart is what a word's width gains shaped again without the text before it,
	// where a line starts at it (cuts). cutLater, below, says cutStart is to
	// be measured when a line starts at the piece, from shaped, its width amid its
	// neighbours before spacing; unmeasured says the cut left the piece to joinRuns.
	// split numbers the word cut into graphemes the piece is of, in splits, 0 for none:
	// what the piece gains at the ends of a line that breaks in it is measured there.
	cutStart float32
	shaped   float32
	split    int32

	kind  pieceKind
	start bool
	// repeated is set on a span's edge that a line repeats (withClones).
	repeated bool
	// level is its bidi embedding level: odd ones are shown right to left.
	level bidi.Level
	// base is the level of the paragraph the piece is in, set where the content reorders,
	// and closes marks a newline that ends one.
	base   bidi.Level
	closes bool
	// unspaced marks a gap whose first space starts the content's text, and so takes no
	// word-spacing.
	unspaced bool
	// wide marks an ideographic space a line may break after, and between a collapsible
	// space with one before it and one after it (widespace.go).
	wide, between bool
	// breaks marks a space that wraps nothing itself with one collapsed into it that does: a line
	// may break after it.
	breaks bool
	// still marks a space justify does not widen: a kept one hanging at its line's end,
	// or one of text-justify: none. bound marks a no-break space that it does widen, a
	// word of its own among those it holds together (nobreakspace.go).
	still, bound bool
	shows        bool
	cutLater     bool
	unmeasured   bool
	// ellipsis marks the "…" of a cut line, a word of no text: at is where it is cut.
	ellipsis bool
	// amid says joinRuns measured the piece amid its neighbours, and its cutStart with it.
	amid bool
	// ligated marks a space a ligature draws that starts the word before it, with text
	// of its run after it: no line breaks after it on a line the word starts
	// (ligatureOpens).
	ligated bool
}

const (
	zeroWidthSpace     = "\u200b"
	zeroWidthSpaceChar = '\u200b'
	softHyphenChar     = '\u00ad'
	// lineSeparator and paragraphSeparator end their line whatever the white space, as
	// UAX #14 breaks after them, where Chrome does not (decision 0242); a paragraph separator
	// also ends its bidi paragraph.
	lineSeparator      = '\u2028'
	paragraphSeparator = '\u2029'
)

// unshown drops from s the characters that take no room and show nothing: zero-width
// spaces, soft hyphens and the carriage returns of text that keeps them.
func unshown(s string) string {
	if !mayHide(s) || !strings.ContainsAny(s, zeroWidthSpace+string(softHyphenChar)+"\r") {
		return s
	}
	return strings.Map(func(r rune) rune {
		if r == softHyphenChar || string(r) == zeroWidthSpace || r == '\r' {
			return -1
		}
		return r
	}, s)
}

// mayHide reports whether s holds a byte of a character unshown drops: a carriage return,
// or the start of a character beyond ASCII.
func mayHide(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 || s[i] == '\r' {
			return true
		}
	}

	return false
}

// blanks turns the whitespace that collapses like a space into one.
var blanks = strings.NewReplacer("\t", " ", "\r", " ") //nolint:gochecknoglobals // a Replacer built once

// collapsedBlanks is text with the whitespace ws collapses turned into spaces: newlines too,
// unless ws is pre-line. A form feed is a character as any other there, and takes no room, as a
// carriage return, in text that keeps its spaces.
func collapsedBlanks(text string, ws computed.WhiteSpace) string {
	if !collapses(ws) {
		return strings.ReplaceAll(text, "\f", "\r")
	}
	text = blanks.Replace(text)
	if !ws.KeepsBreaks() {
		text = strings.ReplaceAll(text, "\n", " ")
	}
	return text
}

func collapses(ws computed.WhiteSpace) bool { return !ws.KeepsSpaces() }

func wraps(ws computed.WhiteSpace) bool { return ws.Wraps() }

func isAtomicDisplay(d computed.Display) bool {
	return d == computed.InlineBlock || d == computed.InlineFlex || d == computed.InlineGrid
}

// inlineOf gathers the inline content of items for owner, nil when it is only collapsible
// whitespace; listItem is the item whose marker stands inside it, first on its first
// line, nil for none.
func (t *tree) inlineOf(owner *node, items []item, listItem *node) *inlineContent {
	c := &inlineContent{owner: owner, unit: unitsPerPoint(t.fonts), line: firstLineOf(owner), height: none}
	t.gather(c, owner.box, items)
	if n := owner.box.Node; n != nil && dom.TagOf(n) == dom.Summary && owner.st.ListItem && markerOf(owner.st) != "" {
		c.marker = &box.Box{Kind: box.Marker, Node: n, Style: owner.st}
	} else if listItem != nil {
		if m, ok := t.markerOf(listItem); ok {
			c.mark, c.marker = &m, &box.Box{Kind: box.Marker, Node: listItem.box.Node, Style: m.st}
		}
	}
	visible := c.marker != nil || framedCut(items) || c.framed()
	for _, r := range c.runs {
		if r.atomic != nil || !collapses(r.st.WhiteSpace) || !collapsesAway(r.text) {
			visible = true
		}
	}
	if !visible && listItem == nil && outsideMarked(owner) {
		if m, ok := t.markerOf(owner); ok {
			c.mark, c.marker, c.outside = &m, &box.Box{Kind: box.Marker, Node: owner.box.Node, Style: m.st}, true
			visible = true
		}
	}
	c.placing = !visible && c.placesFromSpan()
	if !visible && !c.placing {
		return nil
	}
	for _, r := range c.runs {
		if r.atomic != nil {
			owner.kids = append(owner.kids, r.atomic.node)
		}
	}
	c.cut(t.fonts)
	c.clones = c.cloning()
	return c
}

// placesFromSpan reports a box out of the flow gathered in a positioned inline element.
func (c *inlineContent) placesFromSpan() bool {
	for _, a := range c.anchors {
		for b := a.parent; b != nil && b != c.owner.box; b = b.Parent {
			if b.Style.Position != computed.Static {
				return true
			}
		}
	}

	return false
}

// shows reports runs gathered that show something: an atomic inline or text that is not
// collapsible space alone.
func (c *inlineContent) shows() bool {
	for _, r := range c.runs {
		if r.atomic != nil || r.text != "" && (!collapses(r.st.WhiteSpace) || !collapsesAway(r.text)) {
			return true
		}
	}
	return false
}

// framed reports an inline element gathered with a margin, a border or a padding on its
// start or end: a line box holds it, text or none, as CSS 2 keeps a line for it.
func (c *inlineContent) framed() bool {
	for _, s := range c.spans {
		if !s.noStart && edgeRoom(s.st, true) || !s.noEnd && edgeRoom(s.st, false) {
			return true
		}
	}
	return false
}

// edgeRoom reports a margin, a padding or a border that is not 0 on the start of an
// inline of style st, or its end: its right first in right-to-left.
func edgeRoom(st *computed.Computed, start bool) bool {
	margin, padding, border := st.Margin.Left, st.Padding.Left, st.Border.Left
	if start == (st.Dir == computed.RTL) {
		margin, padding, border = st.Margin.Right, st.Padding.Right, st.Border.Right
	}
	return border != 0 || margin.Px != 0 || margin.Percent != 0 || padding.Px != 0 || padding.Percent != 0
}

// framedCut reports a part of an inline element blocks cut among items, or inside one,
// with a margin, a border or a padding on its edge: Chrome keeps a line for it, text or
// none.
func framedCut(items []item) bool {
	for _, it := range items {
		if it.cut == nil {
			continue
		}
		st := styleOf(it.element)
		if it.first && edgeRoom(st, true) || it.last && edgeRoom(st, false) || framedCut(it.inside) {
			return true
		}
	}
	return false
}

// standsWhole reports an inline element laid out as an inline-block on owner's lines: a
// picture, text to edit, a choice, a meter, a progress, or one of another writing mode than its line.
func standsWhole(e *dom.Node, st *computed.Computed, owner *node) bool {
	return pictured(e) || isField(e) || showsNothingItHolds(e) || st.Mode != frameOf(owner)
}

// isField reports an element that shows what it holds in place of its children: text to
// edit, a picture, or a choice, whose rows are inside it when it is a listbox. It never spreads over
// its line's boxes.
func isField(e *dom.Node) bool {
	does := dom.BehaviourOf(e)

	return does.EditsText() || does == dom.Choice || dom.ShowsItsPicture(e)
}

func (t *tree) gather(c *inlineContent, parent *box.Box, items []item) {
	for at := 0; at < len(items); at++ {
		it := items[at]
		if it.text != nil {
			t.gatherText(c, parent, it.text)
			continue
		}
		st := styleOf(it.element)
		if t.leftOut(it.element, st) {
			continue
		}
		if it.cut == nil && partOf(it.element) != computed.NoTablePart {
			at = t.gatherTable(c, parent, items, at) - 1
			continue
		}
		if st.Float != computed.FloatNone {
			// A float inside an inline element: its block container takes it from the
			// owner's kids and places it before this content, among the lines when
			// content stands before it.
			n := t.build(it.element, c.owner)
			c.owner.kids = append(c.owner.kids, n)
			n.inLines = nil
			if c.shows() {
				n.inLines = &lineFloat{node: n, run: len(c.runs)}
				c.lineFloats = append(c.lineFloats, n.inLines)
			}
			continue
		}
		if outOfFlow(st.Position) {
			t.gatherPlaced(c, parent, it.element)
			continue
		}
		if dom.TagOf(it.element) == dom.Br {
			t.lineBreak(c, parent, it.element, st)
			continue
		}
		if isAtomicDisplay(st.Display) || meterAsTablePart(it.element, st) ||
			st.Display == computed.Inline && standsWhole(it.element, st, c.owner) {
			n := t.build(it.element, c.owner)
			n.atomic = true
			c.runs = append(c.runs,
				&textRun{box: n.box, parent: parent, st: st, lineSt: st, span: -1, atomic: &atomicInline{node: n}})
			continue
		}
		if st.Ruby == computed.RubyRoot && it.cut == nil {
			t.gatherRuby(c, parent, it.element, st)
			continue
		}
		b := &box.Box{Kind: box.Element, Node: it.element, Style: st}
		inside := it.inside
		if it.cut != nil {
			it.cut.parts = append(it.cut.parts, b)
		} else {
			t.placeNodeless(it.element, b)
			inside = t.boxed(c.owner, it.element)
		}
		first, inner, begun := len(c.runs), len(c.spans), c.begin()
		t.gather(c, b, inside)
		mode := frameOf(c.owner)
		sliced := it.cut != nil && !st.ClonesDecoration
		s := &inlineSpan{box: b, parent: parent, st: t.turned(st, mode), first: first, end: len(c.runs), cut: it.cut,
			noStart: sliced && !it.first, noEnd: sliced && !it.last}
		s.lineSt = t.turned(c.lineStyle(it.element, st), mode)
		for i := first; i < len(c.runs); i++ {
			s.runs = append(s.runs, i)
		}
		c.hold(s, inner, begun)
	}
}

// gatherTable adds the anonymous inline table round the table parts from items[at], and
// is the index after them and the white space right after them, which makes no box as
// in Chrome.
func (t *tree) gatherTable(c *inlineContent, parent *box.Box, items []item, at int) int {
	parts, next := tableParts(items, at)
	n := t.anonymousInlineTable(c.owner, parent.Style, parts)
	c.runs = append(c.runs,
		&textRun{box: n.box, parent: parent, st: n.st, lineSt: n.st, span: -1, atomic: &atomicInline{node: n}})
	for next < len(items) && items[next].text != nil && droppedSpace(items[next].text) {
		next++
	}
	return next
}

// droppedSpace reports a text of collapsible white space alone.
func droppedSpace(text *dom.Node) bool {
	p := dom.DrawnIn(text)
	return isCollapsibleSpace(text.Text()) && (p == nil || collapses(styleOf(p).WhiteSpace))
}

// firstLineOf is the style of the first line of owner's block, nil where no
// ::first-line styles it.
func firstLineOf(owner *node) *computed.Computed {
	if ruby := rubyOfBase(owner); ruby != nil {
		return dom.Data(ruby).FirstLine()
	}
	e := owner.box.Node
	if e == nil && owner.parent != nil {
		e = owner.parent.box.Node
	}
	if e == nil || e.IsText() {
		return nil
	}
	return dom.Data(e).FirstLine()
}

// lineBack is the node of the box behind the first line of owner's block, nil for none.
func lineBack(owner *node) *dom.Node {
	e := owner.box.Node
	if e == nil && owner.parent != nil {
		e = owner.parent.box.Node
	}
	if e == nil || e.IsText() {
		return nil
	}
	return dom.Data(e).LineBack()
}

// lineStyle is the style on the first line of what e holds, of style st: the block's
// first line's for its own text, e's there inside it.
func (c *inlineContent) lineStyle(e *dom.Node, st *computed.Computed) *computed.Computed {
	if c.line == nil || e == nil {
		return st
	}
	if b := c.owner.box.Node; e == b || b == nil && c.owner.parent != nil && e == c.owner.parent.box.Node {
		return c.line
	}
	if s := dom.Data(e).FirstLine(); s != nil {
		return s
	}
	return st
}

// letterNode is the ::first-letter node that takes text's first letter, nil for none.
func letterNode(text *dom.Node) *dom.Node {
	g := dom.Data(text).Letter()
	if g == nil || dom.Data(g).Style == nil || dom.Data(g).Letter() != text {
		return nil
	}
	return g
}

// letterOf is the ::first-letter node that takes the first letter of text, which shows
// shown, and where the letter ends in shown, nil when none does.
func letterOf(text *dom.Node, shown string) (*dom.Node, int) {
	g := letterNode(text)
	if g == nil {
		return nil, 0
	}
	end := dom.Data(text).LetterEnd()
	if end > len(shown) || dom.ChildCount(g) != 1 || !strings.HasSuffix(shown[:end], dom.FirstChild(g).Text()) {
		return nil, 0
	}
	return g, end
}

// gatherPlaced adds e, an element out of the flow in the box parent: its place is where the
// lines get to.
func (t *tree) gatherPlaced(c *inlineContent, parent *box.Box, e *dom.Node) {
	n := t.build(e, c.owner)
	c.owner.kids = append(c.owner.kids, n)
	if c.oofs == nil {
		c.oofs = map[*node]*inlineOOF{}
	}
	c.oofs[n] = &inlineOOF{span: -1}

	c.meetings = append(c.meetings, meeting{
		kind: placedThere,
		of:   len(c.anchors),
		run:  len(c.runs),
	})
	c.anchors = append(c.anchors, anchorAt{
		node:   n,
		parent: parent,
		top:    parent == c.owner.box,
	})
}

// gatherText adds the run of text node n, after the ::first-letter box taking its
// first letter.
func (t *tree) gatherText(c *inlineContent, parent *box.Box, n *dom.Node) {
	st := c.owner.st
	if p := dom.DrawnIn(n); p != nil && p != c.owner.box.Node {
		st = styleOf(p)
	}
	text, skip := Translated(n, t.translate), int32(0)
	if g, end := letterOf(n, text); g != nil {
		t.gather(c, parent, []item{{element: g}})
		skip = int32(utf8.RuneCountInString(text[:end])) //nolint:gosec // a text node's length
		// a node of its letter alone keeps a run of no text, which selection finds it by
		text = text[end:]
	}
	b := &box.Box{Kind: box.TextRun, Node: n, Style: st}
	r := &textRun{box: b, parent: parent, st: st, span: -1, skip: skip, lineSt: st,
		text: shownText(text, st, dom.DrawnIn(n), &c.inWord)}
	if c.line != nil {
		r.lineSt = c.lineStyle(dom.DrawnIn(n), st)
		r.lineText = shownText(text, r.lineSt, dom.DrawnIn(n), &c.firstInWord)
	}
	c.runs = append(c.runs, r)
}

// hold adds span s, begun at that meeting, the spans gathered since inner and the runs in
// it that no span holds yet being its own.
func (c *inlineContent) hold(s *inlineSpan, inner, begun int) {
	k := len(c.spans)
	c.meetings[begun].of = k
	c.meetings = append(c.meetings, meeting{kind: spanCloses, of: k, run: len(c.runs)})
	s.up = -1
	for _, in := range c.spans[inner:] {
		if in.up < 0 {
			in.up = k
		}
	}
	for _, r := range c.runs[s.first:s.end] {
		if r.span < 0 {
			r.span = k
		}
	}
	c.spans = append(c.spans, s)
}

// lineBreak is a br: an inline box holding a line break that no white-space collapses.
func (t *tree) lineBreak(c *inlineContent, parent *box.Box, e *dom.Node, st *computed.Computed) {
	kept, ok := t.breakStyles[st]
	if !ok {
		pre := st.Clone()
		pre.WhiteSpace = computed.Pre
		kept = pre
		if t.breakStyles == nil {
			t.breakStyles = map[*computed.Computed]*computed.Computed{}
		}
		t.breakStyles[st] = kept
	}
	b := &box.Box{Kind: box.Element, Node: e, Style: st}
	t.placeNodeless(e, b)
	first, begun := len(c.runs), c.begin()
	c.runs = append(c.runs,
		&textRun{box: &box.Box{Kind: box.TextRun, Style: kept}, parent: b, st: kept, lineSt: kept, span: -1, text: "\n",
			lineText: "\n"})
	c.hold(&inlineSpan{box: b, parent: parent, st: st, lineSt: st, first: first, end: first + 1, runs: []int{first}},
		len(c.spans), begun)
}

// cut splits the runs into pieces: whitespace collapsed as each run's white-space says,
// across runs too, so one space separates two runs at most; each span's start and end are
// edge pieces around its runs.
func (c *inlineContent) cut(fonts box.Fonts) {
	c.pieces, c.broken, c.unbroken = slices.Grow(c.pieces[:0], c.piecesAbout()), nil, nil
	c.laid = nil
	c.fonts, c.ties = fonts, nil
	c.space = advance(fonts, c.owner.st, " ")
	afterSpace := true
	soft := c.softBreaks()
	levels := c.levels()
	c.reorders = levels != nil
	switch {
	case c.outside:
		c.pieces = append(c.pieces, piece{kind: marker})
	case c.mark != nil:
		c.pieces = append(c.pieces, piece{kind: marker, width: c.mark.insideWidth(fonts)})
	case c.marker != nil:
		c.pieces = append(c.pieces, piece{kind: marker, width: markerWidth(fonts, c.owner.st)})
	}
	next := c.meet(0, 0)
	for i, r := range c.runs {
		var lv []bidi.Level
		if levels != nil {
			lv = levels[i]
		}
		if r.atomic != nil {
			p := piece{kind: atomic, run: i}
			if lv != nil {
				p.level = lv[0]
			}
			c.pieces = append(c.pieces, p)
			afterSpace = false
			next = c.meet(next, i+1)
			continue
		}
		if r.st.Combine && r.st.Mode.Vertical() {
			// text-combine-upright: the run is one piece, set across one em of the line
			c.pieces = append(c.pieces, piece{kind: word, run: i, text: collapsedBlanks(r.text, r.st.WhiteSpace),
				width: r.st.Font.Size})
			afterSpace = false
		} else {
			afterSpace = c.cutRun(fonts, i, r, soft, afterSpace, lv)
		}
		next = c.meet(next, i+1)
	}
	c.joinRuns(fonts)
	c.spaceHan(fonts)
	if c.reorders {
		c.levelEdges()
	}
	if c.line != nil && !c.firstOn {
		c.cutFirst(fonts)
	}
}

// joinRuns measures again the words and spaces whose shaping reads the text of other
// runs. Where Chrome shapes their runs as one (shapingRuns), each is shaped as one with
// the text beside it, a ligature or a kerned pair across an element's edge the first
// element's, and in a face that shapes a space with its words (spaceTies) every word
// and space is. Elsewhere a word that starts or ends a run beside another run's letters
// is shaped between them: an Arabic word an element cuts joins across it, as Chrome
// shapes it with its paragraph's text as context.
func (c *inlineContent) joinRuns(fonts box.Fonts) {
	c.shapingRuns()
	wf, whole := fonts.(box.WholeFonts)
	cf, joins := fonts.(box.ContextFonts)
	run, runLength := -1, 0
	for k := range c.pieces {
		p := &c.pieces[k]
		if p.kind != word && p.kind != gap {
			continue
		}
		r := c.runs[p.run]
		if p.run != run {
			run, runLength = p.run, utf8.RuneCountInString(r.text)
		}
		text := unshown(p.text)
		if whole && c.amid(fonts, k) {
			lead, before := beside(c.pieces, k, -1, p.whole)
			trail, after := beside(c.pieces, k, 1, p.whole)
			w := wf.AdvanceAmid(c.fontOf(p), text, lead, trail, before, after)
			p.width = w + r.st.SpacingAfter(c.textBefore(k), text)
			p.unmeasured = false
			if p.unspaced {
				p.width -= r.st.WordGap()
			}
			// what the word gains starting a line is measured when one starts at it
			p.shaped, p.cutStart, p.cutLater = w, 0, p.kind == word && lead != ""
			p.amid = true
			c.markLigated(fonts, k, lead, trail, before, after)
			continue
		}
		if p.unmeasured {
			p.width = c.advanceOf(p, text) + r.st.SpacingAfter(c.textBefore(k), text)
			p.unmeasured = false
			if p.unspaced {
				p.width -= r.st.WordGap()
			}
		}
		if p.kind != word || !joins {
			continue
		}
		end := p.at + int32(utf8.RuneCountInString(p.text)) //nolint:gosec // a text node's length
		if p.at > 0 && int(end) < runLength {
			continue
		}
		before, after := c.around(p.run, p.at, end)
		if !shape.JoinsAcross(before, after) {
			continue
		}
		// The word's own run is in its width already: a grapheme of a word cut by
		// break-all is measured within it.
		rs := []rune(r.text)
		from, to := min(int(p.at), len(rs)), min(int(end), len(rs))
		own := cf.AdvanceIn(c.fontOf(p), text, string(rs[max(0, from-contextRunes):from]),
			string(rs[to:min(len(rs), to+contextRunes)]))
		p.width += cf.AdvanceIn(c.fontOf(p), text, before, after) - own
	}
}

// fontOf is the font piece p is measured in.
func (c *inlineContent) fontOf(p *piece) computed.Font {
	return shownFont(c.runs[p.run].st, p.level)
}

// shownFont is st's font for text at a bidi level, an odd one shown from
// its last character to its first.
func shownFont(st *computed.Computed, level bidi.Level) computed.Font {
	font := st.Font
	font.Backwards = level%2 == 1

	return font
}

// advanceOf is advance for the text of piece p.
func (c *inlineContent) advanceOf(p *piece, text string) float32 {
	st := c.runs[p.run].st
	if st.Stands() {
		return advance(c.fonts, st, text)
	}

	return c.fonts.Advance(c.fontOf(p), text)
}

// markLigated marks space k, shaped between lead and trail, ligated where a ligature
// that starts the word before it draws it and the text after it is of its run: Chrome
// breaks no line inside a ligature that opens it, but where an element's text ends.
func (c *inlineContent) markLigated(fonts box.Fonts, k int, lead, trail, before, after string) {
	p := &c.pieces[k]
	cf, ok := fonts.(box.CaretFonts)
	if !ok || p.kind != gap || lead == "" {
		return
	}
	next := k + 1
	for next < len(c.pieces) && c.pieces[next].kind != word && c.pieces[next].kind != gap {
		next++
	}
	if next == len(c.pieces) || c.pieces[next].run != p.run {
		return
	}
	if _, starts := cf.Carets(c.fontOf(p), unshown(p.text), lead, trail, before, after); starts[0] {
		return
	}
	prev := k - 1
	for prev >= 0 && c.pieces[prev].kind != word && c.pieces[prev].kind != gap {
		prev--
	}
	if prev < 0 || c.pieces[prev].kind != word || c.pieces[prev].whole != p.whole {
		return
	}
	w := c.pieces[prev]
	wLead, wBefore := beside(c.pieces, prev, -1, w.whole)
	wTrail, wAfter := beside(c.pieces, prev, 1, w.whole)
	_, starts := cf.Carets(c.fontOf(&w), unshown(w.text), wLead, wTrail, wBefore, wAfter)
	p.ligated = !slices.Contains(starts[1:len(starts)-1], true)
}

// shapingRuns numbers the pieces Chrome shapes as one text in whole: the words and
// spaces of runs of one font description and one bidi level, across lines, between the
// edges of elements that take no room and keep the baseline (CSS Text's boundary
// shaping), with the break opportunities and anchors among them. A piece that cuts such
// a text, an atomic inline, a newline, a tab, takes 0, as text of a vertical line whose
// characters may stand does: Chrome shapes it element by element.
func (c *inlineContent) shapingRuns() {
	var n int32
	var last *computed.Computed
	var level bidi.Level
	var lang string
	open, run := false, -1
	for k := range c.pieces {
		p := &c.pieces[k]
		p.whole = 0
		switch p.kind {
		case word, gap:
			st := c.runs[p.run].st
			if st.Stands() {
				open = false
				continue
			}
			was := lang
			if p.run != run {
				run, lang = p.run, languageOf(c.runs[p.run].box.Node)
			}
			if !open || p.level != level || !sameShaping(last, st) || lang != was {
				n++
			}
			open, last, level = true, st, p.level
			p.whole = n
		case edge:
			if c.cutsShaping(p) {
				open = false
			} else if open {
				p.whole = n
			}
		case breakHere, emergency, anchor, softHyphen:
			if open {
				p.whole = n
			}
		case newline, atomic, marker, tab:
			open = false
		}
	}
	c.leaveEndSpaces()
}

// leaveEndSpaces takes the spaces that collapse at the content's end and before a forced
// break out of the text shaped as one: Chrome removes them before it shapes, so the word
// they follow is not kerned with them.
func (c *inlineContent) leaveEndSpaces() {
	atEnd := true
	for k := len(c.pieces) - 1; k >= 0; k-- {
		p := &c.pieces[k]
		switch p.kind {
		case newline:
			atEnd = true
		case word, atomic, marker, tab:
			atEnd = false
		case gap:
			if !atEnd || !collapses(c.runs[p.run].st.WhiteSpace) || p.wide {
				atEnd = false
				continue
			}
			p.whole = 0
		case edge, breakHere, emergency, anchor, softHyphen:
		}
	}
}

// sameShaping reports whether Chrome shapes text of styles a and b as one: of one font,
// letter-spacing, word-spacing, text-rendering and -webkit-font-smoothing.
func sameShaping(a, b *computed.Computed) bool {
	return a == b || a.Font.Equal(b.Font) && a.LetterSpacing == b.LetterSpacing && a.WordSpacing == b.WordSpacing &&
		a.TextRendering == b.TextRendering && a.PixelText == b.PixelText && a.ExactText == b.ExactText &&
		a.SubpixelText == b.SubpixelText
}

// languageOf is the language of text node n, which Chrome's font description holds: what
// the nearest element holding it that says one is in, else the Document's.
func languageOf(n *dom.Node) string {
	if n == nil {
		return ""
	}
	for p := dom.DrawnIn(n); p != nil; p = dom.DrawnIn(p) {
		if v, ok := dom.LangAttr(p); ok {
			return v
		}
		if dom.DrawnIn(p) == nil {
			return dom.Data(p).Language()
		}
	}
	return ""
}

// cutsShaping reports whether edge p of a span cuts the text Chrome shapes as one: it
// takes room, by a margin, a border or padding on its side, or the span stands off the
// baseline.
func (c *inlineContent) cutsShaping(p *piece) bool {
	sp := c.spans[p.span]
	st := sp.st
	if st.VerticalAlign != computed.AlignBaselineText {
		return true
	}
	if p.start && sp.noStart || !p.start && sp.noEnd {
		return false
	}
	if p.start == (st.Dir == computed.RTL) {
		return room(st.Margin.Right) || room(st.Padding.Right) || st.Border.Right != 0
	}
	return room(st.Margin.Left) || room(st.Padding.Left) || st.Border.Left != 0
}

// room reports whether a margin or padding of l takes room, or may.
func room(l computed.Length) bool {
	return l.At(0) != 0 || l.At(1000) != 0
}

// amid reports whether piece k is shaped as one with the text beside it: another run's
// in the text Chrome shapes as one with it, or its own where its face shapes a space with
// the words beside it.
func (c *inlineContent) amid(fonts box.Fonts, k int) bool {
	p := c.pieces[k]
	if p.whole == 0 {
		return false
	}
	tied := c.tied(fonts, c.runs[p.run].st)
	for _, dir := range [2]int{-1, 1} {
		for j := k + dir; j >= 0 && j < len(c.pieces) && c.pieces[j].whole == p.whole; j += dir {
			if q := c.pieces[j]; q.kind == word || q.kind == gap {
				if tied || q.run != p.run {
					return true
				}
				break
			}
		}
	}
	return false
}

// measure gives a word or a gap its width, unless fonts tie st's spaces to their words:
// joinRuns then measures it amid its neighbours.
func (c *inlineContent) measure(fonts box.Fonts, st *computed.Computed, p *piece) {
	switch {
	case p.kind != word && p.kind != gap:
	case c.tied(fonts, st):
		p.unmeasured = true
	default:
		p.width = advance(fonts, st, unshown(p.text)) + st.SpacingAfter(c.textBefore(len(c.pieces)), unshown(p.text))
	}
	c.unspace(p, st)
}

// tied reports whether fonts shape a space of st's font with the words round it, so that
// every word and space of st is measured amid its neighbours: remembered by style.
func (c *inlineContent) tied(fonts box.Fonts, st *computed.Computed) bool {
	if tied, ok := c.ties[st]; ok {
		return tied
	}
	_, whole := fonts.(box.WholeFonts)
	t, can := fonts.(spaceTies)
	tied := whole && can && t.SpaceTies(st.Font)
	if c.ties == nil {
		c.ties = map[*computed.Computed]bool{}
	}
	c.ties[st] = tied

	return tied
}

// beside is the text of the pieces before piece k (dir -1) or after it (dir 1), as much
// as shaping reads: that of the text numbered whole, which shapes as one with it, and
// the rest round it, an atomic inline standing as an object replacement character, up
// to a newline.
func beside(ps []piece, k, dir int, whole int32) (string, string) {
	return besideBy(ps, k, dir, dir, whole)
}

// besideShown is beside for a line's pieces as shown, k one of a fragment shown right
// to left when rtl: the text before it is then on its right. Where nothing is shaped as
// one with the fragment on that side, it hands back nothing at all: a fragment's text
// is read beyond its shaping only along what it is shaped with.
func besideShown(ps []piece, k, dir int, whole int32, rtl bool) (string, string) {
	step := dir
	if rtl {
		step = -dir
	}
	var shaped, round besideRunes
	ns, nr := besideInto(ps, k, step, dir, whole, &shaped, &round)
	if ns == 0 {
		return "", ""
	}

	return string(shaped[:ns]), string(round[:nr])
}

// besideBy is beside walking the pieces from k by step: the text before k where dir is
// -1, after it where 1.
func besideBy(ps []piece, k, step, dir int, whole int32) (string, string) {
	var shaped, round besideRunes
	ns, nr := besideInto(ps, k, step, dir, whole, &shaped, &round)

	return string(shaped[:ns]), string(round[:nr])
}

// besideRunes holds the characters beside a piece on one side, as many as shaping reads.
type besideRunes [contextRunes]rune

// besideInto is besideBy writing the characters into shaped and round in the text's
// order, and telling how many each has: no copy of the pieces is made.
func besideInto(ps []piece, k, step, dir int, whole int32, shaped, round *besideRunes) (int, int) {
	ns, nr := 0, 0
	in := true
	take := func(r rune) {
		if in && ns < contextRunes {
			shaped[ns] = r
			ns++
			return
		}
		in = false
		if nr < contextRunes {
			round[nr] = r
			nr++
		}
	}
	for j := k + step; j >= 0 && j < len(ps) && nr < contextRunes; j += step {
		q := ps[j]
		if q.kind == newline {
			break
		}
		if q.whole != whole {
			in = false
		}
		switch q.kind {
		case word, gap:
			shownRunes(q.text, dir, take)
		case atomic:
			take('\uFFFC')
		case breakHere, emergency, anchor, softHyphen, edge, marker, tab, newline:
		}
	}
	if dir < 0 {
		slices.Reverse(shaped[:ns])
		slices.Reverse(round[:nr])
	}

	return ns, nr
}

// shownRunes hands each shown character of s to take, from its start where dir is 1,
// from its end where -1; the characters unshown drops are passed over.
func shownRunes(s string, dir int, take func(rune)) {
	for len(s) > 0 {
		var r rune
		var n int
		if dir < 0 {
			r, n = utf8.DecodeLastRuneInString(s)
			s = s[:len(s)-n]
		} else {
			r, n = utf8.DecodeRuneInString(s)
			s = s[n:]
		}
		if r == softHyphenChar || r == zeroWidthSpaceChar || r == '\r' {
			continue
		}
		take(r)
	}
}

// contextRunes is how many characters of the text on either side of a
// run its shaping reads.
const contextRunes = 5

// around is the text of the content before the characters from from to
// to of run i and after them, as much as shaping reads, where a letter
// at their edge joins with it as Arabic letters do; nothing where none
// does, which shaping reads nothing of. An atomic inline stands as an
// object replacement character, which joins nothing.
func (c *inlineContent) around(i int, from, to int32) (string, string) {
	var before, after [contextRunes]rune
	nb := 0
	for k := i; k >= 0 && nb < contextRunes; k-- {
		text := c.runText(k)
		if k == i {
			text = text[:c.place.find(text, int(from))]
		}
		for len(text) > 0 && nb < contextRunes {
			r, n := utf8.DecodeLastRuneInString(text)
			nb++
			before[contextRunes-nb] = r
			text = text[:len(text)-n]
		}
	}
	na := 0
	for k := i; k < len(c.runs) && na < contextRunes; k++ {
		text := c.runText(k)
		if k == i {
			text = text[c.place.find(text, int(to)):]
		}
		for len(text) > 0 && na < contextRunes {
			r, n := utf8.DecodeRuneInString(text)
			after[na] = r
			na++
			text = text[n:]
		}
	}
	beforeRunes, afterRunes := before[contextRunes-nb:], after[:na]
	if !shape.JoinsAcrossRunes(beforeRunes, afterRunes) {
		return "", ""
	}

	return string(beforeRunes), string(afterRunes)
}

// runText is the text of run k as shaping reads it: an atomic inline stands as an
// object replacement character.
func (c *inlineContent) runText(k int) string {
	if c.runs[k].atomic != nil {
		return "\uFFFC"
	}

	return c.runs[k].text
}

// cutFirst cuts the runs again as the first line has them, into firstPieces: the same
// pieces in its styles. Where its text cuts otherwise, the first line takes the runs'
// own styles.
func (c *inlineContent) cutFirst(fonts box.Fonts) {
	own := c.pieces
	c.pieces = nil
	c.swapStyles()
	c.firstOn = true
	c.cut(fonts)
	c.firstOn = false
	c.swapStyles()
	c.pieces, c.firstPieces = own, c.pieces
	same := len(own) == len(c.firstPieces)
	for i := 0; same && i < len(own); i++ {
		same = own[i].kind == c.firstPieces[i].kind && own[i].run == c.firstPieces[i].run
	}
	if !same {
		c.firstPieces = nil
	}
}

// useFirst has the content stand as its first line (on) or as the others, and reports
// how it stood: the pieces measured in the first line's styles and each run's and
// span's style there in place of their own.
func (c *inlineContent) useFirst(on bool) bool {
	was := c.firstOn
	if on == was || c.firstPieces == nil || on && c.pastFirst() {
		return was
	}
	c.firstOn = on
	c.pieces, c.firstPieces = c.firstPieces, c.pieces
	c.swapStyles()
	return was
}

func (c *inlineContent) swapStyles() {
	for _, r := range c.runs {
		r.st, r.lineSt = r.lineSt, r.st
		if r.atomic == nil {
			r.text, r.lineText = r.lineText, r.text
		}
	}
	for _, sp := range c.spans {
		sp.st, sp.lineSt = sp.lineSt, sp.st
		sp.margin, sp.lineMargin = sp.lineMargin, sp.margin
		sp.border, sp.lineBorder = sp.lineBorder, sp.border
		sp.padding, sp.linePadding = sp.linePadding, sp.padding
	}
}

// hasFirst reports whether the content's first line is its block's styled by a
// ::first-line.
func (c *inlineContent) hasFirst() bool {
	apart := c.unindented && rubyOfBase(c.owner) == nil // a base stands under its annotation, on the ruby's line

	return c.firstPieces != nil && !apart && !c.pastFirst()
}

// rootStyle is the style of the line's own box: the owner's, or its first line's.
func (c *inlineContent) rootStyle() *computed.Computed { return c.rootStyleOn(c.firstOn) }

// rootStyleOn is rootStyle of the block's first line, where a ::first-line styles it, or of
// another.
func (c *inlineContent) rootStyleOn(first bool) *computed.Computed {
	if first && c.line != nil {
		return c.line
	}
	if c.field != nil {
		return c.field
	}
	return c.owner.st
}

// unspace takes word-spacing off gap p when its first space starts the content's text.
func (c *inlineContent) unspace(p *piece, st *computed.Computed) {
	if p.kind == gap && p.text[0] == ' ' && st.WordGap() != 0 && c.first() {
		p.width -= st.WordGap()
		p.unspaced = true
	}
}

// first reports whether the next piece starts the text of content whose block collapses
// its spaces: Chrome adds no word-spacing to a space an element inside keeps there, where
// a block keeping its own spaces widens it as any other.
func (c *inlineContent) first() bool {
	if !collapses(c.owner.st.WhiteSpace) {
		return false
	}
	for _, p := range c.pieces {
		switch p.kind {
		case word, gap, newline, atomic, marker, tab:
			return false
		case breakHere, edge, emergency, anchor, softHyphen:
		}
	}
	return true
}

// addText adds p, a word or a space of a run's text, measured: a word whose text breaks
// between any two graphemes as the pieces they are.
func (c *inlineContent) addText(fonts box.Fonts, p piece) {
	st := c.runs[p.run].st
	binds := p.kind == word && c.widensNoBreakSpaces(st) && strings.Contains(p.text, noBreakSpace)
	if p.kind == word && wraps(st.WhiteSpace) && splitsWords(st) {
		first := len(c.pieces)
		c.graphemes(fonts, st, p.run, p.text, p.at, p.level)
		if binds {
			markBound(c.pieces[first:])
		}
		return
	}
	if binds {
		c.addBound(fonts, st, p)
		return
	}

	c.measure(fonts, st, &p)
	p.still = p.kind == gap && st.Justify == computed.JustifyNone
	if p.kind == gap && p.text == ideographicSpace {
		c.joinWide()
		p.still = p.still || st.Justify == computed.JustifyInterWord // it parts no words
		p.wide = true
	}
	c.pieces = append(c.pieces, p)
}

// cutRun cuts run i's text into pieces, afterSpace saying whether a collapsible space
// came last before it, and reports the same after it. levels are its characters' bidi
// levels, nil for none: a word is cut where they change, its parts glued.
func (c *inlineContent) cutRun(fonts box.Fonts, i int, r *textRun, soft []map[int]bool, afterSpace bool,
	levels []bidi.Level) bool {
	ws := r.st.WhiteSpace
	defer c.tieSpaces(fonts, r.st, len(c.pieces))
	var b strings.Builder
	// n counts the characters read, and from is where the text in b starts; level is the
	// level of the character read last.
	var n, from int32
	var level bidi.Level
	emit := func(kind pieceKind) {
		if b.Len() == 0 && kind == word {
			return
		}
		read := piece{kind: kind, run: i, text: b.String(), at: from, level: level}
		b.Reset()
		c.addText(fonts, read)
	}
	removed := c.removedBreaks(i)
	shown := collapsedBlanks(r.text, ws)
	for at, ch := range shown {
		turned := levels != nil && levels[n] != level
		if turned {
			emit(word)
			level = levels[n]
		}
		if b.Len() == 0 {
			from = n
		}
		n++
		if inWord := b.Len() > 0; c.softBreakAt(soft[i], r, at, ch, inWord) {
			if inWord {
				emit(word)
				from = n - 1
			}
			c.breakBetween(i, inWord, level)
		} else {
			c.splitAt(i, n == 1, turned, ch, level)
		}
		switch {
		case removed[at]:
		case ch == '\n' || ch == '\t' || ch == lineSeparator || ch == paragraphSeparator:
			emit(word)
			c.splitBeforeSpace(i, ch, level)
			afterSpace = c.control(fonts, r.st, i, n-1, ch, level)
		case ch == ' ' || string(ch) == ideographicSpace && c.breaksAfterWide(shown, soft, i, at):
			emit(word)
			if ch == ' ' && collapses(ws) && afterSpace {
				c.breaksAtLastSpace(ws)
				continue
			}
			c.splitBeforeSpace(i, ch, level)
			from = n - 1
			b.WriteRune(ch)
			emit(gap)
			afterSpace = ch == ' ' && collapses(ws)
		case string(ch) == zeroWidthSpace || ch == softHyphenChar && r.st.Hyphens != computed.HyphensNone:
			emit(word)
			// a space after it follows no space: the spaces round it never collapse
			c.pieces, afterSpace = append(c.pieces, breakAt(fonts, r.st, ch, i, n-1, level)), false
		default:
			b.WriteRune(ch)
			afterSpace = false
		}
	}
	emit(word)
	return afterSpace
}

// breakBetween lets a line break in run i's text where it goes on, inWord, or where it
// starts, before the start edges it opens.
func (c *inlineContent) breakBetween(i int, inWord bool, level bidi.Level) {
	p := piece{kind: breakHere, run: i, level: level}
	if inWord {
		c.pieces = append(c.pieces, p)
		return
	}

	c.breakBeforeEdges(i, p)
}

// splitWhereTurned lets a line break inside a word of run i cut where its bidi level
// becomes level, before character next, as graphemes does between two others.
func (c *inlineContent) splitWhereTurned(i int, next rune, level bidi.Level) {
	st := c.runs[i].st
	k := len(c.pieces) - 1
	inWord := k >= 0 && c.pieces[k].kind == word && c.pieces[k].run == i
	if !inWord || !wraps(st.WhiteSpace) || unicode.IsSpace(next) || unicode.Is(unicode.Cf, next) {
		return
	}

	p := piece{kind: emergency, run: i, level: level}
	last := c.pieces[k].text
	switch {
	case st.LineBreak == computed.LineBreakAnywhere,
		st.WordBreak == computed.BreakAll && breaksAll(last, string(next), st.Strictness):
		p.kind = breakHere
	case !st.WrapsAnywhere():
		return
	}
	c.pieces = append(c.pieces, p)
}

// softBreakAt reports whether a line breaks before character ch at byte at of run r's
// text where it is no space: inside a word, when inWord, or right after a word.
func (c *inlineContent) softBreakAt(soft map[int]bool, r *textRun, at int, ch rune, inWord bool) bool {
	if ch == ' ' || ch == '\n' || string(ch) == zeroWidthSpace ||
		!soft[at] && (at != 0 || !c.breaksAllBefore(collapsedBlanks(r.text, r.st.WhiteSpace))) {
		return false
	}
	return inWord || c.wordBefore() >= 0
}

// splitAt adds the emergency break character ch of run i, of the bidi level, may stand
// after where no line breaks before it: at the run's start (first), or where the text
// turned to another direction.
func (c *inlineContent) splitAt(i int, first, turned bool, ch rune, level bidi.Level) {
	switch {
	case first && c.splitsBefore(i, ch):
		c.breakBeforeEdges(i, piece{kind: emergency, run: i, level: level, start: true})
	case turned:
		c.splitWhereTurned(i, ch, level)
	}
}

// breakBeforeEdges adds break p, where run i's text starts, before the start edges of the
// elements run i opens: they go with its text to the line it begins, as Chrome's do.
func (c *inlineContent) breakBeforeEdges(i int, p piece) {
	k := len(c.pieces)
	for k > 0 && c.edgeAt(k-1, true) && c.spans[c.pieces[k-1].span].first == i {
		k--
	}
	c.pieces = slices.Insert(c.pieces, k, p)
	for _, s := range c.spans {
		if s.first == i && s.open >= k {
			s.open++
		}
	}
}

// breakAt is the piece a zero-width space or a soft hyphen ch of run i, of style st,
// at character at, makes.
func breakAt(fonts box.Fonts, st *computed.Computed, ch rune, i int, at int32, level bidi.Level) piece {
	if ch == softHyphenChar {
		return piece{kind: softHyphen, run: i, at: at, level: level, hyphen: hyphenWidth(fonts, st)}
	}
	return piece{kind: breakHere, run: i, text: zeroWidthSpace, level: level}
}

// spaceTies is fonts that know whether a face shapes a space with the words beside it
// (fonts.Set.SpaceTies).
type spaceTies interface {
	SpaceTies(f computed.Font) bool
}

// tieSpaces gives the pieces of a run from first on the kerning across its spaces where
// st's face kerns or joins a space with its words, as Chrome shapes the run whole: a
// word takes its kerning with the space after it, a space its kerning with the word
// after it.
func (c *inlineContent) tieSpaces(fonts box.Fonts, st *computed.Computed, first int) {
	if _, whole := fonts.(box.WholeFonts); whole || st.Stands() {
		return
	}
	if t, ok := fonts.(spaceTies); !ok || !t.SpaceTies(st.Font) {
		return
	}
	space := fonts.Advance(st.Font, " ")
	ps := c.pieces
	for k := first; k < len(ps); k++ {
		if ps[k].kind != gap || ps[k].text != " " {
			continue
		}
		if k > first && ps[k-1].kind == word && ps[k-1].run == ps[k].run {
			w := ps[k-1].text
			ps[k-1].width += fonts.Advance(st.Font, w+" ") - fonts.Advance(st.Font, w) - space
		}
		if k+1 < len(ps) && ps[k+1].kind == word && ps[k+1].run == ps[k].run {
			w := ps[k+1].text
			ps[k].width += fonts.Advance(st.Font, " "+w) - fonts.Advance(st.Font, w) - space
		}
	}
}

// splitsWords reports whether st's text may break inside a word: by overflow-wrap,
// word-break or line-break.
func splitsWords(st *computed.Computed) bool {
	return st.WrapsAnywhere() || st.WordBreak == computed.BreakAll || st.LineBreak == computed.LineBreakAnywhere
}

// control adds the tab ch of run i at character at, or the forced break of a newline or a
// line or paragraph separator, and reports whether a collapsible space after it is
// dropped: after a break.
func (c *inlineContent) control(fonts box.Fonts, st *computed.Computed, i int, at int32, ch rune,
	level bidi.Level) bool {
	if ch != '\t' {
		c.pieces = append(c.pieces, piece{kind: newline, run: i, level: level, closes: ch != lineSeparator})
		return true
	}
	space := advance(fonts, st, " ")
	c.pieces = append(c.pieces, piece{kind: tab, run: i, at: at, level: level, stop: st.TabStop(space), least: space / 2})
	return false
}

// anchorAt adds the piece of anchor k, beside run, and notes the span that holds it.
func (c *inlineContent) anchorAt(k, run int) {
	o := c.oofs[c.anchors[k].node]
	o.span = slices.IndexFunc(c.spans, func(s *inlineSpan) bool { return s.box == c.anchors[k].parent })
	c.pieces = append(c.pieces, piece{kind: anchor, run: run, span: k})
}

// graphemes adds word s of run i, at bidi level level, as one piece per grapheme, each
// measured as the growth of the word's advance so that they add up to it, a pair's kerning
// its first's where fonts places carets. Between two, a line breaks where word-break:
// break-all or line-break: anywhere let it, else in an emergency where overflow-wrap
// does; two graphemes with neither, or that a ligature draws, stay one piece. A line
// that breaks between two shapes their ends again, as Chrome does (splitStart, cutEndOf).
func (c *inlineContent) graphemes(fonts box.Fonts, st *computed.Computed, i int, s string, from int32,
	level bidi.Level) {
	var xs []float32
	var starts []bool
	cf, carets := fonts.(box.CaretFonts)
	if carets = carets && !st.Stands() && unshown(s) == s; carets {
		xs, starts = cf.Carets(shownFont(st, level), s, "", "", "", "")
	}
	first := len(c.pieces)
	spaced := spacedEnds(c.textBefore(first), s)
	rest, state := s, -1
	var g, last string
	prev := float32(0)
	n := 0
	for at := 0; len(rest) > 0; {
		g, rest, _, state = uniseg.FirstGraphemeClusterInString(rest, state)
		at += len(g)
		start := n
		n += utf8.RuneCountInString(g)
		var w float32
		if carets {
			w = xs[n] - xs[start] + st.SpacingOf(g, spaced[at])
		} else {
			adv := advance(fonts, st, unshown(s[:at]))
			w = adv - prev + st.SpacingOf(unshown(g), spaced[at])
			prev = adv
		}
		switch {
		case at == len(g):
		case carets && !starts[start]:
			c.pieces[len(c.pieces)-1].text += g
			c.pieces[len(c.pieces)-1].width += w
			last = g
			from += int32(utf8.RuneCountInString(g)) //nolint:gosec // a text node's length
			continue
		case st.LineBreak == computed.LineBreakAnywhere || st.WordBreak == computed.BreakAll && breaksAll(last, g,
			st.Strictness):
			c.pieces = append(c.pieces, piece{kind: breakHere, run: i, level: level})
		case st.WrapsAnywhere():
			c.pieces = append(c.pieces, piece{kind: emergency, run: i, level: level})
		default:
			p := &c.pieces[len(c.pieces)-1]
			p.text += g
			p.width += w
			last = g
			from += int32(utf8.RuneCountInString(g)) //nolint:gosec // a text node's length
			continue
		}
		last = g
		c.pieces = append(c.pieces, piece{kind: word, run: i, text: g, width: w, at: from, level: level})
		from += int32(utf8.RuneCountInString(g)) //nolint:gosec // a text node's length
	}
	if _, ok := fonts.(box.WholeFonts); ok && carets {
		c.splitWord(s, xs, first)
	}
}

// textBefore is the text of the pieces before the k-th back to the last
// with a character of a script, whose script the digits and punctuation
// after it take: what letter-spacing follows reads it
// (style.Text.SpacingAfter).
func (c *inlineContent) textBefore(k int) string {
	for k--; k >= 0; k-- {
		if t := c.pieces[k].text; strings.ContainsFunc(t, func(r rune) bool { _, ok := shape.ScriptOf(r); return ok }) {
			return t
		}
	}
	return ""
}

// spacedEnds are the ends, in bytes, of the grapheme clusters of s after
// before that letter-spacing follows.
func spacedEnds(before, s string) map[int]bool {
	out := map[int]bool{}
	shape.EachSpaced(before, s, func(end int) { out[end] = true })
	return out
}

// breaksAll reports whether word-break: break-all breaks between the graphemes a and b,
// as Chrome breaks it: between two printable ASCII characters by its table, elsewhere by
// UAX #14 with letters and digits read as ideographs, before a hyphen after a letter or a
// digit, but never before a letter strictness s keeps off a line's start.
func breaksAll(a, b string, s computed.Strictness) bool {
	if len(a) > 0 && len(b) > 0 && printableASCII(a[len(a)-1]) && printableASCII(b[0]) {
		return tableBreak(&asciiBreaksAll, a[len(a)-1], b[0])
	}
	ra, _ := utf8.DecodeLastRuneInString(a)
	rb, _ := utf8.DecodeRuneInString(b)
	switch {
	case !letterLike(ra) && !letterLike(rb), startsNoLine(rb, s):
		return false
	case letterLike(ra) && rb == '-':
		return true
	}
	first := asIdeographs(a, s)
	seg, _, _, _ := uniseg.FirstLineSegmentInString(first+asIdeographs(b, s), -1)
	return len(seg) == len(first)
}

// asIdeographs is s with its letters and digits turned into an ideograph, which UAX #14
// breaks before and after, but those strictness keeps off a line's start.
func asIdeographs(s string, strictness computed.Strictness) string {
	return strings.Map(func(r rune) rune {
		if letterLike(r) && !startsNoLine(r, strictness) {
			return '\u4e00'
		}
		return r
	}, s)
}

func letterLike(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }

// hyphenText is the hyphen st's text shows where a line breaks at a soft hyphen:
// hyphenate-character's, else U+2010 where its face draws it and a hyphen-minus
// where not, as Chrome's.
func hyphenText(fonts box.Fonts, st *computed.Computed) string {
	if st.HyphenChosen {
		return st.HyphenChar
	}
	if f, ok := fonts.(box.FallbackFonts); ok {
		if _, other := f.FallbackMetrics(st.Font, "\u2010"); other {
			return "-"
		}
	}
	return "\u2010"
}

// hyphenWidth is the room hyphenText takes.
func hyphenWidth(fonts box.Fonts, st *computed.Computed) float32 {
	h := hyphenText(fonts, st)
	return advance(fonts, st, h) + st.Spacing(h)
}

// markerOf is the disclosure triangle list-style gives a ::marker, as
// Chrome's text for it: "" for none.
func markerOf(st *computed.Computed) string {
	switch st.ListStyle {
	case computed.ListDisclosureClosed:
		return "▸"
	case computed.ListDisclosureOpen:
		return "▾"
	case computed.ListDisc, computed.ListNone, computed.ListCircle, computed.ListSquare, computed.ListCounter,
		computed.ListString:
	}
	return ""
}

// markerWidth is a summary's ::marker, the triangle and a space in its font.
func markerWidth(fonts box.Fonts, st *computed.Computed) float32 {
	return fonts.Advance(st.Font, markerOf(st)+" ")
}

// wordBefore is the last piece when it is a word, edges aside, -1 otherwise.
func (c *inlineContent) wordBefore() int {
	for k := len(c.pieces) - 1; k >= 0; k-- {
		switch c.pieces[k].kind {
		case edge:
			continue
		case word:
			return k
		case gap, breakHere, newline, atomic, emergency, marker, anchor, tab, softHyphen:
		}
		return -1
	}
	return -1
}

// breaksAllBefore reports whether a line may break before text, which starts a run after
// a word, by the word-break: break-all of that word: a break between two elements follows
// the text before it, as Chrome's.
func (c *inlineContent) breaksAllBefore(text string) bool {
	k := c.wordBefore()
	if k < 0 {
		return false
	}
	st := c.runs[c.pieces[k].run].st
	if st.WordBreak != computed.BreakAll || !wraps(st.WhiteSpace) {
		return false
	}
	g, _, _, _ := uniseg.FirstGraphemeClusterInString(text, -1)
	return breaksAll(c.pieces[k].text, g, st.Strictness)
}

// piecesAbout is about how many pieces cut makes: a word and a gap round each space of
// the runs, and the spans' two edges, so the pieces grow once instead of doubling.
func (c *inlineContent) piecesAbout() int {
	n := 2 * len(c.spans)
	for _, r := range c.runs {
		n += 2*strings.Count(r.text, " ") + 2
	}

	return n
}

// meet adds the pieces of what stands between two runs, from meeting next on up to run i:
// the edges of spans and the anchors of elements out of the flow, in the document's order.
// It gives the meeting after them. Where there is no run, an edge is of run -1.
func (c *inlineContent) meet(next, i int) int {
	last := len(c.runs) - 1
	for ; next < len(c.meetings) && c.meetings[next].run <= i; next++ {
		m := c.meetings[next]
		if m.kind == placedThere {
			c.anchorAt(m.of, max(min(i, last), 0))
			continue
		}

		s := c.spans[m.of]
		p := piece{kind: edge, run: min(i, last), span: m.of, start: m.kind == spanOpens}
		if m.kind == spanOpens {
			s.open = len(c.pieces)
		} else {
			s.close = len(c.pieces)
			if s.first < s.end {
				p.run = i - 1
			}
		}
		c.pieces = append(c.pieces, p)
	}

	return next
}

// runOf is the run byte pos of the runs' text read as one falls in, the runs starting at
// starts (ascending): the last that starts at or before it.
func runOf(starts []int, pos int) int {
	after := sort.SearchInts(starts, pos+1)

	return max(after-1, 0)
}

// softBreaks finds UAX #14's line break opportunities inside words, run by run: soft[i][at]
// is set when a line may break before byte at of run i's text. The runs are read as one text,
// atoms as U+FFFC, so the rules see across run boundaries; breaks at spaces and newlines are
// cut's own, and those between the words of a script written without spaces are of the lists the
// program carries (package wordlist). As in Chrome, two printable ASCII characters break by its table instead, and
// no word breaks after a carriage return.
func (c *inlineContent) softBreaks() []map[int]bool {
	var all, classes strings.Builder
	starts := make([]int, len(c.runs))
	classed := false
	own, first := c.strictnesses()
	for i, r := range c.runs {
		starts[i] = all.Len()
		if r.atomic != nil {
			all.WriteString("\uFFFC")
			classes.WriteString("\uFFFC")
		} else {
			all.WriteString(r.text)
			classed = writeStrict(&classes, r.text, own[i], first[i]) || classed
		}
	}
	soft := make([]map[int]bool, len(c.runs))
	text, classedText := all.String(), all.String()
	if classed {
		classedText = classes.String()
	}
	runAt := func(pos int) int { return runOf(starts, pos) }
	mark := func(pos int) {
		k := runAt(pos)
		if soft[k] == nil {
			soft[k] = map[int]bool{}
		}
		soft[k][pos-starts[k]] = true
	}
	rest, pos, state := classedText, 0, -1
	run := 0
	for len(rest) > 0 {
		var seg string
		seg, rest, _, state = uniseg.FirstLineSegmentInString(rest, state)
		pos += len(seg)
		if len(rest) == 0 {
			break
		}
		for run+1 < len(c.runs) && starts[run+1] <= pos {
			run++
		}
		if asciiPair(text, pos) {
			continue
		}
		if c.runs[run].atomic != nil || c.runs[run].st.WordBreak == computed.KeepAll && keeps(text[:pos], rest) {
			continue
		}
		if r, _ := utf8.DecodeLastRuneInString(text[:pos]); r == softHyphenChar && c.hyphensOff(starts, pos-1) ||
			r == '\r' {
			continue
		}
		mark(pos)
	}
	add := func(pos int) {
		if k := runAt(pos); c.runs[k].atomic == nil && c.runs[k].st.WordBreak != computed.KeepAll {
			mark(pos)
		}
	}
	asciiBreaksIn(text, mark)
	quoteBreaks(text, add)
	wordlist.BreaksIn(text, func(pos int) {
		if c.runs[runAt(pos)].atomic == nil {
			mark(pos) // under keep-all too, as in Chrome
		}
	})
	c.anywhereEnds(add, starts)
	looseBreaks(text, classedText, func(pos int) computed.Strictness {
		k := runAt(pos)
		if pos == starts[k] {
			return first[k]
		}
		return own[k]
	}, add, func(pos int) {
		k := runAt(pos)
		delete(soft[k], pos-starts[k])
	})
	return soft
}

// hyphensOff reports whether the text at byte at of the runs, which start at starts,
// has hyphens: none: its soft hyphens break nothing.
func (c *inlineContent) hyphensOff(starts []int, at int) bool {
	i := 0
	for i+1 < len(starts) && starts[i+1] <= at {
		i++
	}
	return c.runs[i].atomic == nil && c.runs[i].st.Hyphens == computed.HyphensNone
}

// keeps reports whether word-break: keep-all keeps the break between before and after:
// one between two letters or digits, ideographs included.
func keeps(before, after string) bool {
	a, _ := utf8.DecodeLastRuneInString(before)
	b, _ := utf8.DecodeRuneInString(after)
	return letterLike(a) && letterLike(b)
}

// fills reports whether an atomic inline is a picture that takes the width it is given.
func (c *inlineContent) fills() bool {
	for i := range c.runs {
		if a := c.runs[i].atomic; a != nil && a.node.fills() {
			return true
		}
	}
	return false
}

// sizeAtomics sizes the spans' edges against the containing block's width, and lays out
// each atomic inline as a shrink-to-fit box in avail, setting its piece's width to its
// margin box.
func (t *tree) sizeAtomics(c *inlineContent, avail space, parent size) {
	for _, sp := range c.spans {
		sp.margin, sp.border, sp.padding = sp.edgesIn(sp.st, parent.w)
		if c.firstPieces != nil {
			sp.lineMargin, sp.lineBorder, sp.linePadding = sp.edgesIn(sp.lineSt, parent.w)
		}
	}
	for i := range c.pieces {
		if p := &c.pieces[i]; p.kind == edge {
			sp := c.spans[p.span]
			start, end := startSides(sp.st, sp.margin, sp.border, sp.padding)
			lineStart, lineEnd := start, end
			if c.firstPieces != nil {
				lineStart, lineEnd = startSides(sp.lineSt, sp.lineMargin, sp.lineBorder, sp.linePadding)
			}
			if p.start {
				c.resizeEdge(i, start, lineStart)
			} else {
				c.resizeEdge(i, end, lineEnd)
			}
		}
	}
	for i := range c.pieces {
		p := &c.pieces[i]
		if p.kind != atomic {
			continue
		}
		a := c.runs[p.run].atomic
		st := a.node.st
		if !some(parent.h) {
			parent.h = c.height
		}
		a.margin = edges(st.Margin, parent.w)
		inner := avail.mSub(a.margin.horizontal()).mMax(0)
		known := noSize
		switch k, sp := resolveSizingKeyword(st.Size.Width, inner.value(), parent.w); k {
		case keywordMeasure:
			inner = sp
		case keywordExact:
			known.w = sp.v
		case keywordNone:
		}
		a.node.standIn(parent)
		a.width = t.atomicWidth(a.node, known, parent, inner)
		out := t.performChildLayout(a.node, size{a.width, none}, parent,
			spaces{def(a.width), maxContentSpace}, inherentSize)
		a.height = out.size.h
		a.baseline = out.size.h + a.margin.b
		if c.owner.st.Stands() {
			// a central baseline of the line, made up across the middle of its margin box
			mh := a.height + a.margin.vertical()
			a.baseline = mh - float32(math.Floor(float64(mh*c.unit)/2))/c.unit - a.margin.t
		}
		a.overflow = out.overflow
		a.node.pendingOOF = out.oof
		switch {
		case isScrollContainer(st) && a.node.control != inputControl && a.node.control != selectControl,
			a.node.slider:
		case some(out.lastBaseline) && st.Display != computed.InlineFlex && st.Display != computed.InlineGrid:
			a.baseline = lineBaseline(st, out.lastBaseline, a.height)
		case out.synthetic > 0 && c.owner.st.Stands():
			// a central line synthesizes it across the middle of the item, as Chrome
			h := out.synthetic
			a.baseline = out.firstBaseline - float32(math.Floor(float64(h*c.unit)/2))/c.unit
		case some(out.firstBaseline):
			a.baseline = lineBaseline(st, out.firstBaseline, a.height)
		}
		c.resize(i, a.width+a.margin.horizontal())
	}
}

// lineBaseline is where a line's baseline b, measured from the frame's top of a box h tall
// written in st, stands from the box's over side, as the line holding it aligns it: a
// vertical-lr box's lines measure theirs from the frame's top, their over side its bottom.
func lineBaseline(st *computed.Computed, b, h float32) float32 {
	if st.Mode == computed.VerticalLR {
		return h - b
	}
	return b
}

// measured are the content's lines where nothing wraps, every one in the first line's
// styles while those stand (useFirst).
func (c *inlineContent) measured() []line {
	if !c.firstOn {
		return c.lines(unbounded)
	}
	c.allFirst = true
	defer func() { c.allFirst = false }()
	b := breaker{c: c}
	return b.breakAll(unbounded)
}

// compress takes the pictures and the compressible controls (a select, a textarea, a text
// input) whose width is a share of their container's down to what they ask of it at its
// narrowest, as in CSS Sizing 3 (compressible replaced elements).
func (c *inlineContent) compress() {
	for i := range c.pieces {
		p := &c.pieces[i]
		if p.kind != atomic {
			continue
		}

		a := c.runs[p.run].atomic
		if asked := a.node.compressedWidth(); some(asked) {
			c.resize(i, asked+a.margin.horizontal())
		}
	}
}

// compressedWidth is the width n asks for at the narrowest of its container, none for its own. A
// picture whose width or max-width is a share asks for its edges or its min-width alone; a control
// whose width is one asks for what the share leaves of it.
func (n *node) compressedWidth() float32 {
	st := n.st
	least := n.leastWidth(none)
	if n.replaced && (hasPercent(st.Size.Width) || hasPercent(st.MaxSize.Width)) {
		return least
	}

	adj := boxSizingAdjustment(st, edges(st.Padding, none).add(n.borders()).sum())
	asked := compressedSize(n, adj).w
	if !some(asked) {
		return none
	}
	widest := mAdd(resolve(st.MaxSize.Width, none), adj.w)

	return fmax(mMin(asked, widest), least)
}

// hangsOnParent reports content whose text-indent is a percentage, or holding an
// inline-level box whose width is one or a calc-size(): its max-content width, found with
// no width to take a percentage of, is no width to lay its lines out in.
func (c *inlineContent) hangsOnParent() bool {
	if hasPercent(c.owner.st.TextIndent) {
		return true
	}
	for i := range c.pieces {
		p := &c.pieces[i]
		if p.kind != atomic {
			continue
		}
		width := c.runs[p.run].atomic.node.st.Size.Width
		if width.IsPercent || width.Sized {
			return true
		}
	}
	return false
}

// contentWidths is the min-content width (the widest unbreakable segment, or the widest
// line where nothing wraps) and the max-content width (the widest line between forced
// breaks).
func (t *tree) contentWidths(c *inlineContent, parent size) (float32, float32) {
	var minW, maxW float32
	// A percentage of the width being found is no width yet.
	parent.w = none
	// Chrome measures every line of a block whose first line is styled in the first
	// line's styles.
	was := c.useFirst(true)
	defer c.useFirst(was)
	t.sizeAtomics(c, maxContentSpace, parent)
	maxW = c.measureRows(c.measured())
	t.sizeAtomics(c, minContentSpace, parent)
	c.compress()
	if !c.anyWraps() {
		for _, l := range c.measured() {
			minW = max(minW, l.indent+l.width+l.trail)
		}
		return minW, maxW
	}
	return c.minContent(), maxW
}

// measureRows is the widest of ls, which only forced breaks end, each kept for the floats
// that stand on it.
func (c *inlineContent) measureRows(ls []line) float32 {
	c.allWide, c.rows = 0, c.rows[:0]
	row, from := 0, 0
	for _, l := range ls {
		width := l.indent + l.width + l.trail
		c.allWide = max(c.allWide, width)
		if len(ls) == 1 && l.from == 0 {
			break
		}
		row += c.breaksBefore(from, l.from)
		from = l.from
		for len(c.rows) <= row {
			c.rows = append(c.rows, 0)
		}
		c.rows[row] = max(c.rows[row], width)
	}

	return c.allWide
}

// minContent is the widest unbreakable segment of the content, which wraps.
func (c *inlineContent) minContent() float32 {
	var minW float32
	cur := c.pen(c.indent(unbounded))
	cur.origin = -c.lead()
	hung, bare := false, true
	// loose is the room of the spaces last on the line, that go with its end if nothing
	// follows them
	var loose float32
	for i, p := range c.pieces {
		bare = bare && (p.kind == edge || p.kind == atomic)
		if p.kind != edge && (p.kind != gap || c.held(i) || c.wrapsAt(i)) {
			loose = 0
		}
		ends := c.endsCloned(i + 1)
		if c.held(i) {
			cur.step(p, 0)
			minW = max(minW, cur.end()+ends)
			cur = c.opened(i + 1)
			continue
		}
		if c.solid(i) {
			loose = 0
			cur.step(p, 0)
			minW = max(minW, cur.end()+ends)
			continue
		}
		switch p.kind {
		case word, marker:
			cur.step(p, 0)
			minW = max(minW, cur.end()+ends)
		case edge:
			cur.step(p, 0)
			minW = max(minW, cur.end()-loose+ends)
			if hung && !c.edgeAt(i+1, false) {
				cur, hung = c.opened(i+1), false
			}
		case emergency:
			if c.splitStyle(i).MinAnywhere() {
				cur = c.opened(i + 1)
			}
		case atomic:
			if bare {
				minW = max(minW, cur.end()+p.width+ends)
				bare = false
			} else {
				minW = max(minW, c.startsCloned(i)+p.width+ends)
			}
			cur = c.opened(i + 1)
		case gap:
			var held float32
			held, loose, hung = c.stepSpace(&cur, i, loose, hung)
			minW = max(minW, held+ends)
		case softHyphen:
			if c.wrapsAt(i) {
				minW = max(minW, cur.end()+p.hyphen+ends)
				cur = c.opened(i + 1)
			}
		case tab, breakHere, newline, anchor:
			cur = c.opened(i + 1)
		}
	}
	return minW
}

// stepSpace steps walk over the space i, or starts it again where a line may break there.
// It returns how wide the line must be to hold what the space does not leave, the room
// loose at the line's end after it, and whether a span's end hangs after the space,
// hung before it.
func (c *inlineContent) stepSpace(walk *pen, i int, loose float32, hung bool) (float32, float32, bool) {
	p := c.pieces[i]
	if !c.wrapsAt(i) {
		loose = c.looseAfter(walk, p, loose)
		if c.drops(p) {
			return 0, loose, hung
		}
		return walk.end(), loose, hung
	}

	closes := c.edgeAt(i+1, false)
	if p.wide {
		// it stays with the word before it, and the next begins after it
		walk.step(p, 0)
		held := walk.end()
		if !closes && !c.wideAt(i+1) {
			*walk = c.opened(i + 1)
		}
		return held, loose, closes
	}
	if closes && c.drops(p) {
		// the span's end stays with the word before the space
		return 0, loose, true
	}
	*walk = c.opened(i + 1)

	return 0, loose, hung
}

// looseAfter steps walk over p, a space the line may not break at, and returns the room
// that goes if the line ends there: p's added to loose where p collapses, none where it
// is kept.
func (c *inlineContent) looseAfter(walk *pen, p piece, loose float32) float32 {
	before := walk.end()
	walk.step(p, 0)
	if !c.drops(p) {
		return 0
	}

	return loose + walk.end() - before
}

// edgeAt reports whether piece i is a span's edge, its start or its end.
func (c *inlineContent) edgeAt(i int, start bool) bool {
	return i >= 0 && i < len(c.pieces) && c.pieces[i].kind == edge && c.pieces[i].start == start
}

func (c *inlineContent) anyWraps() bool {
	if slices.ContainsFunc(c.pieces, func(p piece) bool { return p.kind == emergency }) {
		return true
	}
	for _, r := range c.runs {
		if r.atomic == nil && wraps(r.st.WhiteSpace) {
			return true
		}
	}
	return c.wrapsBetweenRuns()
}

// line is the pieces [from, to) on one line, without its trailing spaces; forced is set when
// a newline ends it. x is where its room starts in the content box, past a float or the
// first line's indent, avail how wide that room is, and push how far below the line
// before it starts, to clear a float.
type line struct {
	from, to int
	width    float32
	// first is set on the block's first line where a ::first-line styles it.
	first  bool
	forced bool
	// phantom is a line holding only inline elements of no size, which has no height.
	phantom  bool
	x, avail float32
	push     float32
	// indent is the part of x text-indent is, which tab stops are not measured from.
	indent float32
	// beside is the room the floats at the line's start take, nor are they from there.
	beside float32
	// hyphen is the soft hyphen the line breaks after, showing its hyphen, -1 for none.
	hyphen int
	// hang is how far the kept spaces hanging at the line's end, before the edges hung
	// after them, reach past its width.
	hang float32
	// trail is the room of the kept spaces that hang at the end of a line nothing wraps:
	// the content's max-content width counts them, as CSS Text has them hang only where
	// they do not fit.
	trail float32
	// start is how the line starts, which sets the trim of an opening bracket starting
	// it, and closed is set when its last closing bracket is trimmed to fit
	// (text-spacing-trim).
	start  lineStart
	closed bool
	// repeated is the part of width that the edges repeated at the line's end take, which breaking
	// it does not count, as in Chrome.
	repeated float32
}

// pen is a pen at x walking l, its tab stops measured from l's start.
func (l line) pen(unit, x float32) pen {
	p := newPen(unit, x)
	p.origin = x - l.indent - l.beside
	return p
}

// tallLines are ls but a last one without height, which counts for no line: it has no
// baseline, and columns, line-clamp and text-box-trim pass it by.
func tallLines(ls []line) []line {
	if last := len(ls) - 1; last >= 0 && ls[last].phantom {
		return ls[:last]
	}

	return ls
}

// pen is a pen at x walking the content, its tab stops measured from the
// line it stands on (lead).
func (c *inlineContent) pen(x float32) pen {
	p := newPen(c.unit, x)
	p.origin -= c.lead()

	return p
}

// penOn is a pen at x walking l, its tab stops measured from l's start and
// the line it stands on (lead).
func (c *inlineContent) penOn(l line, x float32) pen {
	p := l.pen(c.unit, x)
	p.origin -= c.lead()

	return p
}

// lead is how far the line the content stands on starts before its own
// lines: the lead of the ruby column it is a block of, none elsewhere.
func (c *inlineContent) lead() float32 {
	n := c.owner
	if n == nil {
		return 0
	}
	if n.atomic || n.parent == nil {
		return n.lead
	}

	return n.lead + n.parent.lead
}

// besideStart is the room floats take before a line, at the start of its direction: the
// line has room from x on, in a content box width wide.
func (c *inlineContent) besideStart(x, room, width float32) float32 {
	if c.owner.st.Dir == computed.RTL {
		return max(width-x-room, 0)
	}
	return max(x, 0)
}

// startInset is how far right of its room's left a line indented by indent starts: the
// indent itself, none under rtl, where the indent is on the right.
func (c *inlineContent) startInset(indent float32) float32 {
	if c.owner.st.Dir == computed.RTL {
		return 0
	}
	return indent
}

// indent is text-indent for lines of that width: how far the first line starts in, a
// percentage being of the width, none where none is known. Controls take none.
func (c *inlineContent) indent(width float32) float32 {
	l := c.owner.st.TextIndent
	if c.unindented || c.owner.control != noControl || l.Kind != computed.Fixed {
		return 0
	}
	if c.cap != nil {
		return min(pastEdge(c.cap.st, width), 0)
	}
	if width >= unbounded {
		return l.Px
	}
	return l.At(width)
}

// pastEdge is how far from the start of a line, width wide, a drop cap of style st ends: a
// negative indent wider than it takes its end before the line's start, where no float keeps
// the text from.
func pastEdge(st *computed.Computed, width float32) float32 {
	at := func(l computed.Length) float32 {
		if width >= unbounded {
			return l.Px
		}

		return l.At(width)
	}
	margins := at(st.Margin.Left) + at(st.Margin.Right)
	paddings := at(st.Padding.Left) + at(st.Padding.Right)

	return margins + st.Border.Left + at(st.Size.Width) + paddings + st.Border.Right
}

// breaksAtLastSpace lets a line break after the last space, as one of white-space ws is collapsed
// into it.
func (c *inlineContent) breaksAtLastSpace(ws computed.WhiteSpace) {
	if !wraps(ws) {
		return
	}

	for k := len(c.pieces) - 1; k >= 0; k-- {
		switch c.pieces[k].kind {
		case edge, anchor:
		case gap:
			c.pieces[k].breaks = true
			return
		case word, breakHere, newline, atomic, emergency, marker, tab, softHyphen:
			return
		}
	}
}

func (c *inlineContent) wrapsAt(i int) bool {
	if c.pieces[i].breaks {
		return true
	}
	if p := c.pieces[i]; p.run < 0 || p.run >= len(c.runs) || p.kind == marker {
		// the edges of the elements of lines holding no text, the place of an absolute box
		// after the last text, and the marker, which is in no run: an item of a marker alone
		// has none
		return wraps(c.owner.st.WhiteSpace)
	}
	r := c.runs[c.pieces[i].run]
	if r.atomic != nil {
		return wraps(c.owner.st.WhiteSpace)
	}
	return wraps(r.st.WhiteSpace)
}

// unitEnd is where the unit starting at piece i ends: a word, edge, marker or anchor
// takes the pieces glued after it, and the space or tab break-spaces holds after them. An
// atomic box keeps the ends of the elements it closes, as Chrome does: no line breaks
// before them.
func (c *inlineContent) unitEnd(i int) int {
	if end, ok := c.rubyEnd(i); ok {
		return end
	}
	if c.pieces[i].kind == atomic {
		return c.endsAfter(i + 1)
	}
	end := i + 1
	if k := c.pieces[i].kind; k == word || k == edge || k == marker || k == anchor || c.solid(i) {
		hyphen := false
		for end < len(c.pieces) && (glued(c.pieces[end].kind) || c.solid(end) || c.held(end) && !c.anywhere(end)) {
			if after, ok := c.rubyEnd(end); ok {
				end = after
				continue
			}
			// after a soft hyphen, only the ends of spans and anchors stay
			if p := c.pieces[end]; hyphen && (p.kind != edge || p.start) && p.kind != anchor {
				break
			}
			hyphen = hyphen || c.pieces[end].kind == softHyphen
			end++
			if c.held(end - 1) {
				break
			}
		}
	}
	if end < len(c.pieces) && c.pieces[end].kind == atomic {
		return c.startsWith(i, end)
	}

	return end
}

// startsWith is where the unit starting at piece i ends that comes to the atomic box at: the
// starts of the elements the box is first in go to its line with it, so the unit ends before
// them, or is they and the box where it is nothing else.
func (c *inlineContent) startsWith(i, at int) int {
	first := at
	for k := at - 1; k >= i; k-- {
		if c.edgeAt(k, true) {
			first = k
		} else if c.pieces[k].kind != anchor {
			break
		}
	}
	if first == i {
		return c.endsAfter(at + 1)
	}

	return first
}

// rubyEnd is where the unit the start edge of a ruby, piece i, begins
// ends: past the ruby's first column, which goes to the line the edge
// does; false where piece i starts no ruby. A line may break between the
// ruby's columns, as Chrome's.
func (c *inlineContent) rubyEnd(i int) (int, bool) {
	p := c.pieces[i]
	if p.kind != edge || !p.start {
		return 0, false
	}
	part := c.spans[p.span].st.Ruby
	if part != computed.RubyRoot {
		return 0, false
	}

	end := i + 1
	for end < len(c.pieces) && c.edgeAt(end, true) {
		end++
	}
	if end < len(c.pieces) && c.pieces[end].kind == atomic {
		end = c.endsAfter(end + 1)
	}

	return end, true
}

// endsAfter is the first piece from i on, right after an atomic box, that is none of these: the
// end of an element, one that holds nothing, the anchor of one out of the flow. No line breaks
// between the box and them.
func (c *inlineContent) endsAfter(i int) int {
	for i < len(c.pieces) {
		if c.edgeAt(i, true) {
			end := c.spans[c.pieces[i].span].close
			if !c.holdsNothing(i+1, end) {
				break
			}
			i = end
		} else if !c.edgeAt(i, false) && c.pieces[i].kind != anchor {
			break
		}
		i++
	}

	return i
}

// holdsNothing reports whether the pieces [from, to) are but the edges of elements.
func (c *inlineContent) holdsNothing(from, to int) bool {
	return !slices.ContainsFunc(c.pieces[from:to], func(p piece) bool { return p.kind != edge })
}

// solid reports whether piece i is a space or a tab of text that keeps its spaces and does
// not wrap (white-space: pre): it does not hang, but takes its room as a word does, in one
// unit with what it touches.
func (c *inlineContent) solid(i int) bool {
	p := c.pieces[i]
	if p.kind != gap && p.kind != tab {
		return false
	}
	ws := c.runs[p.run].st.WhiteSpace

	return !collapses(ws) && !wraps(ws)
}

// held reports whether piece i is a space or a tab of text under white-space:
// break-spaces: it takes its room at a line's end too, and a line may break after it.
func (c *inlineContent) held(i int) bool {
	p := c.pieces[i]
	return (p.kind == gap || p.kind == tab) && c.runs[p.run].st.WhiteSpace == computed.BreakSpaces
}

// anywhere reports whether piece i's text breaks between any two characters: line-break:
// anywhere, which breaks before a space too.
func (c *inlineContent) anywhere(i int) bool {
	return c.runs[c.pieces[i].run].st.LineBreak == computed.LineBreakAnywhere
}

// hyphenEnd is the soft hyphen a line ending before piece end ends at, -1 for none:
// the last piece before end but span ends and anchors.
func (c *inlineContent) hyphenEnd(end int) int {
	for k := end - 1; k >= 0; k-- {
		switch c.pieces[k].kind {
		case edge:
			if c.pieces[k].start {
				return -1
			}
			continue
		case anchor:
			continue
		case softHyphen:
			if c.wrapsAt(k) {
				return k
			}
		case word, gap, breakHere, newline, atomic, emergency, marker, tab:
		}
		return -1
	}
	return -1
}

// hyphenAt is the room the hyphen of a line ending before piece end takes.
func (c *inlineContent) hyphenAt(end int) float32 {
	if k := c.hyphenEnd(end); k >= 0 {
		return c.pieces[k].hyphen
	}
	return 0
}

// opensOnSpace reports whether piece i is a span's start edge with a collapsible space
// next, or after the start edges that follow it: stuck to what is before it, with the
// space a line may end at after it.
func (c *inlineContent) opensOnSpace(i int) bool {
	for c.edgeAt(i, true) {
		i++
	}
	return i < len(c.pieces) && c.pieces[i].kind == gap && c.passes(c.pieces[i])
}

// passes reports whether p may stand between a line's edge and the collapsible spaces CSS
// drops there: a span's edge, an anchor, a break, or such a space.
func (c *inlineContent) passes(p piece) bool {
	switch p.kind {
	case edge, anchor, breakHere:
		return true
	case gap:
		return c.drops(p)
	case word, atomic, newline, emergency, marker, tab, softHyphen:
	}
	return false
}

// fitEnd is where the unit [i, end), first on its line and too wide for it, ends for the
// start edges that close it and open on a space to begin the next line, when that makes
// it fit in width.
func (c *inlineContent) fitEnd(i, end int, width float32) int {
	cut := end
	for cut > i+1 && c.edgeAt(cut-1, true) {
		cut--
	}
	if cut == end || !c.opensOnSpace(cut) {
		return end
	}
	at := c.opened(i)
	for k := i; k < cut; k++ {
		at.step(c.pieces[k], 0)
	}
	if at.end() > width {
		return end
	}
	return cut
}

// hangEnd is where the unit [i, end) after the spaces pending since pending ends when its
// first edges stay with the content before those spaces, on its line whatever room it has:
// past its last end edge, or all of it when it is edges and anchors alone. Were the line to
// end there, the spaces would be dropped. hung is false for a unit that begins otherwise.
func (c *inlineContent) hangEnd(pending, i, end int) (int, bool) {
	for k := pending; k < i; k++ {
		if !c.passes(c.pieces[k]) && !c.hangs(k) {
			return end, false
		}
	}
	last, k := -1, i
	for ; k < end && (c.pieces[k].kind == edge || c.pieces[k].kind == anchor); k++ {
		if c.edgeAt(k, false) {
			last = k
		}
	}
	switch {
	case k == end:
		return end, true
	case last >= 0:
		return last + 1, true
	}
	return end, false
}

// hangs reports whether piece i is a space or a tab of text that keeps its spaces and
// wraps (white-space: pre-wrap), or an ideographic space, unless under white-space: pre:
// at a line's end it hangs, taking no room of the line.
func (c *inlineContent) hangs(i int) bool {
	p := c.pieces[i]
	if p.kind != gap && p.kind != tab {
		return false
	}
	ws := c.runs[p.run].st.WhiteSpace
	if p.wide || p.between {
		return collapses(ws) || wraps(ws)
	}

	return !collapses(ws) && wraps(ws)
}

// allHang reports whether every piece from from to end hangs (hangs).
func (c *inlineContent) allHang(from, end int) bool {
	for i := from; i < end; i++ {
		if !c.hangs(i) {
			return false
		}
	}

	return true
}

// endsLine reports whether piece i, with nothing but such pieces after it on its line, is
// of the line's end: an edge, an anchor, or a space its text keeps there, which matters
// where it hangs to justified lines alone.
func (c *inlineContent) endsLine(i int) bool {
	kind := c.pieces[i].kind
	if kind == edge || kind == anchor || c.held(i) {
		return true
	}

	return c.justifies() && c.hangs(i)
}

// keptAtEnd is the kept space i as the end of its line shows it: text, which nothing
// stretches or drops, or where it hangs a space that justify leaves as wide as it is.
func (c *inlineContent) keptAtEnd(i int) piece {
	p := c.pieces[i]
	if c.held(i) {
		p.kind = word
	} else {
		p.still = true
	}

	return p
}

// shown is line l's pieces as they are placed: the collapsible spaces before its first
// content and after its last, whatever span edges and the break ending it stand between, are breaks of no width,
// and the spaces break-spaces keeps after its last content are text, which neither
// justify widens nor the bidi algorithm takes to the paragraph's level, as Chrome's.
func (c *inlineContent) shown(l line) []piece {
	pieces := c.pieces[l.from:l.to]
	out := pieces
	set := func(i int, p piece) {
		if &out[0] == &pieces[0] {
			out = slices.Clone(pieces)
		}
		out[i] = p
	}
	drop := func(i int) {
		if pieces[i].kind == gap {
			set(i, piece{kind: breakHere, run: pieces[i].run, level: pieces[i].level})
		}
	}
	for i := 0; i < len(pieces) && c.passes(pieces[i]); i++ {
		drop(i)
	}
	i := len(pieces) - 1
	for ; i >= 0 && (c.passes(pieces[i]) || pieces[i].kind == newline); i-- {
		drop(i)
	}
	for ; i >= 0 && c.endsLine(l.from+i); i-- {
		if pieces[i].kind == gap {
			set(i, c.keptAtEnd(l.from+i))
		}
	}
	if l.hyphen >= l.from && l.hyphen < l.to {
		if &out[0] == &pieces[0] {
			out = slices.Clone(pieces)
		}
		p := &out[l.hyphen-l.from]
		p.width, p.shows = p.hyphen, true
	}
	place := func(k int, start lineStart, end bool) {
		if k < 0 || c.pieces[k].han == nil {
			return
		}
		h, d := c.pieces[k].han.placed(len(c.pieces[k].text), start, end, end && l.closed)
		if &out[0] == &pieces[0] {
			out = slices.Clone(pieces)
		}
		p := &out[k-l.from]
		p.han, p.width = h, p.width+d
	}
	if first, last := c.firstWord(l.from, l.to), c.lastWord(l.from, l.to); first == last {
		place(first, l.start, l.closed || c.runGoesOn(first, l.to))
	} else {
		place(first, l.start, false)
		place(last, midLine, l.closed || c.runGoesOn(last, l.to))
	}
	if first, start, last, end := c.cuts(l); start != 0 || end != 0 {
		if &out[0] == &pieces[0] {
			out = slices.Clone(pieces)
		}
		if start != 0 {
			out[first-l.from].width += start
		}
		if end != 0 {
			out[last-l.from].width += end
		}
	}
	if at := c.boundAtEdge(l, out); at >= 0 {
		p := out[at]
		p.bound = false
		set(at, p)
	}

	return out
}

// cuts is line l's first word and what it gains, then its last and what it gains, shaped
// again at the line's ends as Chrome reshapes them: the first word without the text
// before it, where the line does not start the content, and the last without the rest of
// its word, where the line breaks inside one, or without the space it breaks at
// (endIsShaped).
func (c *inlineContent) cuts(l line) (int, float32, int, float32) {
	var first, last int
	var start, end float32
	if l.from > 0 {
		for k := l.from; k < l.to; k++ {
			if p := c.pieces[k]; p.kind == word {
				first, start = k, c.cutStartOf(k)
				break
			} else if !c.passes(p) {
				break
			}
		}
	}

	k := c.endWord(l)
	if k < 0 {
		return first, start, 0, 0
	}
	gained := float32(0)
	if first == k {
		gained = start
	}
	switch after := c.pieces[k+1].kind; {
	case after == emergency || after == breakHere:
		last, end = k, c.cutEndOf(k)
	case after == gap && c.endIsShaped(l, k, gained != 0):
		last, end = k, c.spaceEndOf(l, k, gained)
	}

	return first, start, last, end
}

// cutStartOf is what word k gains starting a line, measured now where joinRuns left it
// for when one would: the word shaped without the text before it, its context kept.
func (c *inlineContent) cutStartOf(k int) float32 {
	p := &c.pieces[k]
	if p.split > 0 && !p.amid {
		return c.splitStart(k)
	}
	if !p.cutLater {
		return p.cutStart
	}
	wf, _ := c.fonts.(box.WholeFonts)
	lead, before := beside(c.pieces, k, -1, p.whole)
	trail, after := beside(c.pieces, k, 1, p.whole)
	p.cutStart = wf.AdvanceAmid(c.fontOf(p), unshown(p.text), "", trail, before+lead, after) - p.shaped
	p.cutLater = false

	return p.cutStart
}

// reshaped is ls with each line as wide as its ends shaped again make it (cuts).
func (c *inlineContent) reshaped(ls []line) []line {
	for k := range ls {
		_, start, _, end := c.cuts(ls[k])
		ls[k].width += start + end
	}
	return ls
}

// joined is the pen from at past the pieces from end no line may end among: the units
// joined by the spaces of text that does not wrap.
func (c *inlineContent) joined(at pen, end int) pen {
	for last := c.joinedEnd(end); end < last; end++ {
		at.step(c.pieces[end], 0)
	}

	return at
}

// joinedEnd is where the pieces that joined takes from end stop.
func (c *inlineContent) joinedEnd(end int) int {
	for end < len(c.pieces) && c.pieces[end].kind == gap && !c.wrapsAt(end) {
		next := end
		for next < len(c.pieces) && c.pieces[next].kind == gap {
			next++
		}
		if next == len(c.pieces) || !c.joins(next) {
			break
		}
		end = c.unitEnd(next)
	}

	return end
}

// joins reports whether piece i is of a unit a line holds: not a break.
func (c *inlineContent) joins(i int) bool {
	switch c.pieces[i].kind {
	case word, atomic, edge, marker, anchor, softHyphen:
		return true
	case gap, breakHere, newline, emergency, tab:
	}
	return false
}

// measureUnit is the pen past pieces i to end from at, with the gaps pending since then,
// and the pen past them alone, the word lead names as wide as the line's start sets it.
func (c *inlineContent) measureUnit(at pen, pending, i, end int, lead leadWord) (pen, pen) {
	next := at
	if pending >= 0 {
		for k := pending; k < i; k++ {
			if kind := c.pieces[k].kind; kind == gap || kind == tab {
				next.step(c.pieces[k], 0)
			}
		}
	}
	alone := c.opened(i)
	for k := i; k < end; k++ {
		p := lead.of(c.pieces, k)
		next.step(p, 0)
		alone.step(p, 0)
	}
	return next, alone
}

// breaker is lines' state while it breaks: the lines so far, the open one and the pen
// across it, the first gap pending before the next unit, and whether the line is empty.
// kept is the pen were the line to end here, without the spaces dropped at its end, and
// blank is set while the line holds only span edges and anchors.
type breaker struct {
	c        *inlineContent
	out      []line
	cur      line
	at, kept pen
	// hung is the pen were the line to break here, the kept spaces before its last edges
	// hanging, which take their room as long as it goes on (hungUnit's fits).
	hung    pen
	pending int
	// spaced is the space the edges hung on the line's last unit came after, -1 past
	// any other unit: the line may still end at it, whatever follows the edges.
	spaced int
	empty  bool
	blank  bool
	// stop is a piece the line ends before where it may, whatever room it
	// has left, 0 for none; seen, when set, is told of every other piece
	// it may end before.
	stop int
	seen func(i int)
	// narrowing is what overflow knows of the pieces.
	narrowing lastNarrowing
}

func (b *breaker) finish(next int) {
	b.cur.width = b.kept.end()
	if !b.cur.forced {
		if b.cur.hyphen = b.c.hyphenEnd(b.cur.to); b.cur.hyphen >= 0 {
			b.cur.width += b.c.pieces[b.cur.hyphen].hyphen
		}
	}
	b.hangPending()
	b.cur.width, b.cur.closed = b.c.lineEnd(b.cur, !b.cur.forced)
	b.cur = b.c.closed(b.cur)
	b.out = append(b.out, b.cur)
	b.open(next, 0, b.cur.avail, 0)
}

// open starts the breaker's next line at piece i, in room avail wide starting at x.
func (b *breaker) open(i int, x, avail, push float32) {
	b.cur = line{from: i, to: i, x: x, avail: avail, push: push, first: len(b.out) == 0 && b.c.hasFirst(), hyphen: -1,
		start: openingStart}
	if n := len(b.out); n > 0 && !b.out[n-1].forced {
		b.cur.start = wrappedStart
	}
	b.at = b.c.opened(i)
	b.kept, b.hung = b.at, b.at
	b.pending, b.spaced = -1, -1
	b.empty, b.blank = true, true
}

// indent has the open line start in by indent, text-indent.
func (b *breaker) indent(indent float32) {
	b.cur.indent = indent
	b.at.origin = -indent - b.cur.beside - b.c.lead()
	b.kept, b.hung = b.at, b.at
}

// one breaks the open line from piece i, no wider than width where it may wrap, and
// returns where the next begins; ended is false when the pieces ran out first, the line
// left open.
func (b *breaker) one(i int, width float32) (int, bool) {
	c := b.c
	width = roomToFit(width, c.unit)
	for i < len(c.pieces) {
		p := c.pieces[i]
		if p.kind == newline {
			b.keepPreserved(i)
			end := b.closingAfter(i)
			b.cur.forced = true
			b.finish(end)
			return end, true
		}
		if b.wideWraps(i, width) {
			b.finish(i)
			return i, true
		}
		if b.between(i) {
			i++
			continue
		}
		if read, ok := b.overflow(i, width); ok {
			return b.breakInside(i, read, width)
		}
		end, hung := c.unitEnd(i), false
		if b.pending >= 0 && (p.kind == edge || p.kind == anchor) {
			end, hung = c.hangEnd(b.pending, i, end)
		}
		lead := b.lead(i, end)
		next, alone := c.measureUnit(b.at, b.pending, i, end, lead)
		if b.empty && alone.end() > width && c.wrapsAt(i) {
			if cut := c.fitEnd(i, end, width); cut < end {
				end = cut
				next, alone = c.measureUnit(b.at, b.pending, i, end, lead)
			}
		}
		h := hungUnit{kept: next}
		if hung {
			h = b.hang(i, end, lead, next, width)
		}
		if b.mayEnd(i, h) && b.endsBefore(i, end, next, width) {
			b.hangSpaces()
			b.takeSpaces(i)
			b.finish(i)
			return i, true
		}
		if b.empty && (alone.end() > width || c.joined(alone, end).end() > width) {
			if after, ok := b.breakInside(i, c.joinedEnd(end), width); ok {
				return after, true
			}
		}
		b.take(next, h)
		b.cur.to = end
		b.empty = false
		for k := i; b.blank && k < end; k++ {
			b.blank = c.pieces[k].kind == edge || c.pieces[k].kind == anchor
		}
		i = end
	}
	return i, false
}

// hungUnit is how a unit of edges after the spaces pending before it stands on its line:
// kept is the pen the line's width reaches past it, hung is set where the unit hangs
// after those spaces, hangs where the spaces are kept ones that hang too, and fits where
// kept spaces take their room instead, the unit fitting after them, ending the pen were
// the line to break right after it, where they hang all the same.
type hungUnit struct {
	kept   pen
	ending pen
	hung   bool
	hangs  bool
	fits   bool
}

// hang is how the unit [i, end), measured to next with the spaces pending before it and
// hung after them, stands on the open line: the spaces a sheet keeps take their room
// where the unit fits in width after them, and hang where it does not, or beside a space
// that hangs whatever the room (alwaysHangs).
func (b *breaker) hang(i, end int, lead leadWord, next pen, width float32) hungUnit {
	c := b.c
	hangs := c.hangs(b.pending)
	kept := b.hung
	for k := i; k < end; k++ {
		kept.step(lead.of(c.pieces, k), 0)
	}
	if hangs && !c.alwaysHangs(i-1) && !c.alwaysHangs(end) && !b.endsBefore(i, end, next, width) {
		return hungUnit{kept: next, ending: kept, fits: true}
	}

	return hungUnit{kept: kept, hung: true, hangs: hangs}
}

// mayEnd reports whether the open line may end before the unit at i, which hangs as h
// says: once it holds content, or the kept spaces it starts with.
func (b *breaker) mayEnd(i int, h hungUnit) bool {
	if h.hung || h.fits || b.blank && !b.opensOnKept() {
		return false
	}

	return b.wrapsBefore(i) && !b.ligatureOpens()
}

// opensOnKept reports whether the line holds nothing yet but spaces its text keeps and
// hangs, and the edges of elements: they stand on a line of their own where what follows does
// not fit after them.
func (b *breaker) opensOnKept() bool {
	if !b.blank {
		return false
	}

	return b.pending >= 0 && b.c.hangs(b.pending) || b.spaced >= 0 && b.c.hangs(b.spaced)
}

// takeSpaces puts the kept spaces before piece end on the open line, hanging, where it
// holds nothing else.
func (b *breaker) takeSpaces(end int) {
	if !b.opensOnKept() || b.pending < 0 {
		return
	}

	b.cur.hang = b.pendingRoom(end)
	b.cur.to, b.pending = end, -1
	b.empty, b.blank = false, false
}

// hangPending puts the kept spaces pending after the open line, as it ends, on it: they hang
// past its width.
func (b *breaker) hangPending() {
	if b.pending < b.cur.to {
		return
	}

	end := b.pending
	for end < len(b.c.pieces) && b.c.hangs(end) {
		end++
	}
	if end == b.pending {
		return
	}

	at := b.at
	for _, p := range b.c.pieces[b.pending:end] {
		at.step(p, 0)
	}
	b.cur.hang = at.end() - b.kept.end()
	b.cur.to = end
}

// pendingRoom is how wide the pieces pending before piece end are.
func (b *breaker) pendingRoom(end int) float32 {
	at := b.kept
	for _, p := range b.c.pieces[b.pending:end] {
		at.step(p, 0)
	}

	return at.end() - b.kept.end()
}

// take moves the open line past a unit that stands on it as h says, next the pen past it.
func (b *breaker) take(next pen, h hungUnit) {
	b.at, b.kept, b.hung = next, h.kept, h.kept
	if h.fits {
		b.hung = h.ending
	}

	b.cur.hang = 0
	if h.hangs {
		b.cur.hang = next.end() - h.kept.end()
	}

	b.spaced, b.cur.trail = -1, 0
	if h.hung {
		b.spaced = b.pending
	}
	if h.hung && b.c.endsHanging(b.pending) {
		b.cur.trail = next.end() - h.kept.end()
	}
	b.pending = -1
}

// hangSpaces has the kept spaces before the open line's last edges hang, as the line
// breaks after them.
func (b *breaker) hangSpaces() {
	if b.hung == b.kept {
		return
	}

	b.cur.hang = b.kept.end() - b.hung.end()
	b.kept = b.hung
}

// closingAfter takes the newline at i and the span ends right after it onto the open
// line, as Chrome's line ends with the elements the break closes, and returns where the
// next line begins.
func (b *breaker) closingAfter(i int) int {
	c := b.c
	end := i + 1
	for end < len(c.pieces) && c.edgeAt(end, false) {
		end++
	}
	if end == i+1 {
		return end
	}
	for k := i; k < end; k++ {
		b.at.step(c.pieces[k], 0)
		b.kept.step(c.pieces[k], 0)
	}
	b.cur.to = end
	return end
}

// ligatureOpens reports whether the space pending is inside a ligature the line's first
// word starts, where Chrome breaks no line.
func (b *breaker) ligatureOpens() bool {
	c := b.c
	if b.pending < 0 || !c.pieces[b.pending].ligated {
		return false
	}
	words := 0
	for k := b.cur.from; k < b.pending; k++ {
		if c.pieces[k].kind == word {
			words++
		}
	}
	return words == 1
}

// endsBefore reports whether the line, which may end before piece i, does: at its stop,
// or where the unit [i, end), next the pen past it, leaves it wider than width; else
// seen hears of the place.
func (b *breaker) endsBefore(i, end int, next pen, width float32) bool {
	c := b.c
	if i == b.stop || next.end()+c.hyphenAt(end)+c.endFit(b.cur.from, end, next.end(), width) > width {
		return true
	}
	if joined := c.joined(next, end); joined != next && joined.end() > width {
		return true
	}
	if b.seen != nil {
		b.seen(i)
	}
	return false
}

// wrapsBefore reports whether the line may end before piece i: by the white-space of the
// space pending before it, whose text the break is in, and after none by the piece's own,
// or between two runs as wrapsBetween says.
func (b *breaker) wrapsBefore(i int) bool {
	if b.pending >= 0 {
		return b.c.wrapsAt(b.pending)
	}
	if b.c.solid(i) {
		return false
	}
	if b.spaced >= 0 {
		return b.c.wrapsAt(b.spaced) || b.c.wrapsAt(i)
	}
	if b.c.followsWrappingMark(b.cur.from, i) {
		return true
	}
	if before, after, ok := b.c.runsRound(b.cur.from, i); ok {
		return b.c.wrapsBetween(before, after)
	}
	return b.c.wrapsAt(i)
}

// between takes piece i when it stands between the units of a line: a space, dropped
// where it collapses at the line's start and pending otherwise, or a place the line may
// break at.
func (b *breaker) between(i int) bool {
	p := b.c.pieces[i]
	if b.c.held(i) || b.c.solid(i) {
		return false
	}
	switch p.kind {
	case gap:
		if (b.empty || b.blank) && b.c.drops(p) {
			if b.empty {
				b.cur.from, b.cur.to = i+1, i+1
			}
			return true
		}
		if b.pending < 0 {
			b.pending = i
		}
		return true
	case tab:
		if b.pending < 0 {
			b.pending = i
		}
		return true
	case breakHere:
		return true
	case newline, word, atomic, edge, emergency, marker, anchor, softHyphen:
	}
	return false
}

// breakInside ends the line inside the unit from i to end, too wide for width alone,
// where it may break in an emergency, and returns where the next line begins.
func (b *breaker) breakInside(i, end int, width float32) (int, bool) {
	take, ok := b.c.emergencyBreak(i, end, width)
	if !ok {
		return 0, false
	}
	for k := i; k < take; k++ {
		b.at.step(b.c.pieces[k], 0)
	}
	b.kept = b.at
	b.cur.to = take
	b.empty = false
	b.finish(take + 1)
	return take + 1, true
}

// close ends the breaking: the line left open joins the lines when it holds something,
// more than the ends of the spans a forced break ended the line before in.
func (b *breaker) close() []line {
	b.keepPreserved(len(b.c.pieces))
	trails := b.trails()
	switch {
	case b.holdsAnchorsAlone():
		// What is out of the flow after a forced break stands under the lines, as in Chrome,
		// and takes no line.
		b.cur.phantom = true
		b.out = append(b.out, b.cur)
	case !b.empty && !trails || len(b.out) == 0 && b.cur.to > b.cur.from:
		b.cur.phantom = b.c.placing
		b.cur.width = b.kept.end()
		b.hangPending()
		b.cur.width, b.cur.closed = b.c.lineEnd(b.cur, false)
		b.cur = b.c.closed(b.cur)
		b.out = append(b.out, b.cur)
	case trails && b.opensSpan():
		// An inline element whole after the break stands on a line of its own, as
		// Chrome's, a line of no height.
		b.cur.phantom = true
		b.out = append(b.out, b.cur)
	}
	if b.out == nil {
		b.out = []line{}
	}
	return b.out
}

// keepPreserved puts the spaces pending before piece end, a newline or the content's
// end, on the open line where they all hang.
func (b *breaker) keepPreserved(end int) {
	if b.pending < 0 {
		return
	}

	hung := b.c.endOfWide(b.pending, end)
	if b.c.allHang(b.pending, hung) {
		b.cur.trail = b.pendingRoom(hung)
		b.takeSpaces(hung)
	}
}

// trails reports an open line after a forced break that holds only span edges of no
// width: no line of its own, as after a br that ends its block.
func (b *breaker) trails() bool {
	if !b.blank || len(b.out) == 0 || !b.out[len(b.out)-1].forced {
		return false
	}
	for _, p := range b.c.pieces[b.cur.from:b.cur.to] {
		if p.kind != edge || p.width != 0 {
			return false
		}
	}
	return true
}

// holdsAnchorsAlone reports an open line, after another, of nothing but the anchors of
// elements out of the flow, and the edges of no width of those in it.
func (b *breaker) holdsAnchorsAlone() bool {
	if len(b.out) == 0 {
		return false
	}

	held := false
	for _, p := range b.c.pieces[b.cur.from:b.cur.to] {
		switch p.kind {
		case anchor:
			held = true
		case edge:
			if p.width != 0 {
				return false
			}
		case breakHere, emergency:
		case word, gap, atomic, marker, newline, tab, softHyphen:
			return false
		}
	}

	return held
}

// opensSpan reports an open line holding the start of a span.
func (b *breaker) opensSpan() bool {
	for _, p := range b.c.pieces[b.cur.from:b.cur.to] {
		if p.kind == edge && p.start {
			return true
		}
	}
	return false
}

func (b *breaker) breakAll(width float32) []line {
	c := b.c
	indent := c.indent(width)
	b.open(0, c.startInset(indent), width-indent, 0)
	b.indent(indent)
	was := c.useFirst(b.cur.first)
	defer c.useFirst(was)
	for i := 0; i < len(c.pieces); {
		var ended bool
		if i, ended = b.one(i, b.cur.avail); ended {
			b.open(i, 0, width, 0)
			if !c.allFirst {
				c.useFirst(false)
			}
		}
	}
	return b.close()
}

// flowLines breaks the pieces into lines that go round the floats of c.flow: each line
// takes the room the floats leave at its height, and goes below those that leave it less
// than its first word.
func (t *tree) flowLines(c *inlineContent, width float32) []line {
	b := breaker{c: c}
	strut, over := t.lineHeight(c, c.owner.st)
	indent := c.indent(width)
	y, bottom := c.flowTop, c.flowTop
	floats := c.restartFloats()
	// as in Chrome, a line too wide for its room only looks for more below where lines wrap
	lower := wraps(c.owner.st.WhiteSpace)
	for i := 0; i < len(c.pieces); {
		kept := len(b.out)
		if kept > 0 {
			indent = 0
		}
		h := strut
		from := y
		if kept == 0 {
			from, y = c.findCap(y, strut-t.trimmedOver(c, over))
		}
		// held is set once a float stands on the line after a word: the line stays there
		held := false
		for tries := 0; ; tries++ {
			x, room, next := c.flow.lineSlot(from, h)
			room -= indent
			slot := lineRoom{
				number: kept,
				x:      x - c.flowLeft,
				wide:   room,
				needed: c.flow.roomToNeed(room+indent, from) - indent,
				indent: indent,
				push:   y - bottom,
				beside: c.besideStart(x-c.flowLeft, room+indent, width),
			}
			l, after, ended := b.lineIn(slot, i, 0)
			last := tries >= 16
			if !last && !held && lower && some(next) && l.width-l.repeated > slot.needed+fitTolerance {
				from, h = c.underCap(next), strut
				y = max(y, from)
				continue
			}
			lh, _ := t.lineBox(c, l)
			if _, taller, _ := c.flow.lineSlot(from, lh); !last && lh > h && taller-indent < room-fitTolerance {
				h = lh
				continue
			}
			on := c.floatsOn(floats, l, after, ended)
			if fits, follows := c.besideLine(on, l, y, room); fits {
				around, end, _ := b.lineIn(slot, i, on[0].box.w)
				if !follows || c.pieceOf(on[0].run) <= end {
					c.placeBeside(on[0], y, kept)
					floats, held = floats[1:], held || follows
					continue
				}
				// its word has no room beside it: both go to the next line, as in Chrome
				l, after, on = around, end, nil
				lh, _ = t.lineBox(c, l)
			}
			i = after
			y += lh
			if kept == 0 {
				y -= t.riseAfter(c, l)
			}
			c.placeFloats(on, y, kept)
			floats = floats[len(on):]
			bottom = y
			y = c.clearedBelow(l, y)
			break
		}
	}
	// after the last line's content, as one after a br ending the lines: below it
	c.placeFloats(floats, y, len(b.out))
	c.clearedAfter = y - bottom
	return c.reshaped(t.styledBeside(c, width, b.close()))
}

// lineRoom is where a line among floats stands: its number, its start and room in its block,
// the room what it needs is held to, its indent, how far it is pushed below the line before
// and the room the floats at its start take.
type lineRoom struct {
	number          int
	x, wide, needed float32
	indent          float32
	push, beside    float32
}

// lineIn breaks the line that stands in slot from piece i, as though its room were spare
// narrower, and returns it, where the next begins and whether a break ended it.
func (b *breaker) lineIn(slot lineRoom, i int, spare float32) (line, int, bool) {
	c := b.c
	b.out = b.out[:slot.number]
	b.open(i, slot.x+c.startInset(slot.indent), slot.wide, slot.push)
	b.cur.beside = slot.beside
	b.indent(slot.indent)
	was := c.useFirst(b.cur.first)
	after, ended := b.one(i, slot.wide-spare)
	c.useFirst(was)

	return b.broken(slot.number, ended), after, ended
}

// broken is the line b just broke, the one numbered k, which ended reports a break ended.
func (b *breaker) broken(k int, ended bool) line {
	if ended {
		return b.out[k]
	}
	l := b.cur
	l.width = b.kept.end()

	return b.c.closed(l)
}

// riseAfter is how far the lines after l, the first, rise by its trim, the floats beside it
// staying where it was laid out, as Chrome's.
func (t *tree) riseAfter(c *inlineContent, l line) float32 {
	top, _ := t.trims(c, []line{l})

	return top
}

// findCap notes where the drop cap that c's lines go round ends, and returns where its first
// line, strut tall without what is trimmed off it, looks for room and where it stands: both y
// without a cap. As in Chrome it looks from the cap's top, which is lower where the cap found
// no room beside another float, and stands under that by what a raised cap pushes it down.
func (c *inlineContent) findCap(y, strut float32) (float32, float32) {
	c.capEnd, c.capUnder = none, none
	if c.cap == nil || c.unindented {
		return y, y
	}
	// the cap was placed last, just before the first lines of its block
	top, end := c.flow.last(sideOf(c.cap.st.Float))
	letter := c.cap.st.InitialLetter
	first := top + letter.Raise
	c.capEnd, c.capUnder = end, end
	if letter.Sink == 1 {
		c.capUnder = max(end, first+strut)
	}

	return top, first
}

// underCap is where a line that found no room before y goes: under the drop cap where y is.
func (c *inlineContent) underCap(y float32) float32 {
	if !some(c.capEnd) || y < c.capEnd {
		return y
	}

	return max(y, c.capUnder)
}

// placeFloats places floats, which stand on line, in c's flow at y.
func (c *inlineContent) placeFloats(floats []*lineFloat, y float32, line int) {
	for _, f := range floats {
		f.at = c.flow.place(f.box, c.pastCap(f, y), f.side, f.clearing, false)
		f.placed, f.line = true, line
	}
}

// clearedBelow is where the line after l starts, l ending at y: below the floats a br
// ending l clears.
func (c *inlineContent) clearedBelow(l line, y float32) float32 {
	if side := c.brClear(l); side != computed.ClearNone {
		if below := c.flow.clearedThreshold(side); some(below) && below > y {
			return below
		}
	}
	return y
}

// restartFloats has the floats of c's context be those before its lines, and returns the
// floats the lines place, none when they place none.
func (c *inlineContent) restartFloats() []*lineFloat {
	from := c.floatsFrom
	if from == nil || !c.pendingFloats() {
		return nil
	}
	*c.flow.bfc.floats = *from.floats.clone()
	c.flow.floatHeight = from.floatHeight
	for _, f := range c.lineFloats {
		f.placed, f.first = false, false
	}
	return c.lineFloats
}

// floatsOn are the first of floats that stand on line l, which ends before piece after,
// ended set when a break ended it: those before after, or at it where the line takes what
// follows it, as only a forced break does not.
func (c *inlineContent) floatsOn(floats []*lineFloat, l line, after int, ended bool) []*lineFloat {
	n := 0
	br := -1
	if l.forced {
		for i := l.from; i < l.to; i++ {
			if c.pieces[i].kind == newline {
				br = i
			}
		}
	}
	for _, f := range floats {
		k := c.pieceOf(f.run)
		if k > after || k == after && ended && l.forced || br >= 0 && k > br {
			// a float after the br ending the line, past the white space the line keeps
			// after it, is the next line's
			break
		}
		n++
	}
	return floats[:n]
}

// besideLine reports whether the first of floats, which stand on l, fits beside what stands
// before it there in room wide at y, or nothing does, and whether it follows a word. A float
// that doesn't fit goes below the line, and the floats after it too; so does one after a word
// that could not start at the line's top, as in Chrome.
func (c *inlineContent) besideLine(floats []*lineFloat, l line, y, room float32) (bool, bool) {
	if len(floats) == 0 {
		return false, false
	}
	f := floats[0]
	used := c.widthBefore(l, c.pieceOf(f.run))
	if used <= 0 {
		return true, false
	}
	tooWide := used+f.box.w > room+fitTolerance

	return !tooWide && !c.flow.pushesDown(y, f.clearing), true
}

// placeBeside places f on the line numbered line, at y. The line is then broken again round
// it.
func (c *inlineContent) placeBeside(f *lineFloat, y float32, line int) {
	if line > 0 {
		y = c.pastCap(f, y)
	}
	f.at = c.flow.place(f.box, y, f.side, f.clearing, false)
	f.placed, f.line, f.first = true, line, line == 0
}

// pastCap is where f, which would start at y, starts: below the drop cap its lines go round
// where it goes to the same side, as in Chrome.
func (c *inlineContent) pastCap(f *lineFloat, y float32) float32 {
	if c.cap == nil || sideOf(c.cap.st.Float) != f.side || !some(c.capEnd) {
		return y
	}

	return max(y, c.capEnd)
}

// brClear is the clear of the br line l ends with, none where it ends otherwise, the end
// of an element the br is in included: the line after it starts below the floats it
// names, as Chrome's.
func (c *inlineContent) brClear(l line) computed.Clear {
	i := l.to - 2
	if !l.forced || i < l.from || c.pieces[i].kind != newline || !c.edgeAt(i+1, false) {
		return computed.ClearNone
	}
	b := c.runs[c.pieces[i].run].parent
	if b == nil || b.Node == nil || dom.TagOf(b.Node) != dom.Br || c.spans[c.pieces[i+1].span].box != b {
		return computed.ClearNone
	}
	return b.Style.Clear
}

// lines breaks the pieces greedily into lines no wider than width where they may wrap.
// unbounded is the width lines take for no width to fit: every break forced.
const unbounded = float32(1e30)

func (c *inlineContent) lines(width float32) []line {
	switch {
	case width >= unbounded && c.unbroken != nil:
		return c.unbroken
	case width < unbounded && c.broken != nil && c.brokenAt == width:
		return c.broken
	case width < unbounded && c.broken != nil && c.flowed && c.brokenAt-width < 0.01 && width-c.brokenAt < 0.01:
		// lines broken round floats stand for their width, however it was reached
		return c.broken
	case c.refits(width):
		c.refit(width)
		return c.broken
	}
	b := breaker{c: c}
	if width < unbounded {
		// the lines broken last, which these replace, leave their room
		b.out = c.broken[:0]
	}
	out := c.reshaped(c.styled(width, b.breakAll(width)))
	if width >= unbounded {
		c.unbroken = out
	} else {
		c.broken, c.brokenAt = out, width
	}
	return out
}

// shownLines are the lines the owner shows in a content box width wide: those its layout
// broke round floats, whatever it was measured at since, or lines.
func (c *inlineContent) shownLines(width float32) []line {
	if c.laid != nil && c.laidAt-width < 0.01 && width-c.laidAt < 0.01 {
		return c.laid
	}

	return c.lines(width)
}

// refits reports lines broken at brokenAt that break the same at width: none of them
// wrapped, every one fits the room width leaves it, and nothing of their break but that
// room read the width (no first-line styles, no balancing, no percentage indent, no
// bracket trimmed to fit, no floats gone round).
func (c *inlineContent) refits(width float32) bool {
	st := c.owner.st
	if c.broken == nil || c.flowed || c.brokenAt >= unbounded || width >= unbounded || c.hasFirst() ||
		c.owner.control != noControl || st.WrapStyle == computed.WrapBalance || st.WrapStyle == computed.WrapPretty ||
		hasPercent(st.TextIndent) {
		return false
	}
	delta := width - c.brokenAt
	last := len(c.broken) - 1
	for i, l := range c.broken {
		wrapped := !l.forced && i < last
		if wrapped || l.closed || l.width > l.avail+delta+layoutEpsilon {
			return false
		}
	}

	return true
}

// refit moves the kept lines' room to width, their break the same (refits).
func (c *inlineContent) refit(width float32) {
	delta := width - c.brokenAt
	for i := range c.broken {
		c.broken[i].avail += delta
	}
	c.brokenAt = width
}

// edgesIn are the margin, border and padding of sp in style st, resolved against basis,
// none at a side where an element blocks cut has no edge.
func (sp *inlineSpan) edgesIn(st *computed.Computed, basis float32) (rect, rect, rect) {
	m, p := edges(st.Margin, basis), edges(st.Padding, basis)
	b := rect{l: st.Border.Left, r: st.Border.Right, t: st.Border.Top, b: st.Border.Bottom}
	left, right := sp.noStart, sp.noEnd
	if st.Dir == computed.RTL {
		left, right = right, left
	}
	if left {
		m.l, b.l, p.l = 0, 0, 0
	}
	if right {
		m.r, b.r, p.r = 0, 0, 0
	}
	return m, b, p
}

// resizeEdge gives the edge piece i width w, and line as the other styles measure it:
// the first line's where the pieces stand in their own, their own otherwise.
func (c *inlineContent) resizeEdge(i int, w, line float32) {
	if c.firstPieces != nil && c.firstPieces[i].width != line {
		c.firstPieces[i].width = line
		c.broken, c.unbroken = nil, nil
	}
	if p := &c.pieces[i]; p.width != w {
		p.width = w
		c.broken, c.unbroken = nil, nil
	}
}

// resize gives piece i width w, as the first line measures it too, forgetting the lines
// broken at the old one.
func (c *inlineContent) resize(i int, w float32) {
	if c.firstPieces != nil {
		c.firstPieces[i].width = w
	}
	if p := &c.pieces[i]; p.width != w {
		p.width = w
		c.broken, c.unbroken = nil, nil
	}
}

func glued(k pieceKind) bool {
	return k == word || k == edge || k == emergency || k == marker || k == anchor || k == softHyphen
}

// emergencyBreak finds where to cut the unbreakable pieces [from, end) that fit no line:
// at the last emergency break that fits in width, or after the first grapheme. It returns
// the emergency piece's index and the width before it, false without such breaks.
func (c *inlineContent) emergencyBreak(from, end int, width float32) (int, bool) {
	take := -1
	acc := c.opened(from)
	for k := from; k < end; k++ {
		if c.pieces[k].kind == emergency {
			w := acc.end()
			if w > width && take >= 0 {
				break
			}
			if take < 0 || w <= width {
				take = k
			}
		}
		acc.step(c.pieces[k], 0)
	}
	return take, take >= 0
}

// metricsOf is st's font metrics, measured once per inline context and layout.
func (t *tree) metricsOf(c *inlineContent, st *computed.Computed) box.Metrics {
	if m, ok := c.metrics[st]; ok {
		return m
	}
	if c.metrics == nil {
		c.metrics = map[*computed.Computed]box.Metrics{}
	}
	m := t.fonts.Metrics(st.Font)
	if st.Stands() {
		m = central(m, c.unit)
	}
	c.metrics[st] = m
	return m
}

// central is metrics m about the central baseline, which vertical lines whose text may
// stand align their inline boxes on, as Chrome's: the room above and below it each half
// of the ascent and descent, in whole device pixels, the odd one above, unit the layout
// unit.
func central(m box.Metrics, unit float32) box.Metrics {
	px := unit / 64
	h := m.Ascent + m.Descent
	m.Descent = float32(math.Floor(float64(h*px)/2)) / px
	m.Ascent = h - m.Descent
	return m
}

// alphabetic is how far below the baseline the inline boxes of st align on its glyphs'
// alphabetic baseline stands: below the central one of vertical lines whose text may
// stand, else none.
func (t *tree) alphabetic(c *inlineContent, st *computed.Computed) float32 {
	if !st.Stands() {
		return 0
	}
	return t.fonts.Metrics(st.Font).Ascent - t.metricsOf(c, st).Ascent
}

// lineHeight is one run's line height and the baseline's place in it (half-leading above
// the ascent).
func (t *tree) lineHeight(c *inlineContent, st *computed.Computed) (float32, float32) {
	return LineHeight(t.metricsOf(c, st), st, PixelsPerPoint(t.fonts))
}

// LineHeight is the line height a face with metrics m takes in a run of style st, and
// the baseline's place in it, on a display of px device pixels per point.
func LineHeight(m box.Metrics, st *computed.Computed, px float32) (float32, float32) {
	h := m.Ascent + m.Descent + m.LineGap
	switch {
	case st.LineHeight.Normal:
	case st.LineHeight.Factor != 0:
		h = floorToUnit(st.LineHeight.Factor*st.Font.Size, 64*px)
	default:
		h = floorToUnit(st.LineHeight.Px, 64*px)
	}
	// Chrome puts half the leading above the glyphs, the rest below: halved in layout
	// units, truncated as C++ divides, then floored to device pixels.
	half := int64(math.Round(float64((h-m.Ascent-m.Descent)*64*px))) / 2
	return h, m.Ascent + float32(math.Floor(float64(half)/64))/px
}

// extent is what a box takes above and below a baseline.
type extent struct{ above, below float32 }

// with is e grown to hold o, whose baseline stands shift below e's.
func (e extent) with(o extent, shift float32) extent {
	return extent{max(e.above, o.above-shift), max(e.below, o.below+shift)}
}

// pendingAlign is a box whose vertical-align waits for another's size: text-top and
// text-bottom for its parent's content area, top and bottom for the line, or for the
// nearest box above it that is itself top or bottom aligned, as Chrome has it. The box is
// span, or the atomic inline of run when span is -1; by is the span it waits for, -1 for
// the line.
type pendingAlign struct {
	span, run, by int
	at            computed.VerticalAlign
	extent        extent
}

// lineBox is the height of line l and its baseline (CSS 2 section 10.8): the strut of
// the owner, then every inline box open on the line by its line height and every atomic
// inline by its margin box, each where its vertical-align puts it from its parent's
// baseline, and at last the boxes aligned to the line's top and bottom. It leaves the
// shift of each run and span of the line in them: from its parent's baseline as the
// boxes are sized, inner ones first, then from the line's.
func (t *tree) lineBox(c *inlineContent, l line) (float32, float32) {
	if l.phantom {
		return 0, 0
	}
	was := c.useFirst(l.first)
	defer c.useFirst(was)
	h, base := t.lineHeight(c, c.rootStyle())
	root := extent{base, h - base}
	if m := c.listMarker(); m != nil && l.from == 0 {
		// an outside ::marker of its own style pushes the item's first line down to
		// hold its top, its bottom left to overflow, as Chrome places it
		_, mb := t.lineHeight(c, m)
		root.above = max(root.above, mb)
	}
	if l.from == 0 {
		root.above = max(root.above, t.outsidePictureTop(c))
	}
	c.stamp++
	c.pending = c.pending[:0]
	lo, hi := t.openBoxes(c, l, &root)
	for k := lo; k <= hi; k++ {
		sp := c.spans[k]
		if sp.line != c.stamp {
			continue
		}
		t.alignPending(c, k, &sp.extent)
		shift, ok := t.shiftOf(c, sp.st, c.styleAt(sp.up), sp.extent)
		if !ok {
			c.pending = append(c.pending,
				pendingAlign{span: k, by: c.aligner(sp.st, sp.up), at: sp.st.VerticalAlign, extent: sp.extent})
			continue
		}
		sp.shift = shift
		c.moved = c.moved || shift != 0
		into := &root
		if sp.up >= 0 {
			into = &c.spans[sp.up].extent
		}
		*into = into.with(sp.extent, shift)
	}
	t.whereTheyStood(c, lo, hi, &root)
	t.alignPending(c, -1, &root)
	if !c.moved {
		return root.above + root.below, root.above
	}
	for k := hi; k >= lo; k-- {
		if sp := c.spans[k]; sp.line == c.stamp && sp.up >= 0 {
			sp.shift += c.spans[sp.up].shift
		}
	}
	for i := l.from; i < l.to; i++ {
		p := c.pieces[i]
		if p.kind == marker || p.kind == anchor || p.kind == edge {
			continue
		}
		r := c.runs[p.run]
		switch {
		case r.span < 0 && r.atomic == nil:
			r.shift = 0
		case r.span < 0:
		case r.atomic == nil:
			r.shift = c.spans[r.span].shift
		default:
			r.shift += c.spans[r.span].shift
		}
	}
	return root.above + root.below, root.above
}

// whereTheyStood counts in root, as Chrome does, each span of the line inside a top or
// bottom aligned one that makes a box of its own in Chrome's fragments (one holding an
// atomic inline, or with a background, a border, padding or a margin): by its line height,
// where the shifts between the two put it from the line's baseline, as if the top or
// bottom box stood on it.
func (t *tree) whereTheyStood(c *inlineContent, lo, hi int, root *extent) {
	for k := lo; k <= hi; k++ {
		sp := c.spans[k]
		if sp.line != c.stamp || (sp.holds != c.stamp && !ownBox(sp)) {
			continue
		}
		var shift float32
		j := k
		for ; j >= 0; j = c.spans[j].up {
			at := c.spans[j].st.VerticalAlign
			if at == computed.AlignTop || at == computed.AlignBottom {
				break
			}
			shift += c.spans[j].shift
		}
		if j < 0 || j == k || shift == 0 {
			continue
		}
		h, base := t.lineHeight(c, sp.st)
		*root = root.with(extent{base, h - base}, shift)
	}
}

// ownBox reports whether sp paints something of its own round its text.
func ownBox(sp *inlineSpan) bool {
	return sp.margin != (rect{}) || sp.border != (rect{}) || sp.padding != (rect{}) || sp.st.Background.A > 0 ||
		len(sp.st.BackgroundImages) > 0
}

// openBoxes starts line l's alignment: each span open on it takes its line height, stamped
// with the line (the first and last of them returned), and each atomic inline and fallback
// face is counted in the box holding it, root for the line's own, or left pending.
func (t *tree) openBoxes(c *inlineContent, l line, root *extent) (int, int) {
	lo, hi := len(c.spans), -1
	for i := l.from; i < l.to; i++ {
		p := c.pieces[i]
		if p.kind == marker && c.mark != nil {
			// an item's marker inside it is an inline box of its own style
			mh, mb := t.lineHeight(c, c.mark.st)
			*root = root.with(extent{max(mb, c.mark.picture.Y), mh - mb}, 0)
		}
		if p.kind == marker || p.kind == anchor {
			continue
		}
		k := p.span
		if p.kind != edge {
			k = c.runs[p.run].span
		}
		for j := k; j >= 0 && c.spans[j].line != c.stamp; j = c.spans[j].up {
			sp := c.spans[j]
			sh, sb := t.lineHeight(c, sp.st)
			sp.line, sp.extent, sp.shift = c.stamp, extent{sb, sh - sb}, 0
			lo, hi = min(lo, j), max(hi, j)
		}
		if p.kind == edge {
			continue
		}
		into := root
		if k >= 0 {
			into = &c.spans[k].extent
		}
		r := c.runs[p.run]
		if a := r.atomic; a != nil {
			if k >= 0 {
				c.spans[k].holds = c.stamp
			}
			top := a.margin.t + a.baseline
			e := extent{top, a.height + a.margin.vertical() - top}
			if shift, ok := t.shiftOf(c, r.st, c.styleAt(k), e); ok {
				r.shift = shift
				c.moved = c.moved || shift != 0
				*into = into.with(e, shift)
			} else {
				c.pending = append(c.pending,
					pendingAlign{span: -1, run: p.run, by: c.aligner(r.st, k), at: r.st.VerticalAlign, extent: e})
			}
		} else if m, ok := t.fallbackMetrics(c, p, r.st); ok {
			fh, fb := LineHeight(m, r.st, PixelsPerPoint(t.fonts))
			*into = into.with(extent{fb, fh - fb}, 0)
		}
	}
	return lo, hi
}

// outsidePictureTop is how far above the baseline the outside picture marker of the list
// item whose lines c holds stands: the first line holds it, as Chrome's; 0 for no such
// marker.
func (t *tree) outsidePictureTop(c *inlineContent) float32 {
	if c.outside || !c.owner.st.ListItem || c.owner.st.ListInside {
		return 0
	}
	mark, ok := t.markerOf(c.owner)
	if !ok {
		return 0
	}

	return mark.picture.Y
}

// listMarker is the ::marker style a rule gives the list item whose lines c holds,
// nil for content of another owner or a marker in the item's own style.
func (c *inlineContent) listMarker() *computed.Computed {
	n := c.owner.box.Node
	if n == nil || !c.owner.st.ListItem || dom.TagOf(n) == dom.Summary || c.owner.st.ListStyle == computed.ListNone &&
		!dom.Data(n).HasMarkerText() {
		return nil
	}
	return dom.Data(n).Marker()
}

// styleAt is the style of span k, the owner's for -1.
func (c *inlineContent) styleAt(k int) *computed.Computed {
	if k < 0 {
		return c.rootStyle()
	}
	return c.spans[k].st
}

// shiftOf is how far below its parent's baseline vertical-align puts the baseline of a
// box of style st taking e around it, false for the values that wait for the parent's
// size or the line's.
func (t *tree) shiftOf(c *inlineContent, st, parent *computed.Computed, e extent) (float32, bool) {
	switch st.VerticalAlign {
	case computed.AlignBaselineText:
	case computed.AlignSub:
		return scriptShift(parent.Font.Size, 5, PixelsPerPoint(t.fonts)), true
	case computed.AlignSuper:
		return -scriptShift(parent.Font.Size, 3, PixelsPerPoint(t.fonts)), true
	case computed.AlignLength:
		h, _ := t.lineHeight(c, st)
		return -st.VerticalShift.At(h), true
	case computed.AlignMiddle:
		return (e.above-e.below)/2 - t.metricsOf(c, parent).XHeight/2, true
	case computed.AlignBaselineMiddle:
		return (e.above - e.below) / 2, true
	case computed.AlignTextTop, computed.AlignTextBottom, computed.AlignTop, computed.AlignBottom:
		return 0, false
	}
	return 0, true
}

// scriptShift is how far sub (by 5) or super (by 3) moves a box from its parent's
// baseline, as Blink works it out in device pixels: a share of the font size and one
// pixel more, cut to the layout unit.
func scriptShift(size, by, px float32) float32 {
	return float32(math.Trunc(float64((size*px/by+1)*64))) / 64 / px
}

// aligner is the box that places a box of style st inside span up once sized: its parent
// for text-top and text-bottom, else the nearest span above that is top or bottom aligned.
func (c *inlineContent) aligner(st *computed.Computed, up int) int {
	if st.VerticalAlign == computed.AlignTextTop || st.VerticalAlign == computed.AlignTextBottom {
		return up
	}
	for ; up >= 0; up = c.spans[up].up {
		if at := c.spans[up].st.VerticalAlign; at == computed.AlignTop || at == computed.AlignBottom {
			break
		}
	}
	return up
}

// alignPending places the boxes waiting for span by (the line for -1), which takes e so
// far: text-top and text-bottom ones on its content area, then top and bottom ones on e
// grown to hold the tallest of them, above for a bottom one and below otherwise.
func (t *tree) alignPending(c *inlineContent, by int, e *extent) {
	m := t.metricsOf(c, c.styleAt(by))
	var top, bottom float32
	for i := range c.pending {
		p := &c.pending[i]
		if p.by != by {
			continue
		}
		switch p.at {
		case computed.AlignTextTop:
			c.settle(p, e, p.extent.above-m.Ascent)
		case computed.AlignTextBottom:
			c.settle(p, e, m.Descent-p.extent.below)
		case computed.AlignTop:
			top = max(top, p.extent.above+p.extent.below)
		case computed.AlignBottom:
			bottom = max(bottom, p.extent.above+p.extent.below)
		case computed.AlignBaselineText, computed.AlignSub, computed.AlignSuper, computed.AlignMiddle, computed.AlignLength,
			computed.AlignBaselineMiddle:
		}
	}
	grown := *e
	switch {
	case max(top, bottom) <= grown.above+grown.below:
	case bottom > top:
		grown.above = bottom - grown.below
	default:
		grown.below = top - grown.above
	}
	for i := range c.pending {
		p := &c.pending[i]
		if p.by != by {
			continue
		}
		switch p.at {
		case computed.AlignTop:
			c.settle(p, e, p.extent.above-grown.above)
		case computed.AlignBottom:
			c.settle(p, e, grown.below-p.extent.below)
		case computed.AlignBaselineText, computed.AlignSub, computed.AlignSuper, computed.AlignMiddle, computed.AlignLength,
			computed.AlignTextTop, computed.AlignTextBottom, computed.AlignBaselineMiddle:
		}
	}
}

// settle puts p's baseline shift below that of the box it waited for, which takes e. A
// shifted box between the two moves p again, out of the room e made for it, as in Chrome.
func (c *inlineContent) settle(p *pendingAlign, e *extent, shift float32) {
	*e = e.with(p.extent, shift)
	c.moved = true
	if p.span >= 0 {
		c.spans[p.span].shift = shift
		return
	}
	c.runs[p.run].shift = shift
}

// fallbackMetrics is the metrics of the fallback faces a word draws with, when the fonts
// have fallbacks and its text needs them: Chrome stretches a line-height: normal line to
// fit them, and ignores them under any other line-height. They are about the central
// baseline where st's are (metricsOf).
func (t *tree) fallbackMetrics(c *inlineContent, p piece, st *computed.Computed) (box.Metrics, bool) {
	ff, ok := t.fonts.(box.FallbackFonts)
	if !ok || p.kind != word || !st.LineHeight.Normal {
		return box.Metrics{}, false
	}
	if asciiText(p.text) && !t.asciiFallsBack(ff, st) {
		return box.Metrics{}, false
	}
	m, ok := ff.FallbackMetrics(st.Font, p.text)
	if ok && st.Stands() {
		m = central(m, c.unit)
	}
	return m, ok
}

// asciiPrintables is every printable ASCII character: what asciiFallsBack asks about.
const asciiPrintables = " !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`" +
	"abcdefghijklmnopqrstuvwxyz{|}~"

// asciiFallsBack reports whether some ASCII text in style st draws with a fallback face:
// asked once a layout for each style, over every printable ASCII character, since a
// word of them falls back only where they all do.
func (t *tree) asciiFallsBack(ff box.FallbackFonts, st *computed.Computed) bool {
	if falls, ok := t.asciiFallback[st]; ok {
		return falls
	}
	if t.asciiFallback == nil {
		t.asciiFallback = map[*computed.Computed]bool{}
	}

	_, falls := ff.FallbackMetrics(st.Font, asciiPrintables)
	t.asciiFallback[st] = falls

	return falls
}

// asciiText reports whether s is ASCII alone.
func asciiText(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}

	return true
}

// lineRoom is how wide the lines are broken in avail, for content minW to maxW wide. sized
// tells the box has a width of its own; one that takes its content's is no narrower than
// minW, nor are its lines, unless its max-width is.
func (c *inlineContent) lineRoom(avail, minW, maxW float32, sized bool) float32 {
	if !sized {
		return max(min(avail, maxW), fmin(minW, c.widest))
	}
	if c.hangsOnParent() {
		return avail
	}

	return min(avail, maxW)
}

// settledLines are the lines of c, lineW wide, its ruby columns laid out as they stand on them.
func (t *tree) settledLines(c *inlineContent, lineW float32, parent size) []line {
	ls := c.lines(lineW)
	for range 3 {
		if !t.settleColumns(c, ls, def(lineW), parent) {
			break
		}
		if c.flow != nil {
			c.broken, c.brokenAt = t.flowLines(c, lineW), lineW
		}
		ls = c.lines(lineW)
	}

	return ls
}

// measure is the inline content's size and baselines, Taffy's measure function for text.
// Lines break at the available width; content wider than that (a word that breaks only
// with overflow-wrap, or not at all) widens the size it reports; lineRoom says whether it
// widens the lines too.
func (t *tree) measure(c *inlineContent, known size, avail spaces, parent size, clamp int) (size, float32, float32,
	int) {
	c.unsettleColumns()
	minW, maxW := t.contentWidths(c, parent)
	w := known.w
	lineW := w
	if !some(w) {
		switch avail.w.kind {
		case minContent:
			lineW = minW
		case maxContent:
			lineW = maxW
		case definite:
			lineW = c.lineRoom(avail.w.v, minW, maxW, some(parent.w))
		}
		w = max(lineW, minW)
	}
	if !some(parent.w) {
		parent.w = w
	}
	t.sizeAtomics(c, def(lineW), parent)
	c.clampTo(clamp)
	var cleared float32
	if c.flow != nil {
		c.broken, c.brokenAt = t.flowLines(c, lineW), lineW
		cleared = c.clearedAfter
	}
	var h float32
	first, last := none, none
	ls := tallLines(t.settledLines(c, lineW, parent))
	for i, l := range ls {
		if clamp > 0 && i == clamp {
			break
		}
		lh, lb := t.lineBox(c, l)
		if c.owner.st.Mode == computed.VerticalLR {
			// the line's over side is the frame's bottom, as turnLines mirrors it
			lb = lh - lb
		}
		h += l.push
		if i == 0 {
			first = h + lb
		}
		last = h + lb
		h += lh
	}
	shown := ls
	if clamp > 0 && clamp < len(ls) {
		shown = ls[:clamp]
	} else {
		h += cleared
	}
	if top, end := t.trims(c, shown); top != 0 || end != 0 {
		h -= top + end
		first, last = first-top, last-top
	}
	if some(known.h) {
		h = known.h
	}
	return size{w, h}, first, last, len(ls)
}

// trims is how far text-box-trim moves the owner's content edges in, past the half-leading
// and the room above and below the text-box-edge its first line's and its last line's
// root inline boxes keep: off the top of the first line and the bottom of the last.
func (t *tree) trims(c *inlineContent, ls []line) (float32, float32) {
	ls = tallLines(ls)
	if c == nil || len(ls) == 0 {
		return 0, 0
	}
	start, end := trimmed(c.owner)
	if start == nil && end == nil {
		return 0, 0
	}
	st := c.owner.st
	m := t.metricsOf(c, st)
	var top, bottom float32
	if start != nil && !c.startsUnderCap(ls[0]) {
		_, lb := t.lineBox(c, ls[0])
		top = t.trimmedOver(c, lb)
	}
	if end != nil {
		lh, lb := t.lineBox(c, ls[len(ls)-1])
		bottom = lh - lb - underEdge(m, end.st.TextBoxEdge)
	}
	return top, bottom
}

// trimmedOver is how far text-box-trim moves a first line down whose baseline is over below
// its top, 0 where nothing trims it.
func (t *tree) trimmedOver(c *inlineContent, over float32) float32 {
	start, _ := trimmed(c.owner)
	if start == nil {
		return 0
	}

	return over - overEdge(t.metricsOf(c, c.owner.st), start.st.TextBoxEdge) + c.raise()
}

// raise is how far the drop cap c's lines go round stands over the first, 0 without one.
func (c *inlineContent) raise() float32 {
	if c.cap == nil || c.unindented {
		return 0
	}

	return c.cap.st.InitialLetter.Raise
}

// startsUnderCap reports whether l, c's first line, found no room beside the drop cap and
// stands under it. Nothing is trimmed off it then, as in Chrome.
func (c *inlineContent) startsUnderCap(l line) bool {
	return c.cap != nil && some(c.capEnd) && c.flowTop+l.push >= c.capEnd-fitTolerance
}

// overEdge is how far above the baseline text-box-edge's edge over the text stands in
// a face of metrics m, and underEdge how far below it its edge under the text does.
func overEdge(m box.Metrics, e computed.TextBoxEdge) float32 {
	switch {
	case e.Named && e.Over == computed.EdgeCap:
		return m.CapHeight
	case e.Named && e.Over == computed.EdgeEx:
		return m.XHeight
	}
	return m.Ascent
}

func underEdge(m box.Metrics, e computed.TextBoxEdge) float32 {
	if e.Named && e.Under == computed.EdgeAlphabetic {
		return 0
	}
	return m.Descent
}

// trimmed is the block whose text-box-trim trims the first line of n's lines, and the
// one trimming their last, nil for none: n's own, or one round it that n is the first
// (or the last) block in the flow of, no padding nor border between, as Chrome's first
// formatted line.
func trimmed(n *node) (*node, *node) {
	var start, end *node
	for k, first, last := n, true, true; k != nil && (first || last); k = k.parent {
		trim := k.st.TextBoxTrim
		if first && (trim == computed.TrimStart || trim == computed.TrimBoth) && start == nil {
			start = k
		}
		if last && (trim == computed.TrimEnd || trim == computed.TrimBoth) && end == nil {
			end = k
		}
		p := k.parent
		if p == nil || !flowsBlocks(p) || !inFlow(k) {
			break
		}
		first = first && k.st.Padding.Top.Px == 0 && k.st.Border.Top == 0 && firstInFlow(p) == k
		last = last && k.st.Padding.Bottom.Px == 0 && k.st.Border.Bottom == 0 && lastInFlow(p) == k
	}
	return start, end
}

// flowsBlocks reports whether n lays its children out as blocks in a flow.
func flowsBlocks(n *node) bool {
	d := n.st.Display
	return n.inline == nil && (d == computed.Block || d == computed.InlineBlock) && !n.st.Table && n.st.TablePart == 0
}

func inFlow(n *node) bool {
	return n.st.Float == computed.FloatNone && !outOfFlow(n.st.Position)
}

// firstInFlow and lastInFlow are n's first and last children in its flow, the room of a
// raised drop cap left out.
func firstInFlow(n *node) *node {
	for _, k := range n.kids {
		if inFlow(k) && !k.raisedRoom {
			return k
		}
	}
	return nil
}

func lastInFlow(n *node) *node {
	for i := len(n.kids) - 1; i >= 0; i-- {
		if inFlow(n.kids[i]) {
			return n.kids[i]
		}
	}
	return nil
}

// placeText lays the text out at the owner's content width and places its atomic inlines.
func (t *tree) placeText(n *node, s size, inset rect) {
	c := n.inline
	content := s.w - inset.horizontal()
	t.sizeAtomics(c, def(content), size{content, none})
	ls := c.shownLines(content)
	y := t.textTop(n, ls, inset.t, s.h-inset.vertical())
	// the spans' parts on the lines place the out-of-flow boxes they hold (containingSpan)
	gathers := len(c.oofs) > 0 || c.placesCut || c.atomicsHandUp()
	if gathers {
		c.parts.reset(len(c.spans))
		c.lineBoxes = c.lineBoxes[:0]
	}
	for li, l := range ls {
		lh, lb := t.lineBox(c, l)
		was := c.useFirst(l.first)
		y += l.push
		off, perGap := c.align(n.st, l, li == len(ls)-1, l.avail-l.width)
		start := inset.l + l.x + off
		shown, order := c.ordered(l)
		if gathers {
			c.parts.newLine()
			t.spanRects(c, l, shown, order, start, perGap, y, lb, false)
			c.lineBoxes = append(c.lineBoxes, span{y, y + lh})
		}
		at := c.penOn(l, start)
		for _, p := range shown {
			x := at.step(p, perGap)
			if p.kind == anchor {
				c.standAt(p, l, point{x, y}, start, lh, inset.l, content)
			}
			if p.kind == atomic {
				a := c.runs[p.run].atomic
				l := &a.node.unrounded
				l.location = point{x + a.margin.l, y + lb + c.runs[p.run].shift - a.baseline}
				if n.st.Mode == computed.VerticalLR {
					// its line's over side is the page's right, as turnLines mirrors the text:
					// its margin box mirrored across the line, its margins on their sides
					l.location.y = 2*y + lh - l.location.y - a.height - a.margin.b + a.margin.t
				}
				st := a.node.st
				moved := inlineOffset(st, size{content, c.height})
				for k := c.runs[p.run].span; k >= 0; k = c.spans[k].up {
					moved = moved.Add(inlineOffset(c.spans[k].st, size{content, c.height}))
				}
				l.location = point{l.location.x + moved.X, l.location.y + moved.Y}
				l.margin = a.margin
				l.size = size{a.width, a.height}
				l.padding = edges(st.Padding, content)
				l.border = a.node.borders()
				g := scrollbarGutter(st)
				l.scrollbar = size{g.x, g.y}
				l.overflow = a.overflow
			}
		}
		c.useFirst(was)
		y += lh
	}
	for _, o := range c.oofs {
		c.containingSpan(o, size{content, c.height})
	}
	c.containHandedUp(size{content, c.height})
}

// standAt notes the static place of the out-of-flow box p anchors at at on line l, which
// starts at start and is lh tall, in content from left.
func (c *inlineContent) standAt(p piece, l line, at point, start, lh, left, content float32) {
	k := c.anchors[p.span].node
	o := c.oofs[k]
	o.static = c.staticOf(k, l, p.span, at, start, lh, left, content)
	o.tall = lh
	o.byRight = c.standsByRight(k, p.level)
}

// staticFor is where k, o's box, stands by its self-alignment among the lines of owner: at
// the point its line has got to along it, and in the height of the line across. As in Chrome
// its sides are those of a left-to-right container of owner's writing mode, whatever the
// direction of the lines: left is the start.
func (o *inlineOOF) staticFor(k, owner *node) (staticPosition, staticPosition) {
	lines := gridFrame{mode: frameOfGrid(owner).mode}
	across := align(sidedIn(k.st.JustifySelf, k, lines, horizontal))
	down := align(sidedIn(k.st.AlignSelf, k, lines, vertical))
	x := staticFromAlignment(across, span{o.static.x, o.static.x})
	y := staticFromAlignment(down, span{o.static.y, o.static.y + o.tall})
	if o.byRight {
		x.align.keyword, x.align.fallback = flipEdge(x.align.keyword), flipEdge(x.align.fallback)
	}

	return x, y
}

// standsByRight reports whether out-of-flow box k, of bidi level level on its line, stands
// with its right edge at its static place: an inline-level one where the text runs from
// the right there, a block-level one where the lines do.
func (c *inlineContent) standsByRight(k *node, level bidi.Level) bool {
	if k.st.StaticInline {
		return level%2 == 1
	}

	return c.owner.st.Dir == computed.RTL
}

// staticOf is the static place of out-of-flow box k anchored at at on line l, which
// starts at start and is lh tall, in content from left: there for an inline-level one;
// a block-level one starts a line, below this one when content is before it, at its
// start, the right in a right-to-left block.
func (c *inlineContent) staticOf(k *node, l line, span int, at point, start, lh, left, content float32) point {
	if k.st.StaticInline {
		return at
	}
	static := point{left, at.y}
	if c.owner.st.Dir == computed.RTL {
		static.x = left + content
	}
	if at.x > start && c.owner.st.Dir != computed.RTL || c.showsBefore(l, span) {
		static.y += lh
	}
	return static
}

// showsBefore reports whether anything stands before the anchor of out-of-flow box k
// on line l, in the content's order: something with a width, or the start of an inline
// box with a margin, a border or padding at its start, whatever they add up to, as
// Chrome counts a line that isn't empty.
func (c *inlineContent) showsBefore(l line, k int) bool {
	for _, p := range c.pieces[l.from:l.to] {
		if p.kind == anchor && p.span == k {
			return false
		}
		if p.width > 0 {
			return true
		}
		if p.kind == edge && p.start && c.framedStart(c.spans[p.span]) {
			return true
		}
	}
	return false
}

// framedStart reports an inline box with a margin, a border or padding at its start.
func (c *inlineContent) framedStart(sp *inlineSpan) bool {
	if c.owner.st.Dir == computed.RTL {
		return sp.margin.r != 0 || sp.border.r != 0 || sp.padding.r != 0
	}
	return sp.margin.l != 0 || sp.border.l != 0 || sp.padding.l != 0
}

// containingSpan makes the nearest positioned span holding o its containing block. o's
// static place moves with the spans holding it; cb is what their offsets' percentages
// are of.
func (c *inlineContent) containingSpan(o *inlineOOF, cb size) {
	o.positioned = false
	for k := o.span; k >= 0; k = c.spans[k].up {
		moved := inlineOffset(c.spans[k].st, cb)
		o.static = point{o.static.x + moved.X, o.static.y + moved.Y}
	}
	if area, ok := c.positionedArea(o.span, cb); ok {
		o.areaAt = area.offset
		o.areaSize = area.size
		o.positioned = true
	}
}

// positionedArea is the containing block the nearest positioned span from span k up
// makes, false where none is, where it is on no line, or where blocks cut it, which its
// container's layout then answers for (containInCuts): the box from the start of its
// first fragment's padding box to the end of its last one's, as CSS defines it for an
// inline element, moved with the spans position: relative moves round it.
func (c *inlineContent) positionedArea(k int, cb size) (oofArea, bool) {
	for ; k >= 0; k = c.spans[k].up {
		sp := c.spans[k]
		if sp.st.Position == computed.Static {
			continue
		}
		first, last, ok := c.endsOf(k)
		if !ok || sp.cut != nil {
			return oofArea{}, false
		}
		moved := geom.Vec2{}
		for j := k; j >= 0; j = c.spans[j].up {
			moved = moved.Add(inlineOffset(c.spans[j].st, cb))
		}
		area := areaBetween(first, last, c.owner.st.Dir)
		area.offset = point{area.offset.x + moved.X, area.offset.y + moved.Y}

		return area, true
	}

	return oofArea{}, false
}

// endsOf is what span k has on its first line and on its last one, inside its borders at
// their start and at their end, false where it is on no line.
func (c *inlineContent) endsOf(k int) (geom.Rect, geom.Rect, bool) {
	frags := c.parts.lines[k]
	if len(frags) == 0 {
		return geom.Rect{}, geom.Rect{}, false
	}
	for len(frags) > 1 && frags[len(frags)-1].phantom {
		// the line of no height after a last break places nothing
		frags = frags[:len(frags)-1]
	}
	sp := c.spans[k]
	mode := frameOf(c.owner)
	first := c.acrossLine(onLine(frags, frags[0].line), mode)
	last := c.acrossLine(onLine(frags, frags[len(frags)-1].line), mode)
	first.Y += sp.border.t
	last.H -= sp.border.b
	if c.owner.st.Dir == computed.RTL {
		first.W -= sp.border.r
		last.X, last.W = last.X+sp.border.l, last.W-sp.border.l

		return first, last, true
	}
	first.X, first.W = first.X+sp.border.l, first.W-sp.border.l
	last.W -= sp.border.r

	return first, last, true
}

// onLine is the box round the frags on line, which has several where its text runs both ways.
// One without a width, as of a space dropped at the line's end, counts only when alone.
func onLine(frags []spanLine, line int) geom.Rect {
	var round geom.Rect
	found := false
	for _, f := range frags {
		if f.line != line || found && f.r.W == 0 {
			continue
		}
		round = unionRect(round, f.r, found && round.W > 0)
		found = true
	}

	return round
}

// writeText writes the fragments of the laid-out text into the box tree.
func (t *tree) writeText(n *node) {
	for p := n; p != nil; p = p.parent {
		if p.st.Display == computed.DisplayNone {
			return
		}
	}
	c := n.inline
	for _, s := range c.spans {
		s.box.Children = s.box.Children[:0]
		s.box.Settled = false
	}
	for _, r := range c.runs {
		if r.atomic == nil {
			r.box.Lines = r.box.Lines[:0]
			r.box.Settled = false
		}
	}
	for _, m := range []*box.Box{c.back, c.marker} {
		if m != nil {
			m.Settled = false
		}
	}
	f := n.final
	inset := f.padding.add(f.border)
	content := f.size.w - inset.horizontal() - f.scrollbar.w
	if !frameOf(n).Vertical() {
		ge := gutterEdges(n.st, point{x: f.scrollbar.w, y: f.scrollbar.h})
		inset.l, inset.r = inset.l+ge.l, inset.r+ge.r
	}
	if cs := n.columns; cs != nil {
		content = cs.width
	}
	t.sizeAtomics(c, def(content), size{content, none})
	runRects := t.writeLines(n, c, inset, content)
	cb := size{content, c.height}
	if mode := frameOf(n); mode.Vertical() {
		// the box's size, cut by columns the union of its parts
		turnLines(c, size{n.box.Size.Y, n.box.Size.X}, mode, runRects)
		cb = cb.across()
	}
	// origin is where the span k, -1 for the block, has its children's places from
	origin := func(k int) geom.Vec2 {
		if k >= 0 && c.parts.seen[k] {
			r := c.parts.rects[k]
			return geom.Vec2{X: r.X, Y: r.Y}
		}
		return geom.Vec2{}
	}
	placeSpans(c, origin, cb)
	t.attachInline(n, c, runRects, origin)
}

// placeSpans gives each span its box from the rectangles its lines took (c.parts).
func placeSpans(c *inlineContent, origin func(int) geom.Vec2, cb size) {
	for k, s := range c.spans {
		r := c.parts.rects[k]
		o := origin(s.up)
		s.box.Pos = geom.Vec2{X: r.X - o.X, Y: r.Y - o.Y}.Add(inlineOffset(s.box.Style, cb))
		s.box.Size = geom.Vec2{X: r.W, Y: r.H}
		mode := frameOf(c.owner)
		m, b, p := pageEdges(s.margin, mode), pageEdges(s.border, mode), pageEdges(s.padding, mode)
		s.box.Margin = box.Edges{Top: m.t, Right: m.r, Bottom: m.b, Left: m.l}
		s.box.Border = box.Edges{Top: b.t, Right: b.r, Bottom: b.b, Left: b.l}
		s.box.Padding = box.Edges{Top: p.t, Right: p.r, Bottom: p.b, Left: p.l}
		s.box.Fragments, s.box.Ends, s.box.Hidden = s.box.Fragments[:0], s.box.Ends[:0], c.parts.hidden[k]
		parts := c.parts.lines[k]
		moved := false
		for i, f := range parts {
			s.box.Fragments = append(s.box.Fragments, geom.Rect{X: f.r.X - r.X, Y: f.r.Y - r.Y, W: f.r.W, H: f.r.H})
			var usual box.Ends
			if i == 0 {
				usual |= box.LeftEnd
			}
			if i == len(parts)-1 {
				usual |= box.RightEnd
			}
			moved = moved || f.ends != usual
		}
		switch {
		case s.box.Style.ClonesDecoration:
			s.box.Ends = endsOnPage(parts, mode)
		case moved && c.reorders && !mode.Vertical():
			for _, f := range parts {
				s.box.Ends = append(s.box.Ends, f.ends)
			}
		}
	}
}

// attachInline places each run's box over its fragments and appends the runs, spans and
// marker to their parents, in order.
func (t *tree) attachInline(n *node, c *inlineContent, runRects []geom.Rect, origin func(int) geom.Vec2) {
	add := func(parent, child *box.Box) { parent.Append(child) }
	opens := c.parts.opening(c.spans)
	openAt := func(i int) {
		for len(opens) > 0 && c.spans[opens[0]].first == i {
			k := opens[0]
			opens = opens[1:]
			c.spans[k].box.Shuffled = n.shuffled()
			add(c.spans[k].parent, c.spans[k].box)
		}
	}
	if c.back != nil {
		add(n.box, c.back)
	}
	if c.marker != nil && !c.outside {
		add(n.box, c.marker)
	}
	for i, r := range c.runs {
		openAt(i)
		if r.atomic != nil {
			continue
		}
		rr := runRects[i]
		o := origin(r.span)
		r.box.Pos = geom.Vec2{X: rr.X - o.X, Y: rr.Y - o.Y}
		r.box.Size = geom.Vec2{X: rr.W, Y: rr.H}
		if r.box.Node != nil {
			t.place(r.box.Node, r.box)
		}
		across := rr.Y
		if r.box.Style.Mode.Vertical() {
			across = rr.X
		}
		for j := range r.box.Lines {
			r.box.Lines[j].Rect.X -= rr.X
			r.box.Lines[j].Rect.Y -= rr.Y
			r.box.Lines[j].Baseline -= across
		}
		if len(r.box.Lines) > 0 {
			r.box.Baseline = r.box.Lines[0].Baseline
		}
		add(r.parent, r.box)
	}
	openAt(len(c.runs))
}

// writeLines writes each line's fragments into its runs' boxes, and returns the rectangles
// the runs and spans took, and how many of each span's lines are past a line-clamp's last.
func (t *tree) writeLines(n *node, c *inlineContent, inset rect, content float32) []geom.Rect {
	f := n.final
	ellipsis := n.st.Ellipsis && n.st.Overflow.Width != computed.Visible
	runRects, seen := c.parts.runs(len(c.runs))
	c.parts.reset(len(c.spans))
	c.back = nil
	c.lineBoxes = c.lineBoxes[:0]
	c.clampTo(n.clamp.shown)
	ls := c.shownLines(content)
	y := t.textTop(n, ls, inset.t, f.size.h-inset.vertical()-f.scrollbar.h)
	for li, l := range ls {
		lh, lb := t.lineBox(c, l)
		was := c.useFirst(l.first)
		y += l.push
		flowY := y
		if n.frag != nil {
			dx, dy := n.frag.lineShift(y)
			l.x += dx
			y += dy
		}
		off, perGap := c.align(n.st, l, li == len(ls)-1, l.avail-l.width)
		x := inset.l + l.x + off
		if c.direction(n.st, l) == computed.RTL {
			// what hangs at the line's end shows past it, on the left
			x -= l.hang
		}
		if c.outside {
			c.markerLine.X, c.markerLine.W = inset.l+l.x, l.avail
		}
		pieces, order := c.ordered(l)
		if c.firstOn {
			t.backOf(c, n, geom.Rect{X: x, Y: y, W: l.width, H: lh}, lb)
		}
		past := n.clamp.shown > 0 && li >= n.clamp.shown && n.clamp.hides
		discardAtomics(c, pieces, past)
		t.spanRects(c, l, pieces, order, x, perGap, y, lb, past)
		switch {
		case past:
			pieces = nil
		case n.clamp.ellipsis && li == n.clamp.shown-1 && len(c.runs) > 0:
			pieces, x = t.ellipsizeClamped(n, c, l, pieces, x, perGap)
		case ellipsis && l.width-l.repeated > l.avail && len(c.runs) > 0:
			pieces, x = t.ellipsizeLine(n, c, pieces, x, inset.l+l.x, l.avail)
		}
		t.writeRuns(c, pieces, geom.Rect{X: x, Y: y, H: lh}, lb, l.indent+l.beside, perGap, runRects, seen, c.tailOf(l))
		c.lineBoxes = append(c.lineBoxes, span{y, y + lh})
		c.useFirst(was)
		y = flowY + lh
	}
	return runRects
}

// discardAtomics marks the atomic inlines among a line's pieces as past
// the last line a line-clamp shows, or not: laid out, never drawn, as the
// line's text. It clears the mark too, as a kept node may carry one from
// an earlier layout; the other writers of the mark are floats and
// anchor-positioned boxes, never an atomic inline.
func discardAtomics(c *inlineContent, pieces []piece, past bool) {
	for _, p := range pieces {
		if p.kind != atomic {
			continue
		}
		n := c.runs[p.run].atomic.node
		n.discarded = past
	}
}

// writeRuns writes the fragments of a line's pieces into their runs' boxes, the line
// at at (its width aside) with its baseline lb, and grows each run's rectangle in rects.
func (t *tree) writeRuns(c *inlineContent, pieces []piece, at geom.Rect, lb, indent, perGap float32,
	rects []geom.Rect, seen []bool, tail lineTail) {
	y, lh := at.Y, at.H
	walk := c.penOn(line{indent: indent}, at.X)
	for i := 0; i < len(pieces); {
		run := pieces[i].run
		if k := pieces[i].kind; k == atomic || k == edge || k == marker || k == anchor || k == tab || k == newline ||
			(k == gap || pieces[i].bound) && perGap > 0 {
			x := walk.step(pieces[i], perGap)
			if k == marker {
				c.placeMarker(geom.Rect{X: x, Y: y, W: pieces[i].width, H: lh}, lb)
			}
			i++
			continue
		}
		var text string
		var start float32
		var from int32
		var rtl bool
		unspaced := pieces[i].unspaced
		first := i
		text, start, from, rtl, i = runText(&walk, pieces, i, perGap)
		end := walk.end()
		if i < len(pieces) && isText(pieces[i].kind) && pieces[i].run == run {
			end = walk.at()
		}
		r := geom.Rect{X: start, Y: y, W: max(end-start, 0), H: lh}
		st := c.runs[run].st
		frag := box.Fragment{
			Text:     unshown(text),
			Rect:     r,
			Baseline: y + lb + c.runs[run].shift + t.alphabetic(c, st),
			Ellipsis: pieces[first].ellipsis,
		}
		frag.Start, frag.RTL, frag.Unspaced = from+c.runs[run].skip, rtl, unspaced
		if !rtl {
			frag.Spacing = roomSpacing(fragmentSpacing(pieces[first:i]), frag.Text, pieces[first:i], perGap)
		}
		if slices.ContainsFunc(pieces[first:i], func(p piece) bool { return p.shows }) {
			frag.Hyphen = hyphenText(t.fonts, st)
		}
		//nolint:gosec // a text node's length
		if before, after := c.around(run, from, from+int32(utf8.RuneCountInString(text))); !frag.Ellipsis &&
			shape.JoinsAcross(before, after) {
			frag.Before, frag.After = before, after
		}
		if whole := wholeOf(pieces[first:i]); whole != 0 && !besideCut(pieces, first, i) {
			start, end := first, i-1
			if rtl {
				start, end = end, start
			}
			lead, before := besideShown(pieces, start, -1, whole, rtl)
			trail, after := besideShown(pieces, end, 1, whole, rtl)
			if tail.whole == whole && trail == "" && tail.in(pieces[first:i]) {
				trail, after = tail.trail, tail.after
			}
			// Where the line cuts the text shaped as one, the text round the fragment
			// stays its context.
			if lead != "" {
				frag.Lead, frag.Before = lead, before
			}
			if trail != "" {
				frag.Trail, frag.After = trail, after
			}
		}
		if c.firstOn {
			frag.Style = c.runs[run].st
		}
		if frag.Ellipsis {
			t.styleEllipsis(c, &frag, y+lb)
		}
		c.runs[run].box.Lines = append(c.runs[run].box.Lines, frag)
		rects[run] = unionRect(rects[run], frag.Rect, seen[run])
		seen[run] = true
	}
}

// backOf gives the first line, at r with its baseline lb, the box that paints its
// background: over its content, as high as its font's content area.
func (t *tree) backOf(c *inlineContent, n *node, r geom.Rect, lb float32) {
	g := lineBack(n)
	if g == nil || dom.Data(g).Style == nil {
		return
	}
	st := dom.Data(g).Style
	m := t.metricsOf(c, c.line)
	r.Y += lb - m.Ascent
	r.H = m.Ascent + m.Descent
	c.back = &box.Box{Kind: box.Element, Node: g, Style: st, Pos: geom.Vec2{X: r.X, Y: r.Y},
		Size: geom.Vec2{X: r.W, Y: r.H}, Fragments: []geom.Rect{{W: r.W, H: r.H}}}
	t.place(g, c.back)
}

// runText steps walk over the text one run has on a line from piece i, shown in one
// direction: its words and the spaces no justification widens. It returns the text, in
// its own order, where it starts, the character of the run it starts at, whether it is
// shown right to left, and the piece after it.
func runText(walk *pen, pieces []piece, i int, perGap float32) (string, float32, int32, bool, int) {
	run, level, start := pieces[i].run, pieces[i].level, walk.at()
	first, size, texts := i, 0, 0
	for i < len(pieces) && pieces[i].run == run && pieces[i].level == level && isText(pieces[i].kind) &&
		(i == first || !pieces[i].ellipsis && !pieces[first].ellipsis) &&
		(!pieces[i].widens() || perGap == 0) {
		at := walk.step(pieces[i], perGap)
		if texts == 0 {
			start = at
		}
		if pieces[i].kind == word || pieces[i].kind == gap {
			texts++
			size += len(pieces[i].text)
		}
		i++
	}
	rtl := level%2 == 1
	var text strings.Builder
	text.Grow(size)
	from := textOf(&text, pieces[first:i], rtl)

	return text.String(), start, from, rtl, i
}

// styleEllipsis has f, the "…" of a line of baseline lb, stand in the block's style, which
// paint asks the block for but on a first line.
func (t *tree) styleEllipsis(c *inlineContent, f *box.Fragment, lb float32) {
	own := c.rootStyle()
	f.Baseline = lb + t.alphabetic(c, own)
	if c.firstOn {
		f.Style = own
	}
}

// besideCut reports whether pieces[first:end] stand beside the "…" of their line.
func besideCut(pieces []piece, first, end int) bool {
	before := first > 0 && pieces[first-1].ellipsis
	after := end < len(pieces) && pieces[end].ellipsis

	return before || after
}

// placeMarker puts the ::marker box at r, its triangle on baseline lb.
func (c *inlineContent) placeMarker(r geom.Rect, lb float32) {
	if c.outside {
		c.markerLine.Y, c.markerLine.H, c.markerBaseline = r.Y, r.H, r.Y+lb
		return
	}
	if c.mark != nil {
		c.mark.place(c.marker, r, lb)
		return
	}
	c.marker.Pos = geom.Vec2{X: r.X, Y: r.Y}
	c.marker.Size = geom.Vec2{X: r.W, Y: r.H}
	c.marker.Lines = []box.Fragment{{Text: markerOf(c.owner.st), Rect: geom.Rect{W: r.W, H: r.H}, Baseline: lb}}
}

// ellipsizeClamped cuts the last line a clamp shows, from x with its gaps widened by perGap,
// where it leaves no room for an ellipsis, and puts one after it. The line stays where it was
// aligned, as Chrome's: the ellipsis of one flush with its end stands past the box.
func (t *tree) ellipsizeClamped(n *node, c *inlineContent, l line, pieces []piece, x, perGap float32) ([]piece,
	float32) {
	if len(pieces) == 0 {
		return t.ellipsisAlone(n, c, l, x)
	}
	if c.direction(n.st, l) != computed.RTL {
		return t.ellipsize(c, pieces, l.avail, perGap, n.clamp.hides), x
	}

	end := x + c.widthOf(pieces, perGap)
	pieces = t.ellipsizeStart(c, pieces, l.avail, perGap, false, n.clamp.hides)

	return pieces, end - c.widthOf(pieces, perGap)
}

// ellipsisAlone is the "…" of a blank line l at x, drawn with the text before it, or after it
// where there is none.
func (t *tree) ellipsisAlone(n *node, c *inlineContent, l line, x float32) ([]piece, float32) {
	run, at := c.ellipsisRun(slices.Backward(c.pieces[:l.from]), (*piece).right)
	if run < 0 {
		run, at = c.ellipsisRun(slices.All(c.pieces[l.from:]), (*piece).left)
	}
	if run < 0 {
		return nil, x
	}

	alone := t.ellipsisOf(c, run, at)
	if c.direction(n.st, l) == computed.RTL {
		x -= alone.width
	}

	return []piece{alone}, x
}

// widthOf is the room pieces take in a line, its gaps widened by perGap.
func (c *inlineContent) widthOf(pieces []piece, perGap float32) float32 {
	w := c.pen(0)
	for _, p := range pieces {
		w.step(p, perGap)
	}

	return w.end()
}

// ellipsizeLine cuts a line too wide for content and puts the ellipsis at its end, or at
// its left, then flush with the content's right: the end of a line of direction rtl. It
// returns the pieces left and where they start.
func (t *tree) ellipsizeLine(n *node, c *inlineContent, pieces []piece, x, left, content float32) ([]piece, float32) {
	if !n.st.EllipsisStart && n.st.Dir != computed.RTL {
		return t.ellipsize(c, pieces, content, 0, false), x
	}
	pieces = t.ellipsizeStart(c, pieces, content, 0, n.st.EllipsisStart, false)

	return pieces, left + content - c.widthOf(pieces, 0)
}

// spanLine is a span's part on a line: its border box there, and which of the span's left
// and right edges it holds.
type spanLine struct {
	r    geom.Rect
	ends box.Ends
	// line is where the line's pieces start, which tells it from the others.
	line int
	// phantom is a part on a line of no height.
	phantom bool
}

// spanParts is what a write gathers of each span, by its place among the content's
// spans: the rectangle its parts took on the lines (rects, seen once one did), the parts
// themselves, and how many of them a line clamp hides; at is the room the pieces' places
// on a line take.
type spanParts struct {
	rects  []geom.Rect
	seen   []bool
	lines  [][]spanLine
	hidden []int
	at     []float32
	// opens is the spans by the run they open at (opening).
	opens []int
	// runRects and runSeen are the rectangle each run's fragments took on the lines, and
	// whether it took one yet (runs).
	runRects []geom.Rect
	runSeen  []bool
	// byOpen are the spans in the order their start edges stand in the pieces, sorted at
	// the first line of a write; active those with a piece on the line being written, and
	// cursor the next of byOpen to come in as the lines advance (spansOn).
	byOpen []int
	sorted bool
	active []int
	cursor int
}

// spansOn are the spans with a piece on the line of pieces [lo, hi], in c.spans' order,
// for the lines of a write given in order: the spans opened up to hi come in, those
// closed before lo go out, so each line costs the spans on it, not all of them.
func (c *inlineContent) spansOn(lo, hi int) []int {
	p := &c.parts
	if !p.sorted {
		p.byOpen = slices.Grow(p.byOpen[:0], len(c.spans))[:len(c.spans)]
		for k := range p.byOpen {
			p.byOpen[k] = k
		}
		slices.SortStableFunc(p.byOpen, func(a, b int) int { return cmp.Compare(c.spans[a].open, c.spans[b].open) })
		p.sorted = true
	}
	for p.cursor < len(p.byOpen) && c.spans[p.byOpen[p.cursor]].open <= hi {
		p.active = append(p.active, p.byOpen[p.cursor])
		p.cursor++
	}
	kept := p.active[:0]
	for _, k := range p.active {
		if c.spans[k].close >= lo {
			kept = append(kept, k)
		}
	}
	p.active = kept
	slices.Sort(p.active)

	return p.active
}

// runs is runRects and runSeen cleared for n runs, in their room.
func (p *spanParts) runs(n int) ([]geom.Rect, []bool) {
	p.runRects = slices.Grow(p.runRects[:0], n)[:n]
	p.runSeen = slices.Grow(p.runSeen[:0], n)[:n]
	clear(p.runRects)
	clear(p.runSeen)

	return p.runRects, p.runSeen
}

// reset empties the parts for n spans, keeping their room.
func (p *spanParts) reset(n int) {
	p.rects = slices.Grow(p.rects[:0], n)[:n]
	p.seen = slices.Grow(p.seen[:0], n)[:n]
	p.hidden = slices.Grow(p.hidden[:0], n)[:n]
	p.lines = slices.Grow(p.lines, n)[:n]
	clear(p.rects)
	clear(p.seen)
	clear(p.hidden)
	for k := range p.lines {
		p.lines[k] = p.lines[k][:0]
	}
	p.sorted, p.active, p.cursor = false, p.active[:0], 0
}

// newLine forgets the rectangles, for parts gathered line by line, keeping the parts.
func (p *spanParts) newLine() {
	clear(p.rects)
	clear(p.seen)
	clear(p.hidden)
}

// places is at, with room for n places.
func (p *spanParts) places(n int) []float32 {
	p.at = slices.Grow(p.at[:0], n)[:n]

	return p.at
}

// opening is the spans by the run each opens at, those opening at one run from the
// last held to the first: the order they are appended to their parents in.
func (p *spanParts) opening(spans []*inlineSpan) []int {
	p.opens = slices.Grow(p.opens[:0], len(spans))[:len(spans)]
	for k := range p.opens {
		p.opens[k] = k
	}
	slices.SortStableFunc(p.opens, func(a, b int) int {
		return cmp.Or(cmp.Compare(spans[a].first, spans[b].first), cmp.Compare(b, a))
	})

	return p.opens
}

// spanRects adds line l's parts of each span to its border box: from its start edge (or the
// line's start) to its end edge (or the line's end), over its content area plus vertical
// padding and border, one part to each run of its pieces the line shows side by side once
// bidi reorders it. The pieces are the line's before any ellipsis, as Chrome's boxes are.
func (t *tree) spanRects(c *inlineContent, l line, pieces []piece, order []int, x, perGap, y,
	lb float32, hides bool) {
	at := c.parts.places(len(pieces) + 1)
	walk := c.penOn(l, x)
	for i, p := range pieces {
		at[i] = walk.step(p, perGap)
	}
	at[len(pieces)] = walk.end()
	for _, k := range c.spansOn(l.from, l.to-1) {
		sp := c.spans[k]
		lo, hi := max(sp.open, l.from), min(sp.close, l.to-1)
		if lo > hi {
			continue
		}
		if c.parts.seen[k] && sp.box.Node != nil && dom.TagOf(sp.box.Node) == dom.Br {
			// a br's box is where its line ends, not the start of the next
			continue
		}
		in := func(v int) bool { return c.partOfSpan(k, l.from, pieces, order, v) }
		first, last := -1, -1
		for v := range pieces {
			if in(v) {
				if first < 0 {
					first = v
				}
				last = v
			}
		}
		if at[first] == at[last+1] && c.edgeAt(lo, true) && c.opensOnSpace(hi) {
			// a start of no width, the space after it dropped at the line's end, is no box
			continue
		}
		from := -1
		for v := first; v <= last; v++ {
			if !in(v) {
				continue
			}
			if from < 0 {
				from = v
			}
			if v == last || !in(v+1) {
				t.spanPart(c, sp, k, pieces, at, from, v, l, y, lb, hides)
				from = -1
			}
		}
	}
}

// spanPart adds the part of span k shown by pieces first to last of line l to its box.
func (t *tree) spanPart(c *inlineContent, sp *inlineSpan, k int, pieces []piece, at []float32, first, last int,
	l line, y, lb float32, hides bool) {
	left, right := at[first], at[last+1]
	var ends box.Ends
	if p := pieces[first]; p.kind == edge && p.span == k && p.start {
		left += sp.margin.l
		ends |= box.LeftEnd
	}
	if p := pieces[last]; p.kind == edge && p.span == k && !p.start {
		right -= sp.margin.r
		ends |= box.RightEnd
	}
	m := t.metricsOf(c, sp.st)
	over, under := m.Ascent, m.Descent
	switch e := sp.st.TextBoxEdge; sp.st.TextBoxTrim {
	case computed.TrimStart:
		over = overEdge(m, e)
	case computed.TrimEnd:
		under = underEdge(m, e)
	case computed.TrimBoth:
		over, under = overEdge(m, e), underEdge(m, e)
	case computed.TrimNone:
	}
	top := y + lb + sp.shift - over - sp.padding.t - sp.border.t
	bottom := y + lb + sp.shift + under + sp.padding.b + sp.border.b
	r := geom.Rect{X: left, Y: top, W: max(right-left, 0), H: bottom - top}
	if l.phantom {
		r = geom.Rect{X: left, Y: y}
	}
	p := &c.parts
	p.rects[k] = roundParts(p.rects[k], r, p.seen[k])
	p.seen[k] = true
	p.lines[k] = append(p.lines[k], spanLine{r: r, ends: ends, line: l.from, phantom: l.phantom})
	if hides {
		p.hidden[k]++
	}
}

// ellipsize drops the line's right end until it, its gaps widened by perGap, and an ellipsis
// fit in width. The ellipsis comes after whatever then ends the line. A space or a line break
// that ended the whole line is dropped.
//
// Chrome keeps the first character or box of the line, however wide, and a space the cut leaves
// at the end. CSS keeps neither under line-clamp, which byCSS says the line is of.
func (t *tree) ellipsize(c *inlineContent, pieces []piece, width, perGap float32, byCSS bool) []piece {
	room := t.roomBeside(c, width)
	out := make([]piece, 0, len(pieces)+1)
	used := float32(0)
	cut := false
	for i, p := range pieces {
		if w := p.roomIn(perGap); w == 0 || used+w <= room {
			out = append(out, p)
			used += w
			continue
		}
		starts := !byCSS && !slices.ContainsFunc(out, takesPlace)
		if p.kind == word {
			left := t.leftOf(c.runs[p.run].st, p, room-used)
			if left.text == "" && starts {
				left = t.leftmost(c.runs[p.run].st, p)
			}
			if left.text != "" {
				out = append(out, left)
			}
		}
		if p.kind == atomic && starts {
			out = append(out, p)
			i++
		}
		discardAtomics(c, pieces[i:], true)
		cut = true
		break
	}
	trim := byCSS || !cut || used > room-hair
	for trim && len(out) > 0 && blankPiece(out[len(out)-1]) {
		out = out[:len(out)-1]
	}

	run, at := c.ellipsisRun(slices.Backward(out), (*piece).right)
	if run < 0 {
		run, at = c.ellipsisRun(slices.Backward(pieces), (*piece).left)
	}
	if run < 0 {
		return out
	}

	return append(out, t.ellipsisOf(c, run, at))
}

// ellipsizeStart is ellipsize from the other side: it drops the line's left end, and the
// ellipsis comes before whatever then starts the line. trim says a space the cut leaves there is
// dropped, as truncate-start's isolated text has none there, and under byCSS. The line then ends
// at the box's end, as Chrome's right-to-left cut leaves its room before the ellipsis.
func (t *tree) ellipsizeStart(c *inlineContent, pieces []piece, width, perGap float32, trim, byCSS bool) []piece {
	room := t.roomBeside(c, width)
	used := float32(0)
	i := len(pieces)
	var out []piece
	for ; i > 0; i-- {
		p := pieces[i-1]
		if w := p.roomIn(perGap); w == 0 || used+w <= room {
			used += w
			continue
		}
		starts := !byCSS && !slices.ContainsFunc(pieces[i:], takesPlace)
		if p.kind == word {
			right := t.rightOf(c.runs[p.run].st, p, room-used)
			if right.text == "" && starts {
				right = t.rightmost(c.runs[p.run].st, p)
			}
			if right.text != "" {
				out = append(out, right)
			}
		}
		if p.kind == atomic && starts {
			i--
		}
		discardAtomics(c, pieces[:i], true)
		break
	}
	out = append(out, pieces[i:]...)
	trim = trim || byCSS || i == 0 || used > room-hair
	for trim && len(out) > 0 && blankPiece(out[0]) {
		out = out[1:]
	}

	run, at := c.ellipsisRun(slices.All(out), (*piece).left)
	if run < 0 {
		run, at = c.ellipsisRun(slices.All(pieces), (*piece).right)
	}
	if run < 0 {
		return out
	}

	return append([]piece{t.ellipsisOf(c, run, at)}, out...)
}

// hair is the room a space needs to spare before an ellipsis: fonts round a letter's width by
// less, and a space that only just fits is dropped on one machine and kept on another.
const hair = float32(1) / 64

// roomIn is the room p takes in a line whose gaps are widened by perGap.
func (p *piece) roomIn(perGap float32) float32 {
	if p.widens() {
		return p.width + perGap
	}

	return p.width
}

// takesPlace reports a piece that is a line's first character or box: a word, a kept space or
// a box.
func takesPlace(p piece) bool { return p.kind == word || p.kind == gap || p.kind == atomic }

// blankPiece reports a space or a line break, which show nothing.
func blankPiece(p piece) bool { return p.kind == gap || p.kind == newline }

// ellipsisRun is the text run a line's ellipsis is drawn with, -1 for none, and the character
// of it the text is cut at: that of the first word of pieces, taken from the ellipsis on, at
// its edge there; else the last text before the line's first piece, or the first after it.
func (c *inlineContent) ellipsisRun(pieces iter.Seq2[int, piece], edge func(*piece) int32) (int, int32) {
	near := -1
	for _, p := range pieces {
		if p.kind == word {
			return p.run, edge(&p)
		}
		if p.kind != marker {
			near = p.run
		}
	}
	if near < 0 {
		return -1, 0
	}

	for i := min(near, len(c.runs)-1); i >= 0; i-- {
		if r := c.runs[i]; r.atomic == nil && r.box.Kind == box.TextRun {
			return i, int32(utf8.RuneCountInString(r.text)) //nolint:gosec // a text node's length
		}
	}
	for i := near + 1; i < len(c.runs); i++ {
		if r := c.runs[i]; r.atomic == nil && r.box.Kind == box.TextRun {
			return i, 0
		}
	}

	return -1, 0
}

// ellipsisOf is the "…" that stands in run for the text cut at its character at, in the
// block's own style, as Chrome's.
func (t *tree) ellipsisOf(c *inlineContent, run int, at int32) piece {
	return piece{
		kind:     word,
		run:      run,
		text:     "…",
		width:    t.ellipsisWidth(c),
		at:       at,
		ellipsis: true,
	}
}

// roomBeside is what width leaves beside an ellipsis, in Chrome's sixty-fourths of a pixel:
// the width rounded down, the ellipsis up. So text that fits exactly may lose a letter.
func (t *tree) roomBeside(c *inlineContent, width float32) float32 {
	const parts = 64
	down := math.Floor(float64(width) * parts)
	up := math.Ceil(float64(t.ellipsisWidth(c)) * parts)

	return float32((down - up) / parts)
}

func (t *tree) ellipsisWidth(c *inlineContent) float32 {
	return t.fonts.Advance(c.rootStyle().Font, "…")
}

// leftOf is what of the word p, of style st, fits in room from its left: its first
// characters, or its last where it is shown right to left.
func (t *tree) leftOf(st *computed.Computed, p piece, room float32) piece {
	if p.level%2 == 1 {
		return t.endOf(st, p, room)
	}
	return t.startOf(st, p, room)
}

// rightOf is what of the word p, of style st, fits in room up to its right.
func (t *tree) rightOf(st *computed.Computed, p piece, room float32) piece {
	if p.level%2 == 1 {
		return t.startOf(st, p, room)
	}
	return t.endOf(st, p, room)
}

// leftmost and rightmost are the first character of the word p from that side.
func (t *tree) leftmost(st *computed.Computed, p piece) piece {
	return t.oneCharacter(st, p, p.level%2 == 1)
}

func (t *tree) rightmost(st *computed.Computed, p piece) piece {
	return t.oneCharacter(st, p, p.level%2 == 0)
}

// oneCharacter is the first character of the word p as it reads, or its last.
func (t *tree) oneCharacter(st *computed.Computed, p piece, last bool) piece {
	one, rest, _, state := uniseg.FirstGraphemeClusterInString(p.text, -1)
	before := int32(0)
	for last && rest != "" {
		before += characters(one)
		one, rest, _, state = uniseg.FirstGraphemeClusterInString(rest, state)
	}
	width := advance(t.fonts, st, one) + st.Spacing(one)

	return piece{kind: word, run: p.run, text: one, width: width, at: p.at + before, level: p.level}
}

func (t *tree) startOf(st *computed.Computed, p piece, room float32) piece {
	text, width := t.fitPrefix(st, p.text, room)

	return piece{kind: word, run: p.run, text: text, width: width, at: p.at, level: p.level}
}

func (t *tree) endOf(st *computed.Computed, p piece, room float32) piece {
	text, width := t.fitSuffix(st, p.text, room)
	dropped := characters(p.text) - characters(text)

	return piece{kind: word, run: p.run, text: text, width: width, at: p.at + dropped, level: p.level}
}

func characters(text string) int32 {
	return int32(utf8.RuneCountInString(text)) //nolint:gosec // a text node's length
}

// left is the place in its run's text of the left edge of p, a word or a gap.
func (p *piece) left() int32 {
	if p.level%2 == 1 {
		return p.at + characters(p.text)
	}
	return p.at
}

// right is the place in its run's text of the right edge of p.
func (p *piece) right() int32 {
	if p.level%2 == 1 {
		return p.at
	}
	return p.at + characters(p.text)
}

// keptRoom is the room the spaces kept at the end of l, the last of its paragraph or one a
// newline ends, take of free, whether they stand after its last element or in it: what
// they fit in, hanging past it. They all hang where an ideographic space ends them, or
// where the last of them, a run of spaces or of tabs, stands whole past the line's end,
// as in Chrome.
func (c *inlineContent) keptRoom(l line, free float32) float32 {
	room := max(l.trail, l.hang)
	if room == 0 || free <= 0 {
		return 0
	}

	last := l.to
	for last < len(c.pieces) && (c.pieces[last].kind == gap || c.pieces[last].kind == tab) {
		last++
	}
	last--
	for last > l.from && !c.spaceAt(last) {
		last--
	}
	if c.alwaysHangs(last) {
		return 0
	}

	if past := room - free; past > 0 && past >= c.runOfSpaces(l, last) {
		return 0
	}

	return min(room, free)
}

// runOfSpaces is how wide the run of spaces, or of tabs, that piece last ends is on l.
func (c *inlineContent) runOfSpaces(l line, last int) float32 {
	first := last
	for first > l.from && c.pieces[first-1].kind == c.pieces[last].kind && c.pieces[first-1].run == c.pieces[last].run {
		first--
	}

	walk := c.penOn(l, 0)
	start := float32(0)
	for k := l.from; k <= last; k++ {
		at := walk.step(c.pieces[k], 0)
		if k == first {
			start = at
		}
	}

	return walk.end() - start
}

// spaceAt reports whether piece i is a space or a tab, but for one that collapses.
func (c *inlineContent) spaceAt(i int) bool {
	p := c.pieces[i]

	return p.kind == tab || p.kind == gap && !c.drops(p)
}

// align is where line l starts in free room and how much each of its places takes: justify
// spreads the room over the places (spreadOn) of every line but the last and those a newline ends.
// The spaces such a line keeps at its end take the room they fit in, and only hang past it.
func (c *inlineContent) align(st *computed.Computed, l line, last bool, free float32) (float32, float32) {
	dir := c.direction(st, l)
	if free < 0 && dir == computed.RTL {
		// a line too long for its box is start aligned, and overflows its end
		return free, 0
	}

	side := st.TextAlign
	before := float32(0)
	if last || l.forced {
		side = lastLineAlign(st)
		kept := c.keptRoom(l, free)
		free -= kept
		if dir == computed.RTL {
			// they stand on the left of the text
			before = kept
		}
	}
	if rubyLines(c.owner) {
		off, perGap := c.alignRuby(st, l, dir, free)

		return before + off, perGap
	}
	if side != computed.Justify {
		return before + alignOffset(side.Resolve(dir), free, c.unit), 0
	}

	gaps := c.spreadOn(l)
	if gaps == 0 || free <= 0 {
		return before + alignOffset(computed.Start.Resolve(dir), free, c.unit), 0
	}

	return before, free / float32(gaps)
}

// direction is the direction line l of a block styled st is aligned in: the block's, or
// under unicode-bidi: plaintext that of the line's paragraph, read from its text.
func (c *inlineContent) direction(st *computed.Computed, l line) computed.Direction {
	if st.Bidi != computed.BidiPlaintext {
		return st.Dir
	}

	base := c.base
	if len(c.pieces) > 0 {
		base = c.pieces[min(l.from, len(c.pieces)-1)].base
	}
	if base%2 == 1 {
		return computed.RTL
	}

	return computed.LTR
}

// fitPrefix is the longest run of whole graphemes at the start of text no wider than room,
// and its width, found by bisection over the grapheme boundaries.
func (t *tree) fitPrefix(st *computed.Computed, text string, room float32) (string, float32) {
	var buf [64]int
	ends := append(buf[:0], 0)
	rest, state := text, -1
	var g string
	for at := 0; len(rest) > 0; {
		g, rest, _, state = uniseg.FirstGraphemeClusterInString(rest, state)
		at += len(g)
		ends = append(ends, at)
	}
	width := func(i int) float32 {
		s := text[:ends[i]]
		return advance(t.fonts, st, s) + st.Spacing(s)
	}
	lo, hi := 0, len(ends)-1
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if width(mid) <= room {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return text[:ends[lo]], width(lo)
}

// fitSuffix is the longest run of whole graphemes at the end of text no wider than room,
// and its width.
func (t *tree) fitSuffix(st *computed.Computed, text string, room float32) (string, float32) {
	var buf [64]int
	starts := append(buf[:0], 0)
	rest, state := text, -1
	var g string
	for at := 0; len(rest) > 0; {
		g, rest, _, state = uniseg.FirstGraphemeClusterInString(rest, state)
		at += len(g)
		starts = append(starts, at)
	}
	width := func(i int) float32 {
		s := text[starts[i]:]
		return advance(t.fonts, st, s) + st.Spacing(s)
	}
	lo, hi := 0, len(starts)-1
	for lo < hi {
		mid := (lo + hi) / 2
		if width(mid) <= room {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return text[starts[lo]:], width(lo)
}

// alignOffset is how far into its free room a line starts.
func alignOffset(a computed.TextAlign, free, unit float32) float32 {
	if free <= 0 {
		return 0
	}
	switch a {
	case computed.Right, computed.End, computed.BlockRight:
		return free
	case computed.Center, computed.BlockCenter:
		return halfOf(free, unit)
	case computed.Start, computed.Left, computed.Justify, computed.BlockLeft:
	}
	return 0
}

func unionRect(a, b geom.Rect, haveA bool) geom.Rect {
	if !haveA {
		return b
	}
	x0, y0 := min(a.X, b.X), min(a.Y, b.Y)
	x1, y1 := max(a.X+a.W, b.X+b.W), max(a.Y+a.H, b.Y+b.H)
	return geom.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

// roundParts is the box round an element's parts a, where it had one yet, and its next part b,
// as Chrome's getBoundingClientRect: one of no area counts only beside none that has some, and
// the last of those is the box.
func roundParts(a, b geom.Rect, haveA bool) geom.Rect {
	switch {
	case !haveA || a.W <= 0 || a.H <= 0:
		return b
	case b.W <= 0 || b.H <= 0:
		return a
	}

	return unionRect(a, b, true)
}

// atomsIntoSpans moves the boxes of atomic inlines inside spans from the owner's box to their
// span's, keeping where they are; tree.write calls it once the owner's kids are written.
func (t *tree) atomsIntoSpans(n *node) {
	c := n.inline
	if c == nil {
		return
	}
	for _, r := range c.runs {
		if r.atomic == nil || r.parent == n.box || r.box.Parent != n.box {
			continue
		}
		kids := n.box.Children
		for i, k := range kids {
			if k == r.box {
				n.box.Children = slices.Concat(kids[:i], kids[i+1:])
				break
			}
		}
		for p := r.parent; p != nil && p != n.box; p = p.Parent {
			r.box.Pos = r.box.Pos.Sub(p.Pos)
		}
		r.parent.Append(r.box)
	}
}

// lineTail is the text after a line's end that its last text is shaped as one with: that
// of the text Chrome shapes as one it is in, whole, and the text round it.
type lineTail struct {
	whole        int32
	run          int
	at           int32
	trail, after string
}

// in reports whether pieces hold the line's last text, which t follows.
func (t lineTail) in(pieces []piece) bool {
	for _, p := range pieces {
		if p.kind == word && p.run == t.run && p.at == t.at {
			return true
		}
	}
	return false
}

// tailOf is what line l's last text is drawn shaped with past the line's end: where the
// line ends at a space, the text after it, as Chrome keeps the shaping of a line's end
// there; nothing where Chrome shapes that end again, as it does inside a word (cuts).
func (c *inlineContent) tailOf(l line) lineTail {
	k := c.endWord(l)
	if k < 0 || c.pieces[k+1].kind != gap || c.pieces[k].whole == 0 {
		return lineTail{}
	}
	if first, start, _, _ := c.cuts(l); c.endIsShaped(l, k, start != 0 && first == k) {
		return lineTail{}
	}
	if p := c.pieces[k]; p.kind == word {
		trail, after := beside(c.pieces, k, 1, p.whole)
		return lineTail{p.whole, p.run, p.at, trail, after}
	}
	return lineTail{}
}

// wholeOf is the text Chrome shapes as one that a fragment's pieces are in, 0 for none.
func wholeOf(pieces []piece) int32 {
	for _, p := range pieces {
		if p.kind == word || p.kind == gap {
			return p.whole
		}
	}
	return 0
}

// atomicWidth is the width of n, an inline-level box, measured in inner:
// a calc-size() width worked on the width its basis gives it.
func (t *tree) atomicWidth(n *node, known, parent size, inner space) float32 {
	avail := spaces{inner, maxContentSpace}
	width := t.measureChildSize(n, known, parent, avail, inherentSize, horizontal, [2]bool{})
	if !n.st.Size.Width.Sized {
		return width
	}
	sized := size{w: sizedAtomicWidth(n, width, parent.w), h: none}

	return t.measureChildSize(n, sized, parent, avail, inherentSize, horizontal, [2]bool{})
}

// sizedAtomicWidth is the width of an inline-level box whose width is
// calc-size(), basisW being the width its basis gives it: the calculation
// worked on it, its min and max widths clamping it once it is laid out.
func sizedAtomicWidth(n *node, basisW, parentW float32) float32 {
	st := n.st
	padding := edges(st.Padding, parentW)
	pbSum := padding.add(n.borders()).sum()
	adj := boxSizingAdjustment(st, pbSum)

	return sizedLength(st.Size.Width, basisW, adj.w, parentW)
}
