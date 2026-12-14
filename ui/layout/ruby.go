package layout

import (
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/style"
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

	return part == style.RubyText
}

// inRuby reports whether c is an annotation of the ruby e: laid out over
// its base, never a block that cuts the ruby.
func inRuby(e, c *dom.Node) bool {
	part := styleOf(e).Ruby

	return part == style.RubyRoot && annotates(c)
}

// gatherRuby adds the ruby e, of style st, to c: an inline box round a
// column for each of its pairs, its annotation over its base, and the
// content of a base without one.
func (t *tree) gatherRuby(c *inlineContent, parent *box.Box, e *dom.Node, st *style.Computed) {
	b := &box.Box{
		Kind:  box.Element,
		Node:  e,
		Style: st,
	}
	t.place(e, b)
	first := len(c.runs)
	inner := len(c.spans)

	children := t.flatten(c.owner, e.Flow())
	for _, p := range rubyPairs(children) {
		if p.annotation == nil {
			// a base without an annotation stands on the line as any inline content
			t.gather(c, b, p.base)
			continue
		}
		column := t.rubyColumn(c.owner, st, p)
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
	lineSt := c.lineStyle(e, st)
	s.lineSt = t.turned(lineSt, mode)
	for i := first; i < len(c.runs); i++ {
		s.runs = append(s.runs, i)
	}
	c.hold(s, inner)
}

// rubyColumn is the anonymous inline-block of pair p of a ruby of style
// ruby: its annotation's block over a block of its base, each centred in
// it, as wide as the wider of the two, its baseline its base's.
func (t *tree) rubyColumn(owner *node, ruby *style.Computed, p rubyPair) *node {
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

	return n
}

// rubyColumnStyle is the style of the columns of a ruby of style ruby:
// an inline-block inheriting its text, its lines centred.
func (t *tree) rubyColumnStyle(ruby *style.Computed) *style.Computed {
	if st := t.rubyColumns[ruby]; st != nil {
		return st
	}
	s := style.Initial()
	s.Display = style.InlineBlock
	s.Text = ruby.Text
	s.TextAlign = style.Center

	if t.rubyColumns == nil {
		t.rubyColumns = map[*style.Computed]*style.Computed{}
		t.rubyColumnStyles = map[*style.Computed]bool{}
	}
	t.rubyColumns[ruby] = &s
	t.rubyColumnStyles[&s] = true

	return &s
}

// rubyPosition is the side of its base the annotation ann of a ruby
// column of style st stands on: an rtc's own, else its ruby's, an rt's
// own being none of its business, as Chrome's.
func rubyPosition(st *style.Computed, ann *node) style.RubyPosition {
	e := ann.box.Node
	if e != nil && e.Tag() == dom.Rtc {
		return ann.st.RubyPosition
	}

	return st.RubyPosition
}

// emAscent is how far above its baseline the em box of f stands: its
// typographic ascender's share of the em, else its ascent's share of its
// ascent and descent.
func (t *tree) emAscent(f style.Font) float32 {
	share := t.fonts.Metrics(f).EmAscent

	return f.Size * share
}

// emDescent is how far below its baseline the em box of f reaches.
func (t *tree) emDescent(f style.Font) float32 {
	return f.Size - t.emAscent(f)
}

// stackedRuby reports whether items are the blocks of a ruby column of
// style st laid out: its annotation and its base, each placed and with a
// baseline.
func (t *tree) stackedRuby(st *style.Computed, items []*blockItem) bool {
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
// font's line gap left to overflow; its last baseline is its base's. Any
// other block's is res.
func (t *tree) stackRuby(st *style.Computed, items []*blockItem, res blockResult) blockResult {
	if !t.stackedRuby(st, items) {
		return res
	}
	ann := items[0]
	base := items[1]
	f := ann.node.st.Font

	baseline := base.final.location.y + base.baseline
	annBaseline := baseline - t.emAscent(st.Font) - t.emDescent(f)
	if rubyPosition(st, ann.node) == style.RubyUnder {
		annBaseline = baseline + t.emDescent(st.Font) + t.emAscent(f)
	}
	annTop := annBaseline - t.emAscent(f)
	top := min(annTop, base.final.location.y)

	ann.final.location.y = annBaseline - ann.baseline - top
	base.final.location.y -= top

	annBottom := annBaseline - top + t.emDescent(f)
	baseBottom := base.final.location.y + base.final.size.h
	res.height = max(annBottom, baseBottom)
	res.firstBaseline = ann.final.location.y + ann.baseline
	res.lastBaseline = base.final.location.y + base.baseline

	return res
}

// annotate lays the annotation n out as one: in annotationStyle, and so
// are the annotations a ruby-text-container holds.
func annotate(n *node) {
	n.st = annotationStyle(n.st)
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
func annotationStyle(st *style.Computed) *style.Computed {
	c := *st
	c.TextAlign = style.Center
	c.LineHeight = style.LineHeight{Normal: true}

	return &c
}
