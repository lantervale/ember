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
	t.placeNodeless(e, b)
	first := len(c.runs)
	inner, begun := len(c.spans), c.begin()

	lineSt := c.lineStyle(e, st)
	children := t.drawn(c.owner, e)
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
	c.hold(s, inner, begun)
}

// rubyColumn is what the column of a pair of ruby is laid out by: its style on
// most lines, own, and the one it has on a line that a ::first-line styles,
// first, nil for none; onFirst says that it stands on that line. round is the size of the
// block its line is in, which its annotation's own offsets are shares of.
type rubyColumn struct {
	ruby       *dom.Node
	own, first *computed.Computed
	onFirst    bool
	round      size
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

// unsettleColumns has no ruby column of c stand on a line that a ::first-line styles, as before
// its lines are broken: which one does is to come from these lines, and not from those of the
// layout before.
func (c *inlineContent) unsettleColumns() {
	if !c.ruled {
		return
	}

	for _, run := range c.runs {
		if run.atomic == nil {
			continue
		}
		n := run.atomic.node
		if n == nil || n.column == nil || !n.column.onFirst {
			continue
		}
		n.standOnFirst(false)
		c.broken, c.unbroken = nil, nil
	}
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

// standIn has n, where it is a ruby's column, stand on a line of a block of size round, and
// forgets how it was laid out where that moves its annotation.
func (n *node) standIn(round size) {
	if n.column == nil {
		return
	}
	was := n.column.round
	n.column.round = round

	for _, k := range n.kids {
		if k.st.Position != computed.Relative {
			continue
		}
		before := insetOffset(k.st, was, n.st.Dir)
		after := insetOffset(k.st, round, n.st.Dir)
		if before != after {
			n.cache.clear()
		}
	}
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
			dom.Walk(it.text, visit)
		case it.element != nil:
			dom.WalkShown(it.element, visit)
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
	}
	t.rubyColumns[ruby] = s

	return s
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

// emBox is how far the em box of text of style st reaches over its baseline and under it:
// half of it on either side of the central one of upright text, up to a device pixel but not
// past the font's own line, as Chrome's.
func (t *tree) emBox(st *computed.Computed) (float32, float32) {
	if st.Stands() {
		m := t.fonts.Metrics(st.Font)
		line := (m.Ascent + m.Descent) / 2
		half := min(snapUp(st.Font.Size/2, PixelsPerPoint(t.fonts)), line)

		return half, half
	}

	return t.emAscent(st.Font), t.emDescent(st.Font)
}

// inFrame is over and under, reaches of a line of style st, as the frame has them, the one
// to its top first: a vertical-lr line has its over side at the frame's bottom.
func inFrame(st *computed.Computed, over, under float32) (float32, float32) {
	if st.Mode == computed.VerticalLR {
		return under, over
	}

	return over, under
}

// stackedRuby reports whether items are the blocks of a ruby column laid
// out: its annotation and its base, each placed and with a baseline.
func stackedRuby(items []*blockItem) bool {
	if len(items) == 0 || len(items) > 2 {
		return false
	}
	if column := items[0].node.parent; column == nil || column.column == nil {
		return false
	}
	for _, item := range items {
		if item.final == nil {
			return false
		}
	}
	ann := items[0]
	e := ann.node.box.Node

	return e != nil && annotates(e) && some(ann.baseline)
}

// rubyBase is where the base of a ruby column lies among its laid out items: its top, its
// height and its baseline from the column's top, and how far it reaches for its annotation
// over its middle and under it (baseReach): its baseline too, but in upright text, whose
// baseline is a whole pixel. A column without a base, or whose base has no line, has them of
// nothing.
type rubyBase struct {
	top, height, baseline float32
	middle, over, under   float32
}

func (t *tree) rubyBaseOf(items []*blockItem) rubyBase {
	if len(items) < 2 || !some(items[1].baseline) {
		over, under := t.roundReach(items[0].node.parent)
		at := items[0].final.location.y - relativeOffset(items[0], size{}).y

		return rubyBase{top: at, baseline: at, middle: at, over: over, under: under}
	}

	base := items[1]
	over, under := t.baseReach(base)
	baseline := base.final.location.y + base.baseline

	return rubyBase{
		top:      base.final.location.y,
		height:   base.final.size.h,
		baseline: baseline,
		middle:   baseline - t.roundedMiddle(base.node),
		over:     over,
		under:    under,
	}
}

// stackRuby is res, the blocks of a ruby column laid out one after the
// other, with the annotation moved onto its base as Chrome sets it: the
// bottom of its em box on the top of its base (baseReach), or under ruby-position:
// under its top on the bottom of its base, which may stand inside the
// base's line. The column reaches from the higher of the base's top and
// the annotation's em box's top down to the lower of their bottoms, so
// the line grows by what the annotation's em box stands past it, its
// font's line gap left to overflow; its last baseline is its base's. The
// annotation's margins, borders and padding stand round its lines
// (annotationReach), and position: relative moves it from there. Any
// other block's is res.
func (t *tree) stackRuby(st *computed.Computed, items []*blockItem, res blockResult) blockResult {
	if !stackedRuby(items) {
		return res
	}
	ann := items[0]
	base := t.rubyBaseOf(items)
	annUp, annDown := t.annotationReach(ann)
	baseUp, baseDown := inFrame(st, base.over, base.under)

	annBaseline := base.middle - baseUp - annDown
	under := st.RubyPosition == computed.RubyUnder
	turned := st.Mode == computed.VerticalLR
	if under != turned {
		annBaseline = base.middle + baseDown + annUp
	}
	annTop := annBaseline - annUp
	top := min(annTop, base.top)

	ann.final.location.y = annBaseline - annotationBaseline(ann) - top + relativeOffset(ann, size{}).y
	if len(items) == 2 {
		items[1].final.location.y -= top
	}

	annBottom := annBaseline - top + annDown
	baseBottom := base.top - top + base.height
	res.height = max(annBottom, baseBottom)
	res.firstBaseline = annBaseline - top
	res.lastBaseline = base.baseline - top

	return res
}

// baseReach is how far the base of a ruby column, laid out, reaches over its baseline and
// under it for its annotation, as in Chrome: to the em box of each of its texts, and to the
// border box of each box in its line, or to the line itself, and that of the ruby, where
// nothing in it has a size. It never ends on the other side of the baseline.
func (t *tree) baseReach(base *blockItem) (float32, float32) {
	over, under := t.roundReach(base.node.parent)
	lineOver, lineUnder := inFrame(base.node.st, base.baseline, base.final.size.h-base.baseline)
	over = max(over, lineOver)
	under = max(under, lineUnder)
	c := base.node.inline
	if c == nil || len(c.broken) == 0 {
		return over, under
	}

	first := c.broken[0]
	t.lineBox(c, first) // it sets how far each run is shifted
	sized := false
	for _, p := range c.shown(first) {
		up, down, ok := t.pieceReach(c, p)
		if !ok {
			continue
		}
		if !sized {
			over, under = 0, 0
			sized = true
		}
		over = max(over, up)
		under = max(under, down)
	}

	return over, under
}

// roundReach is how far the line that the ruby column stands on reaches over its baseline and
// under it, as tall as its block alone makes it: the first line's where the column stands there,
// whichever line is being measured.
func (t *tree) roundReach(column *node) (float32, float32) {
	block := column.parent
	if block == nil || block.inline == nil {
		return 0, 0
	}
	c := block.inline
	height, baseline := t.lineHeight(c, c.rootStyleOn(column.column.onFirst))

	return baseline, height - baseline
}

// pieceReach is how far the piece p of c reaches over the baseline of its line and under
// it, in upright text over its true middle and under it, false for one that shows no text and is no box with a size.
func (t *tree) pieceReach(c *inlineContent, p piece) (float32, float32, bool) {
	switch p.kind {
	case word, gap, tab:
		run := c.runs[p.run]

		over, under := t.emBox(run.st)

		return over - run.shift, under + run.shift, true
	case atomic:
		run := c.runs[p.run]
		a := run.atomic
		over := a.baseline - run.shift - t.pastMiddle(c)

		return over, a.height - over, a.height > 0
	case edge, breakHere, emergency, softHyphen, marker, anchor, newline:
	}

	return 0, 0, false
}

// annotationReach is how far the annotation ann, laid out, reaches from its baseline to the
// frame's top and to its bottom, its margin, border and padding there with it, as in Chrome:
// by its em box where it has none of them, by its whole lines where it has one. It never ends
// on the other side of the baseline.
func (t *tree) annotationReach(ann *blockItem) (float32, float32) {
	l := ann.final
	edges := [...]float32{l.margin.t, l.border.t, l.padding.t, l.margin.b, l.border.b, l.padding.b}
	if edges == [len(edges)]float32{} {
		over, under := t.emBox(ann.node.st)

		return inFrame(ann.node.st, over, under)
	}

	baseline := annotationBaseline(ann)
	up := l.margin.t + baseline
	down := l.size.h - baseline + l.margin.b

	return max(up, 0), max(down, 0)
}

// roundedMiddle is how far the baseline of the lines of base, a whole pixel, lies past the
// true middle of upright text: nothing in other text.
func (t *tree) roundedMiddle(base *node) float32 {
	if base.inline == nil {
		return 0
	}
	past := t.pastMiddle(base.inline)
	if base.st.Mode == computed.VerticalLR {
		return -past
	}

	return past
}

// pastMiddle is how far under the true middle of c's upright lines their baseline is, a whole
// pixel: nothing in other text.
func (t *tree) pastMiddle(c *inlineContent) float32 {
	root := c.rootStyle()
	if !root.Stands() {
		return 0
	}
	m := t.metricsOf(c, root)

	return (m.Ascent - m.Descent) / 2
}

// annotationBaseline is how far from its top the annotation ann, laid out, has its baseline: in
// upright text the true middle of its lines, where the line's own is a whole pixel.
func annotationBaseline(ann *blockItem) float32 {
	if !ann.node.st.Stands() {
		return ann.baseline
	}

	l := ann.final
	start := l.border.t + l.padding.t
	end := l.size.h - l.border.b - l.padding.b

	return (start + end) / 2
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

// annotationStyle is st as an annotation is laid out in: its lines as
// tall as its font, whatever its line-height, as Chrome's.
func annotationStyle(st *computed.Computed) *computed.Computed {
	c := st.Clone()
	c.LineHeight = computed.LineHeight{Normal: true}

	return c
}
