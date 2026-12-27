package layout

import (
	"math"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// rubyPair is a base of a ruby and the annotation over it: the items of
// its base, and the element of its annotation, nil for a base without
// one.
type rubyPair struct {
	base       []item
	annotation *dom.Node
}

// rubyPairs pairs a ruby's children as Chrome does: each annotation with
// the base content written since the one before it, an annotation right
// after another with an empty base, and the content after the last
// annotation with none. White space alone makes no base; an rb is the
// content it holds.
func rubyPairs(items []item) []rubyPair {
	var pairs []rubyPair
	var base []item
	for _, it := range items {
		if it.element == nil || !annotates(it.element) {
			base = append(base, it)
			continue
		}
		if onlyCollapsibleSpace(base) {
			base = nil
		}
		pair := rubyPair{
			base:       base,
			annotation: it.element,
		}
		pairs = append(pairs, pair)
		base = nil
	}
	if !onlyCollapsibleSpace(base) {
		last := rubyPair{base: base}
		pairs = append(pairs, last)
	}

	return pairs
}

// annotates reports an element that is a ruby's annotation: display:
// ruby-text.
func annotates(e *dom.Node) bool {
	part := styleOf(e).Ruby

	return part == computed.RubyText
}

// inRuby reports whether c is an annotation of the ruby e: laid out over
// its base, never a block that cuts the ruby.
func inRuby(e, c *dom.Node) bool {
	part := styleOf(e).Ruby

	return part == computed.RubyRoot && annotates(c)
}

// gatherRuby adds the ruby e, of style st, to c: an inline box round a
// column for each of its pairs, its annotation over its base, and the
// content of a base without one.
func (t *tree) gatherRuby(c *inlineContent, parent *box.Box, e *dom.Node, st *computed.Computed) {
	b := &box.Box{
		Kind:  box.Element,
		Node:  e,
		Style: st,
	}
	t.place(e, b)
	first := len(c.runs)
	inner := len(c.spans)

	lineSt := c.lineStyle(e, st)
	children := t.flatten(c.owner, dom.Drawn(e))
	for _, p := range rubyPairs(children) {
		if p.annotation == nil {
			// a base without an annotation stands on the line as any inline content
			t.gather(c, b, p.base)
			continue
		}
		column := t.rubyColumn(c.owner, e, st, p)
		if lineSt != st {
			column.column.first = t.rubyColumnStyle(lineSt)
			c.ruled = true
		}
		c.tabbed = c.tabbed || column.tabbed
		run := &textRun{
			box:    column.box,
			parent: b,
			st:     column.st,
			lineSt: column.st,
			span:   -1,
			atomic: &atomicInline{node: column},
		}
		c.runs = append(c.runs, run)
	}

	mode := frameOf(c.owner)
	s := &inlineSpan{
		box:    b,
		parent: parent,
		st:     t.turned(st, mode),
		first:  first,
		end:    len(c.runs),
	}
	s.lineSt = t.turned(lineSt, mode)
	for i := first; i < len(c.runs); i++ {
		s.runs = append(s.runs, i)
	}
	c.hold(s, inner)
}

// rubyColumn is what the column of a pair of ruby is laid out by: its style on
// most lines, own, and the one it has on a line that a ::first-line styles,
// first, nil for none; onFirst says that it stands on that line.
type rubyColumn struct {
	ruby       *dom.Node
	own, first *computed.Computed
	onFirst    bool
}

// rubyOfBase is the ruby whose base owner holds, in its column or in the
// anonymous block a column puts it in; nil for any other content.
func rubyOfBase(owner *node) *dom.Node {
	if owner.box.Node != nil {
		return nil
	}
	if owner.column != nil {
		return owner.column.ruby
	}
	if owner.parent != nil && owner.parent.column != nil {
		return owner.parent.column.ruby
	}

	return nil
}

// pastFirst reports content of a ruby's column that stands on no line styled by
// a ::first-line: its own first line is none either.
func (c *inlineContent) pastFirst() bool {
	for n := c.owner; n != nil; n = n.parent {
		if n.column != nil {
			return !n.column.onFirst
		}
		if n.atomic {
			return false
		}
	}

	return false
}

// settleColumns gives the ruby columns on the lines ls of c what their line
// says, its style and its lead, and reports whether any was laid out again.
func (t *tree) settleColumns(c *inlineContent, ls []line, avail space, parent size) bool {
	styled := t.styleColumns(c, ls, avail, parent)
	led := t.leadColumns(c, ls, avail, parent)

	return styled || led
}

// styleColumns gives each ruby column on the lines ls of c its style there, the
// first line's where a ::first-line styles it, and lays those whose style
// changed out again in avail, against parent. It reports whether any did, the
// content's lines then forgotten.
func (t *tree) styleColumns(c *inlineContent, ls []line, avail space, parent size) bool {
	if !c.ruled {
		return false
	}

	changed := false
	for _, l := range ls {
		for _, p := range c.pieces[l.from:l.to] {
			if p.kind != atomic {
				continue
			}
			n := c.runs[p.run].atomic.node
			if n.column == nil || n.column.onFirst == l.first {
				continue
			}
			n.standOnFirst(l.first)
			changed = true
		}
	}
	if changed {
		t.sizeAtomics(c, avail, parent)
		c.broken, c.unbroken = nil, nil
	}

	return changed
}

// standOnFirst has the column n stand on a line that a ::first-line styles, or on
// another, its layouts forgotten.
func (n *node) standOnFirst(on bool) {
	n.column.onFirst = on
	n.st = n.column.own
	if on && n.column.first != nil {
		n.st = n.column.first
	}
	n.box.Style = n.st
	forgetAll(n)
}

// rubyColumn is the anonymous inline-block of pair p of the ruby e, of style
// ruby: its annotation's block over a block of its base, each centred in
// it, as wide as the wider of the two, its baseline its base's.
func (t *tree) rubyColumn(owner *node, e *dom.Node, ruby *computed.Computed, p rubyPair) *node {
	st := t.rubyColumnStyle(ruby)
	b := &box.Box{
		Kind:  box.AnonymousBlock,
		Style: st,
	}
	n := &node{
		box:    b,
		st:     st,
		parent: owner,
		fresh:  true,
		column: &rubyColumn{
			ruby: e,
			own:  st,
		},
	}

	var items []item
	if p.annotation != nil {
		annotation := item{element: p.annotation}
		items = append(items, annotation)
	}
	items = append(items, p.base...)
	t.buildItems(n, items)
	for _, k := range n.kids {
		if k.box.Node == p.annotation {
			annotate(k)
		}
	}
	n.atomic = true
	n.tabbed = holdsTab(p.base)

	return n
}

// holdsTab reports whether items hold a tab, in their text or their
// elements'.
func holdsTab(items []item) bool {
	found := false
	visit := func(d *dom.Node) bool {
		if d.IsText() && strings.ContainsRune(d.Text(), '\t') {
			found = true
		}

		return !found
	}
	for _, it := range items {
		switch {
		case it.text != nil:
			it.text.Walk(visit)
		case it.element != nil:
			it.element.Walk(visit)
		}
	}

	return found
}

// leadColumns gives each ruby column on the lines ls of c whose base holds
// a tab the lead of its line, and lays the columns whose lead moved out
// again in avail, against parent: their tab stops are their line's. It
// reports whether any moved, the content's lines then forgotten.
func (t *tree) leadColumns(c *inlineContent, ls []line, avail space, parent size) bool {
	if !c.tabbed {
		return false
	}
	moved := false
	for _, l := range ls {
		at := c.penOn(l, l.indent)
		for i := l.from; i < l.to; i++ {
			p := c.pieces[i]
			x := at.step(p, 0)
			if p.kind != atomic {
				continue
			}
			n := c.runs[p.run].atomic.node
			lead := x - at.origin
			if !n.tabbed || math.Abs(float64(lead-n.lead)) < 0.01 {
				continue
			}
			n.lead = lead
			forgetAll(n)
			moved = true
		}
	}
	if moved {
		t.sizeAtomics(c, avail, parent)
		c.broken, c.unbroken = nil, nil
	}

	return moved
}

// forgetAll drops the layouts of n and of all it holds, and their lines.
func forgetAll(n *node) {
	n.cache.clear()
	if n.inline != nil {
		n.inline.broken, n.inline.unbroken = nil, nil
	}
	for _, k := range n.kids {
		forgetAll(k)
	}
}

// rubyColumnStyle is the style of the columns of a ruby of style ruby:
// an inline-block inheriting its text, its lines centred.
func (t *tree) rubyColumnStyle(ruby *computed.Computed) *computed.Computed {
	if st := t.rubyColumns[ruby]; st != nil {
		return st
	}
	s := computed.Initial()
	s.Display = computed.InlineBlock
	*s.Text = *ruby.Text
	s.TextAlign = computed.Center
	s.AlignLast = computed.LastLine{}

	if t.rubyColumns == nil {
		t.rubyColumns = map[*computed.Computed]*computed.Computed{}
		t.rubyColumnStyles = map[*computed.Computed]bool{}
	}
	t.rubyColumns[ruby] = s
	t.rubyColumnStyles[s] = true

	return s
}

// rubyPosition is the side of its base the annotation ann of a ruby
// column of style st stands on: an rtc's own, else its ruby's, an rt's
// own being none of its business, as Chrome's.
func rubyPosition(st *computed.Computed, ann *node) computed.RubyPosition {
	e := ann.box.Node
	if e != nil && e.Tag() == dom.Rtc {
		return ann.st.RubyPosition
	}

	return st.RubyPosition
}

// emAscent is how far above its baseline the em box of f stands: its
// typographic ascender's share of the em, else its ascent's share of its
// ascent and descent.
func (t *tree) emAscent(f computed.Font) float32 {
	share := t.fonts.Metrics(f).EmAscent

	return f.Size * share
}

// emDescent is how far below its baseline the em box of f reaches.
func (t *tree) emDescent(f computed.Font) float32 {
	return f.Size - t.emAscent(f)
}

// stackedRuby reports whether items are the blocks of a ruby column of
// style st laid out: its annotation and its base, each placed and with a
// baseline.
func (t *tree) stackedRuby(st *computed.Computed, items []*blockItem) bool {
	if !t.rubyColumnStyles[st] || len(items) != 2 {
		return false
	}
	ann := items[0]
	base := items[1]
	if ann.final == nil || base.final == nil {
		return false
	}
	e := ann.node.box.Node
	if e == nil || !annotates(e) {
		return false
	}

	return some(ann.baseline) && some(base.baseline)
}

// stackRuby is res, the blocks of a ruby column laid out one after the
// other, with the annotation moved onto its base as Chrome sets it: the
// bottom of its em box on the top of its base's, or under ruby-position:
// under its top on the bottom of its base's, which may stand inside the
// base's line. The column reaches from the higher of the base's top and
// the annotation's em box's top down to the lower of their bottoms, so
// the line grows by what the annotation's em box stands past it, its
// font's line gap left to overflow; its last baseline is its base's. The
// annotation's margins, borders and padding stand round its em box. Any
// other block's is res.
func (t *tree) stackRuby(st *computed.Computed, items []*blockItem, res blockResult) blockResult {
	if !t.stackedRuby(st, items) {
		return res
	}
	ann := items[0]
	base := items[1]
	f := ann.node.st.Font

	above, below := annotationEdges(ann)

	baseline := base.final.location.y + base.baseline
	annBaseline := baseline - t.emAscent(st.Font) - below - t.emDescent(f)
	if rubyPosition(st, ann.node) == computed.RubyUnder {
		annBaseline = baseline + t.emDescent(st.Font) + above + t.emAscent(f)
	}
	annTop := annBaseline - t.emAscent(f) - above
	top := min(annTop, base.final.location.y)

	ann.final.location.y = annBaseline - ann.baseline - top
	base.final.location.y -= top

	annBottom := annBaseline - top + t.emDescent(f) + below
	baseBottom := base.final.location.y + base.final.size.h
	res.height = max(annBottom, baseBottom)
	res.firstBaseline = ann.final.location.y + ann.baseline
	res.lastBaseline = base.final.location.y + base.baseline

	return res
}

// annotationEdges is the room the margin, border and padding of the annotation ann,
// laid out, take above its text and below it.
func annotationEdges(ann *blockItem) (float32, float32) {
	l := ann.final
	above := l.margin.t + l.border.t + l.padding.t
	below := l.margin.b + l.border.b + l.padding.b

	return above, below
}

// annotate lays the annotation n out as one: in annotationStyle, and so
// are the annotations a ruby-text-container holds.
func annotate(n *node) {
	n.st = annotationStyle(n.st)
	if n.inline != nil && n.inline.line != nil {
		n.inline.line = annotationStyle(n.inline.line)
	}
	for _, k := range n.kids {
		e := k.box.Node
		if e != nil && annotates(e) {
			annotate(k)
		}
	}
}

// annotationStyle is st as an annotation is laid out in: its lines
// centred over its base and as tall as its font, whatever its
// line-height, as Chrome's.
func annotationStyle(st *computed.Computed) *computed.Computed {
	c := st.Clone()
	c.TextAlign = computed.Center
	c.AlignLast = computed.LastLine{}
	c.LineHeight = computed.LineHeight{Normal: true}

	return c
}
