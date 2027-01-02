package layout

import (
	"math"
	"slices"
	"strings"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// Layout lays the styled tree under root out in a viewport, measuring text with fonts.
func Layout(root *dom.Node, viewport geom.Vec2, fonts box.Fonts, opts ...Option) *box.Tree {
	return layoutIn(root, spaces{def(viewport.X), def(viewport.Y)}, fonts, false, opts...)
}

// Option configures a Layout.
type Option func(*tree)

// Images gives layout the natural sizes of replaced elements' pictures, such as an img's
// src; without it an img is empty.
func Images(i box.Images) Option { return func(t *tree) { t.images = i } }

// Timed has layout call timed as it lays out each element for good (not a measure), and
// the func it gives, when not nil, once the element and all it holds are laid out: for a
// profiler timing subtrees.
func Timed(timed func(e *dom.Node) func()) Option { return func(t *tree) { t.timed = timed } }

// Retained keeps a layout's nodes for the next layout: an element whose subtree did not
// change since (no DirtyLayout or DirtyDescendant, the same style and children) keeps its
// nodes, caches and boxes, so only the path to what changed is laid out again; an element
// on that path, unchanged itself, is built again in its own node and box. The tree's Of is
// one map updated in place, its Dropped what each layout took out of it.
type Retained struct {
	nodes map[*dom.Node]*node
	of    map[*dom.Node]*box.Box
	gen   uint32
	unit  float32
	// escaped are the boxes the last layout marked Escapes, cleared before
	// the next marks its own, as kept boxes aren't written again, and
	// escapedBefore the room for those.
	escaped, escapedBefore []*box.Box
	// replaced and gone are the sweep's lists, kept for their room, as are written and
	// dropped, the last layout's Written and Dropped: the tree handed back lists them in
	// that room, read before the next layout.
	replaced []keyed
	gone     []*node
	written  []*dom.Node
	dropped  []*dom.Node
	// viewport is the box of a viewport that scrolls, and viewportGutter
	// the room its overflow: auto bars took in the last layout.
	viewport       *box.Box
	viewportGutter size
	// barsOn is the viewport's style barsView with its styled bars.
	barsView, barsOn *computed.Computed
	bars             *computed.StyledBars
	// anchors are the anchors of the elements placed by them, where the
	// last layout placed them.
	anchors *anchoring
	// turns are the styles the last layout turned into vertical frames.
	turns map[turnKey]*computed.Computed
	// rootStyles is the root's style as the last layout took it.
	rootStyles rootStyles
	// unpadded are the styles tables whose borders collapse are laid out with, by their
	// own.
	unpadded map[*computed.Computed]*computed.Computed
	// tree is the last layout's, whose InkKept the next takes on.
	tree *box.Tree
	// rem is the font-size of the root as the last layout read it.
	rem float32
	// held is what is kept, as summed after the layout numbered heldAt (gen).
	held   box.Held
	heldAt uint32
}

// Retain lays out reusing r's nodes, and keeps this layout's in r.
func Retain(r *Retained) Option { return func(t *tree) { t.keep = r } }

// layoutIn lays root out; a retained layout in which a scroll container's
// gutter came or went lays out once more, the elements whose gutter changed
// built again with it, so the boxes that shrink to fit around them measure
// it, as Chrome's layout takes the scrollbar in at once. So does a layout
// that moved the anchors of an element positioned by them, that element
// built again with them where they now stand, up to maxAnchorPasses
// times for anchors placed by anchors.
func layoutIn(root *dom.Node, avail spaces, fonts box.Fonts, rounding bool, opts ...Option) *box.Tree {
	var probe tree
	for _, o := range opts {
		o(&probe)
	}
	anchors := &anchoring{of: map[*dom.Node]*anchorsOf{}}
	if k := probe.keep; k != nil {
		if k.anchors == nil {
			k.anchors = anchors
		}
		anchors = k.anchors
	}
	var out *box.Tree
	var written, dropped []*dom.Node
	for pass := 0; ; pass++ {
		if pass == 1 {
			// the passes after the first write in the room the first's lists stand in
			written, dropped = slices.Clone(written), slices.Clone(dropped)
		}
		next, regutter, t := layoutOnce(root, avail, fonts, rounding, anchors, opts...)
		if pass == 0 {
			written, dropped = next.Written, next.Dropped
		} else {
			written, dropped = append(written, next.Written...), append(dropped, next.Dropped...)
		}
		out = next
		again := regutter
		if pass > 0 {
			again = nil
		}
		if len(anchors.of) > 0 && pass < maxAnchorPasses {
			again = append(again, t.refreshAnchors(out, anchors)...)
		}
		if len(again) == 0 {
			break
		}
		for _, e := range again {
			dom.Data(e).Dirty |= dom.DirtyLayout
			dom.MarkAbove(e)
		}
	}
	if probe.keep != nil {
		out.Kept = keptForNext{probe.keep}
	}
	out.Anchored = out.Anchored[:0]
	for e := range anchors.of {
		out.Anchored = append(out.Anchored, e)
	}
	if len(written)+len(dropped) == len(out.Written)+len(out.Dropped) {
		return out
	}
	out.Written = appendOnce(out.Written[:0], written, func(k *dom.Node) bool { return out.Of[k] != nil })
	out.Dropped = appendOnce(out.Dropped[:0], dropped, func(k *dom.Node) bool { return out.Of[k] == nil })

	return out
}

// appendOnce appends to list each of nodes that counts, once.
func appendOnce(list, nodes []*dom.Node, counts func(*dom.Node) bool) []*dom.Node {
	seen := make(map[*dom.Node]struct{}, len(nodes))
	for _, k := range nodes {
		if _, again := seen[k]; again || !counts(k) {
			continue
		}
		seen[k] = struct{}{}
		list = append(list, k)
	}

	return list
}

// layoutOnce lays root out once, and lists the elements whose scrollbar
// gutter changed in a retained layout.
func layoutOnce(root *dom.Node, avail spaces, fonts box.Fonts, rounding bool, anchors *anchoring,
	opts ...Option) (*box.Tree, []*dom.Node, *tree) {
	t := &tree{fonts: fonts, out: &box.Tree{Of: map[*dom.Node]*box.Box{}}, anchors: anchors}
	for _, o := range opts {
		o(t)
	}
	if k := t.keep; k != nil {
		if k.unit == unitsPerPoint(fonts) && k.nodes != nil {
			t.prevNodes, t.nodes, t.out.Of = k.nodes, k.nodes, k.of
			t.out.InkKept = k.tree != nil && k.tree.InkKept
			k.relaySvgsInRem(root)
		} else {
			t.nodes, t.lost = map[*dom.Node]*node{}, k.of
		}
		t.gen = k.gen + 1
		t.replaced, t.gone = k.replaced[:0], k.gone[:0]
		// A page may have dropped the nodes of the last layout: their room is kept, not they.
		clear(k.written)
		clear(k.dropped)
		t.out.Written, t.out.Dropped = k.written[:0], k.dropped[:0]
		k.nodes, k.of, k.gen, k.unit = t.nodes, t.out.Of, t.gen, unitsPerPoint(fonts)
		k.rem = rootFontSize(root)
		k.tree = t.out
		defer func() { k.written, k.dropped = t.out.Written, t.out.Dropped }()
		t.prevTurns = k.turns
		defer func() { k.turns = t.turns }()
	}
	t.icb, t.rootEl = avail.values(), root
	r := t.build(root, nil)
	defer t.sweep()
	if r == nil {
		return t.out, nil, t
	}
	port := t.viewportOf(root)
	if !avail.values().both() {
		port = nil
	}
	var gutter, content size
	var start point
	switch {
	case port != nil:
		gutter, content, start = t.viewport(r, avail.values(), port)
	case frameOf(r).Vertical():
		// the initial containing block takes the root's writing mode
		t.root(r, avail.across())
	default:
		t.root(r, avail)
	}
	if rounding {
		t.roundLayout(r)
	} else {
		t.keepLayout(r)
	}
	t.out.Root = r.box
	t.write(r, nil)
	r.box.Parent = nil
	if port != nil {
		t.out.Root = t.viewportBox(r.box, port, avail.values(), gutter, content, start)
	}
	t.out.Live, t.out.Applied = t.out.Live[:0], t.out.Applied[:0]
	t.collectLive(t.out.Root)
	t.markEscapes(r)
	clean(root)
	return t.out, t.regutter, t
}

// clean clears n's layout flags and those below it, down the paths DirtyDescendant marks.
func clean(n *dom.Node) {
	d := dom.Data(n)
	below := d.Dirty&dom.DirtyDescendant != 0
	d.Dirty &^= dom.DirtyLayout
	if below {
		for marked := dom.MarkedOf(n); marked.More(); {
			clean(marked.Child())
		}
		for _, c := range dom.Carried(n) {
			clean(c)
		}
		dom.ClearBelow(n)
	}
	if d.Before != nil {
		clean(d.Before)
	}
	if d.After != nil {
		clean(d.After)
	}
}

type tree struct {
	fonts  box.Fonts
	out    *box.Tree
	images box.Images
	// timed is Timed's, nil without it.
	timed func(e *dom.Node) func()
	// keep, when set, holds the nodes kept between layouts: prevNodes are the last
	// layout's, nodes this one's, the same map unless the unit changed, and gen counts
	// the layouts.
	keep      *Retained
	prevNodes map[*dom.Node]*node
	nodes     map[*dom.Node]*node
	gen       uint32
	// replaced are the keys rebuilt nodes held besides their elements, dropped unless
	// written again; gone the nodes rebuilt nodes held, dropped unless reached again;
	// lost the last layout's Of when this one started anew.
	replaced []keyed
	gone     []*node
	lost     map[*dom.Node]*box.Box
	// rubyColumns is the style of the columns of each ruby style.
	rubyColumns map[*computed.Computed]*computed.Computed
	// anonymousStyles is the style of the anonymous blocks of each parent style.
	anonymousStyles map[*computed.Computed]*computed.Computed
	// labelStyles is the style of the label row of each listbox optgroup style.
	labelStyles map[*computed.Computed]*computed.Computed
	// anonymousTables is the style of the anonymous tables, block and inline, of each
	// style they inherit from.
	anonymousTables map[anonymousKey]*computed.Computed
	// unpadded is Retained's unpadded for a layout that keeps nothing.
	unpadded map[*computed.Computed]*computed.Computed
	// flowStyles are the styles multi-column containers lay their content out with, by
	// their own.
	flowStyles map[flowKey]*computed.Computed
	// breakStyles are the styles of the line breaks br elements hold, by their own.
	breakStyles map[*computed.Computed]*computed.Computed
	// regutter are the elements whose scrollbar gutter changed in this
	// retained layout.
	regutter []*dom.Node
	// laidOut counts the nodes laid out, not measured.
	laidOut int
	// lookups, when set, counts the cache lookups of a layout, for tests.
	lookups *int
	// asciiFallback remembers, by style, whether ASCII text of it draws with a fallback
	// face (asciiFallsBack).
	asciiFallback map[*computed.Computed]bool
	// translate, when set, is what each text node says, from its own text.
	translate func(message string) string
	// implicit gives an element's implicit anchor, and anchors are where
	// the last layout placed the anchors of the elements that read them.
	implicit func(*dom.Node) *dom.Node
	anchors  *anchoring
	// turns are the styles turned into vertical frames in this layout, and prevTurns
	// those of the last, which it takes again; icb is the initial containing block.
	turns, prevTurns map[turnKey]*computed.Computed
	icb              size
	// rootEl is the root element, and rootStyles its style with its body's
	// writing mode and direction, outside a retained layout.
	rootEl     *dom.Node
	rootStyles rootStyles
}

type context uint8

const (
	contextLeaf context = iota
	contextNone
	contextBlock
	contextFlex
	contextGrid
	contextTable
)

// node is one box as the algorithms see it: an element, or an anonymous block around
// inline content.
type node struct {
	box *box.Box
	// st is the node's style in the frame of its parent's content, and inner, when not
	// the same, in its own, which it lays its content out with (turnedLayout); across is
	// set when the two frames' lines run on other axes, and inside while its own layout
	// runs.
	st             *computed.Computed
	inner          *computed.Computed
	across, inside bool
	kids           []*node
	// inline is the text the node lays out in lines, when its content is inline.
	inline *inlineContent
	// items and itemRefs are the block items of the node's children, built in place at
	// each of its block layouts (blockItems).
	items    []blockItem
	itemRefs []*blockItem

	cache cache
	// limiting is set while the node's content-keyword min and max sizes
	// are measured, which lays it out without them.
	limiting  bool
	unrounded placed
	final     placed
	absolute  point
	hoisted   []*node
	parent    *node
	// placer is the containing block that placed n, an out-of-flow box, when its frame
	// isn't the one of n's parent's content: n is laid out and written in placer's.
	placer *node
	grid   *gridInfo
	// subgrid is what its grid hands it in each axis it is a subgrid in.
	subgrid [2]*subgridAxis
	// shim is the room above an item of a subgrid of rows aligned on its baseline, where the
	// grid round it aligned it with its own, sharing is set.
	shim    float32
	sharing bool
	// row is a table row's cells' widths and heights, kept with the row;
	// captionRoom a table's captions' room above and below its grid.
	row         *tableRow
	captionRoom [2]float32
	// cut marks a cell a collapsed row or column narrowed, its content clipped.
	cut bool
	// atomic marks an atomic inline, placed by its owner's lines; pendingOOF is what its
	// layout surfaced for an ancestor to place.
	atomic     bool
	pendingOOF []oofCandidate
	// lead is how far the line a ruby column stands on starts before it, its
	// content's tab stops measured from there; tabbed marks a column whose
	// base holds a tab.
	lead   float32
	tabbed bool
	// column is set on the column of a ruby's pair.
	column  *rubyColumn
	control controlKind
	role    tableRole
	// slider marks a range laid out as Chrome's: a row of its ::before, its
	// slider container and its ::after.
	slider bool
	// cell marks a table's cell, an element or an anonymous one; lowered is how far its
	// content stands below its content box's top to have its first line on its row's
	// baseline.
	cell    bool
	lowered float32
	// shared is the borders of a table that collapses them, and collapsed what that
	// leaves the table or one of its cells for borders, nil where borders are apart.
	shared    *borderGrid
	collapsed *rect
	// replaced is an img, natural its picture's size (zero without one); a range's
	// natural is the least content it takes, its track's (rangeNatural).
	replaced bool
	natural  size
	// missing is set for an img whose picture Images doesn't find (keepsItsSize).
	missing bool
	// shape is what a picture that doesn't ask for a size of pixels asks
	// for, sized being whether the img has one: natural is then the size
	// it takes with no other, but with proportions alone (fills), where
	// it takes the width it is given.
	shape box.Intrinsic
	sized bool
	// intrinsic is set once a layout of the node read its picture's size or
	// proportions: with a width and a height of its own it never does.
	intrinsic bool
	// gutter is the scrollbar room layout chose beyond the style's, overflow auto's once the
	// content overflows.
	gutter size
	// children are the element's children it was built from; fresh marks a node built in
	// this layout, performed the layout in which its own layout last ran, and reached the
	// last layout that built or kept it.
	children  []*dom.Node
	fresh     bool
	performed uint32
	reached   uint32
	// touched is the last layout in which the node's layout ran, or one under it did.
	// still is set by the placing pass of a kept layout when the node is untouched
	// and stands where the last layout left it, as laid then (at, as): the passes after
	// leave its subtree as it is, with what they gathered under it last time
	// (liveBelow, rememberedBelow) or skip it (hoistsBelow unset).
	touched uint32
	still   bool
	// strayed is whether a box under the node, placed by a containing block above it, may
	// stand elsewhere than in the last layout: still, the node is written to reach it.
	strayed         bool
	at              point
	as              placed
	liveBelow       []*box.Box
	rememberedBelow []*box.Box
	hoistsBelow     bool
	// contents are the display: contents elements it flattened, with their boxes;
	// anonymous is set when it wraps inline content in anonymous blocks among its kids.
	contents  []keyed
	anonymous bool
	// cuts are the inline elements among its content that blocks cut in parts.
	cuts []*cutInline
	// readsParent is set when the node's style resolves against its parent's size, which
	// its cache then keys on.
	readsParent bool
	// holdsFloats is set when a float is among its kids or under one of them: laid out
	// in its parent's formatting context, it places floats there each time.
	holdsFloats bool
	// floatsAhead is set where a float stands among its kids ahead of lines that hold what
	// the document has before it.
	floatsAhead bool
	// raisedRoom is set on the room a raised drop cap takes above its lines.
	raisedRoom bool
	// inLines is the float's place among the lines of the content it is in, nil for a
	// float before any.
	inLines *lineFloat
	// columns is how a multi-column container's last layout cut its flow, and frag the
	// node's place in the flow of the multi-column container it is in, nil outside one.
	columns *columnSet
	frag    *flowFrag
	// clamp is what a line clamp left of the node's lines in its last layout, and
	// discarded is set when the node follows the last line a line-clamp shows.
	clamp     clampOut
	discarded bool
	// cutsFloats is set on a box whose line-clamp has hidden lines (box.Box.CutsFloats).
	cutsFloats bool
	// option is the position option an element placed by its anchors took, nil for others.
	option *box.PositionOption
}

// clampOut is what a line clamp leaves of a node's lines: how many it shows, 0 for all,
// whether the last of them ends in an ellipsis, and whether those after are not drawn.
type clampOut struct {
	shown    int
	ellipsis bool
	hides    bool
}

func (n *node) context() context {
	switch {
	case n.st.Display == computed.DisplayNone:
		return contextNone
	case n.role == roleTable && (len(n.kids) > 0 || n.st.BorderCollapse):
		return contextTable
	case n.inline != nil, len(n.kids) == 0 && !n.isGrid():
		return contextLeaf
	case n.slider:
		return contextFlex
	}
	switch n.st.Display {
	case computed.FlexDisplay, computed.InlineFlex:
		return contextFlex
	case computed.GridDisplay, computed.InlineGrid:
		return contextGrid
	case computed.Inline, computed.Block, computed.InlineBlock, computed.DisplayNone, computed.Contents:
	}
	return contextBlock
}

// isBlockLeaf reports a childless node with block display, which Taffy treats as a block.
func (n *node) isBlockLeaf() bool {
	return len(n.kids) == 0 && isBlockDisplay(n.st.Display)
}

func isBlockDisplay(d computed.Display) bool {
	return d == computed.Block || d == computed.InlineBlock || d == computed.Inline
}

func styleOf(n *dom.Node) *computed.Computed {
	if s := dom.Data(n).Style; s != nil {
		return s
	}
	return computed.Initial()
}

// styleFor is e's style as layout takes it: the root's with the writing mode
// and direction of its body, as CSS Writing Modes has the root use them, one
// copy while the two styles are the same.
func (t *tree) styleFor(e *dom.Node) *computed.Computed {
	st := styleOf(e)
	if e != t.rootEl {
		return st
	}
	body := bodyOf(e)
	if body == nil {
		return st
	}
	b := styleOf(body)
	if b.Mode == st.Mode && b.Dir == st.Dir {
		return st
	}
	k := &t.rootStyles
	if t.keep != nil {
		k = &t.keep.rootStyles
	}
	if k.own != st || k.on.Mode != b.Mode || k.on.Dir != b.Dir {
		c := st.Clone()
		c.Mode, c.Dir = b.Mode, b.Dir
		k.own, k.on = st, c
	}
	return k.on
}

// unpaddedTable is st, or, for a table whose borders collapse, st without its padding,
// which such a table has none of (CSS 2 §17.6.2).
func (t *tree) unpaddedTable(st *computed.Computed) *computed.Computed {
	if !st.Table || !st.BorderCollapse || st.Padding == (computed.Sides[computed.Length]{}) {
		return st
	}
	m := &t.unpadded
	if t.keep != nil {
		m = &t.keep.unpadded
	}
	if u := (*m)[st]; u != nil {
		return u
	}
	if *m == nil {
		*m = map[*computed.Computed]*computed.Computed{}
	}
	u := st.Clone()
	u.Padding = computed.Sides[computed.Length]{}
	(*m)[st] = u
	return u
}

// rootStyles holds the root's style own as on, with its body's writing mode and
// direction.
type rootStyles struct{ own, on *computed.Computed }

// bodyOf is root's first body child, nil for none, and for a root that is no html.
func bodyOf(root *dom.Node) *dom.Node {
	if dom.TagOf(root) != dom.HTML {
		return nil
	}
	for c := range dom.ChildrenOf(root) {
		if !c.IsText() && dom.TagOf(c) == dom.Body {
			return c
		}
	}
	return nil
}

// build makes the node of an element and its subtree, nil for display: contents (whose
// children the parent takes). One of display: none has a node and an empty box, and what it
// holds has neither: it has no style.
func (t *tree) build(e *dom.Node, parent *node) *node {
	if n := t.kept(e, parent); n != nil {
		t.adopt(n, parent)
		return n
	}
	n := t.element(e, parent)
	if n.box.Style.Display == computed.DisplayNone {
		return n
	}
	if n.ranged() {
		n.natural = rangeNatural(n.box.Style)
	}
	if k := controlPartOf(e); k != noPart {
		t.buildParts(n, k)
		return n
	}
	if baseSelectParted(e, n.box.Style) {
		t.buildSelectParts(n)
		return n
	}
	if k := controlOf(e); k != noControl {
		t.buildControl(n, k)
		return n
	}
	if isTable(e) {
		t.buildTable(n, t.drawn(n, e))
		return n
	}
	if pictured(e) {
		t.buildImage(n, e)
		return n
	}
	if dom.TagOf(e) == dom.Canvas {
		buildCanvas(n, e)
		n.turnPicture()
		return n
	}
	if dom.TagOf(e) == dom.Iframe {
		buildFrame(n)
		n.turnPicture()
		return n
	}
	if inListBox(e) {
		t.buildOptgroup(n)
		return n
	}
	if showsNothingItHolds(e) {
		t.buildChildren(n, t.backdropAlone(n, e))
		return n
	}
	t.buildChildren(n, t.boxed(n, e))
	return n
}

// showsNothingItHolds reports a meter or a progress: what it holds is for browsers that do not
// know it, and is not drawn, as in Chrome.
func showsNothingItHolds(e *dom.Node) bool {
	tag := dom.TagOf(e)

	return tag == dom.Meter || tag == dom.Progress
}

// backdropAlone lists the ::backdrop of e, which covers the page under it, and nothing else of it.
func (t *tree) backdropAlone(owner *node, e *dom.Node) []item {
	backdrop := dom.Data(e).Backdrop()
	if backdrop == nil {
		return nil
	}

	return t.flat(owner, backdrop)
}

// kept is e's node from the last layout when nothing under e changed since.
func (t *tree) kept(e *dom.Node, parent *node) *node {
	n := t.prevNodes[e]
	if n == nil {
		return nil
	}
	d := dom.Data(e)
	if d.Dirty&(dom.DirtyLayout|dom.DirtyDescendant) != 0 || n.box.Style != t.styleFor(e) ||
		n.st != t.turned(t.styleFor(e), outerFrame(parent, t.styleFor(e))) || !dom.SameDrawn(e, n.children) {
		return nil
	}
	return n
}

// element is a node for e to build its subtree in: e's node from the last layout, taken
// again with its box and emptied, when e itself is unchanged and only something under it
// did, else a new one.
func (t *tree) element(e *dom.Node, parent *node) *node {
	st := t.unpaddedTable(t.styleFor(e))
	old := t.prevNodes[e]
	if n := old; n != nil && n.box.Style == st && dom.Data(e).Dirty&dom.DirtyLayout == 0 &&
		dom.SameDrawn(e, n.children) {
		t.retire(n, false)
		b := n.box
		*b = box.Box{Kind: box.Element, Node: e, Style: st, Children: b.Children[:0]}
		*n = node{box: b, st: st, parent: parent, fresh: true, readsParent: n.readsParent,
			kids: n.kids[:0], children: n.children, gutter: n.gutter, reached: t.gen,
			items: n.items[:0], itemRefs: n.itemRefs[:0]}
		t.frame(n, st, outerFrame(parent, st))
		t.place(e, b)
		t.nodes[e] = n
		return n
	}
	b := &box.Box{Kind: box.Element, Node: e, Style: st}
	t.place(e, b)
	n := &node{box: b, st: st, parent: parent, fresh: true, readsParent: readsParent(st), reached: t.gen}
	t.frame(n, st, outerFrame(parent, st))
	if t.nodes != nil {
		if old != nil {
			t.retire(old, true)
			n.gutter = old.gutter
		}
		t.nodes[e] = n
		n.children = slices.Collect(dom.Drawn(e))
	}
	return n
}

// place gives k the box b in the tree's Of, and takes the scroll offset k has from when it
// was a scroll container. The root's is the viewport's.
func (t *tree) place(k *dom.Node, b *box.Box) {
	data := dom.Data(k)
	if data.Scroll() != (geom.Vec2{}) && dom.ParentOf(k) != nil && !isScrollContainer(b.Style) {
		data.SetScroll(geom.Vec2{})
	}

	t.out.Of[k] = b
	t.out.Written = append(t.out.Written, k)
}

// placeNodeless places e's box b where e has no node: an inline element, or display:
// contents. The node it had as a block goes, with all it held: no other retires it, the
// children of the element above being the same.
func (t *tree) placeNodeless(e *dom.Node, b *box.Box) {
	t.place(e, b)
	t.leave(e)
}

// leftOut reports an element of display: none among a line's, which gets no box there, and
// lets go of the node it had.
func (t *tree) leftOut(e *dom.Node, st *computed.Computed) bool {
	if st.Display != computed.DisplayNone {
		return false
	}
	t.leave(e)

	return true
}

// leave lets go of the node e had in the last layout, with all it held, where this one
// builds none for it.
func (t *tree) leave(e *dom.Node) {
	if old := t.nodes[e]; old != nil {
		t.gone = append(t.gone, old)
	}
}

// keyed is a key of the tree's Of with the box a node wrote for it.
type keyed struct {
	key *dom.Node
	box *box.Box
}

// retire notes what old, the last layout's node of an element built again, held besides
// its element for sweep: its text runs, spans and display: contents boxes, its atomic
// inlines, and all its anonymous blocks held, as they are built anew each time; its kids
// too when
// they may be gone, which they can't be from an element of the same children holding no
// inline content or display: contents.
func (t *tree) retire(old *node, kids bool) {
	t.retireInline(old)
	if old.anonymous {
		for _, k := range old.kids {
			switch {
			case k.box.Kind == box.AnonymousBlock:
				t.retireInline(k)
				t.replaced = append(t.replaced, k.contents...)
				t.gone = append(t.gone, k.kids...)
			case k.st.Float != computed.FloatNone:
				// maybe a float from inside an inline element, no child of the element's
				t.gone = append(t.gone, k)
			}
		}
	}
	t.replaced = append(t.replaced, old.contents...)
	if kids || old.inline != nil || len(old.contents) > 0 {
		t.gone = append(t.gone, old.kids...)
	}
}

// retireInline notes old's text runs and spans, and its atomic inlines.
func (t *tree) retireInline(old *node) {
	c := old.inline
	if c == nil {
		return
	}
	for _, r := range c.runs {
		if r.atomic != nil {
			t.gone = append(t.gone, r.atomic.node)
		} else if r.box.Node != nil {
			t.replaced = append(t.replaced, keyed{r.box.Node, r.box})
		}
	}
	for _, s := range c.spans {
		t.replaced = append(t.replaced, keyed{s.box.Node, s.box})
	}
	if c.back != nil {
		t.replaced = append(t.replaced, keyed{c.back.Node, c.back})
	}
}

// sweep takes out of the tree's Of and nodes, once the layout is written, what it no
// longer reaches: a retired key nothing wrote again, a retired node's element no build or
// adoption reached, with all it held. With a new unit, every key of the last layout's
// not written again is lost.
func (t *tree) sweep() {
	keep := t.keep
	if keep == nil {
		return
	}
	defer func() {
		clear(t.replaced)
		clear(t.gone)
		keep.replaced, keep.gone = t.replaced[:0], t.gone[:0]
	}()
	for _, k := range t.replaced {
		if t.out.Of[k.key] == k.box {
			t.drop(k.key)
		}
	}
	for _, n := range t.gone {
		t.dropUnreached(n)
	}
	for k := range t.lost {
		if _, ok := t.out.Of[k]; !ok {
			t.out.Dropped = append(t.out.Dropped, k)
		}
	}
}

func (t *tree) drop(k *dom.Node) {
	delete(t.out.Of, k)
	delete(t.nodes, k)
	t.out.Dropped = append(t.out.Dropped, k)
}

// dropUnreached drops n's element unless this layout reached it, and then everything n
// held.
func (t *tree) dropUnreached(n *node) {
	if e := n.box.Node; e != nil && n.box.Kind == box.Element {
		if now := t.nodes[e]; now != nil && now.reached == t.gen {
			return
		}
		if t.out.Of[e] == n.box {
			t.drop(e)
		} else if t.nodes[e] == n {
			delete(t.nodes, e)
		}
	}
	if c := n.inline; c != nil {
		for _, r := range c.runs {
			if r.atomic != nil {
				t.dropUnreached(r.atomic.node)
			} else if r.box.Node != nil && t.out.Of[r.box.Node] == r.box {
				t.drop(r.box.Node)
			}
		}
		for _, s := range c.spans {
			if t.out.Of[s.box.Node] == s.box {
				t.drop(s.box.Node)
			}
		}
	}
	for _, k := range n.contents {
		if t.out.Of[k.key] == k.box {
			t.drop(k.key)
		}
	}
	for _, k := range n.kids {
		t.dropUnreached(k)
	}
}

// adopt takes the kept node n, with its subtree, into this layout under parent.
func (t *tree) adopt(n *node, parent *node) {
	n.parent, n.reached = parent, t.gen
	if e := n.box.Node; dom.Data(e).Placed != n.box {
		t.out.Written = append(t.out.Written, e)
	}
}

// buildChildren gives n its in-flow children: elements, and the text between them either
// as n's own inline content or wrapped in anonymous blocks.
func (t *tree) buildChildren(n *node, children []item) {
	t.buildItems(n, spaced(n, n.flexOrGrid(), t.lift(n, children)))
}

// buildItems gives n its in-flow children from items.
func (t *tree) buildItems(n *node, items []item) {
	inFlexOrGrid := n.flexOrGrid()
	if !inFlexOrGrid && !hasBlockChild(items) {
		t.buildInline(n, items)
		return
	}
	var run []item
	// inFlow is set once the container holds content in the flow: the anonymous blocks
	// after it don't start with the container's first line.
	inFlow := false
	// marked is the item whose marker stands inside it until a line takes the marker:
	// the first, or one of its own before a first block.
	marked := insideMarked(n, inFlexOrGrid)
	flush := func() {
		if onlyCollapsibleSpace(run) && marked == nil {
			run = nil
			return
		}
		anon := t.anonymous(n)
		content := t.inlineOf(anon, run, marked)
		marked = nil
		n.liftFloats(anon)
		if content != nil {
			content.unindented, content.cap = inFlow, n.dropCap()
			anon.inline = content
			n.kids = append(n.kids, anon)
			n.anonymous = true
			inFlow = inFlow || !content.placing
		} else {
			emptyParts(run, len(n.kids))
			n.takePlaced(anon)
		}
		run = nil
	}
	for i := 0; i < len(items); i++ {
		it := items[i]
		if it.text != nil {
			run = append(run, it)
			continue
		}
		if it.part != nil {
			flush()
			n.kids, inFlow = append(n.kids, it.part), true
			continue
		}
		st := styleOf(it.element)
		if !inFlexOrGrid && it.cut == nil && partOf(it.element) != computed.NoTablePart {
			parts, next := tableParts(items, i)
			flush()
			n.kids = append(n.kids, t.anonymousTable(n, parts))
			n.anonymous, inFlow = true, true
			i = next - 1
			continue
		}
		if !inFlexOrGrid && (st.Float != computed.FloatNone || st.Display == computed.DisplayNone) {
			run = t.floatAmong(n, run, it, inFlow)
			continue
		}
		if !inFlexOrGrid && placedAmong(it.element) ||
			(!inFlexOrGrid || n.st.WebkitBox || n.slider) && !elementBlockLevel(it.element) {
			run = append(run, it)
			continue
		}
		flush()
		n.kids = append(n.kids, t.build(it.element, n))
		inFlow = inFlow || st.Display != computed.DisplayNone && !outOfFlow(st.Position)
	}
	flush()
	n.noteFloats()
}

// flexOrGrid reports a node that lays its children out as flex or grid items.
func (n *node) flexOrGrid() bool {
	d := n.st.Display
	return n.slider || d == computed.FlexDisplay || d == computed.InlineFlex || d == computed.GridDisplay ||
		d == computed.InlineGrid
}

// isGrid reports a grid container, laid out by its tracks even when it holds nothing.
func (n *node) isGrid() bool {
	return !n.slider && (n.st.Display == computed.GridDisplay || n.st.Display == computed.InlineGrid)
}

// noteFloats sets holdsFloats where a float is among n's kids or under one of them.
func (n *node) noteFloats() {
	for _, k := range n.kids {
		if k.st.Float != computed.FloatNone || k.holdsFloats {
			n.holdsFloats = true
		}
	}
}

// floatAmong takes the float it among n's inline content, of which run stands before it:
// before the content, the text going on round it, when run holds no line yet, else in run,
// placed among its lines. As in Chrome, what run has out of the flow stands before the float
// once n holds content in the flow, and on the line round it at n's start. An element that
// shows no box stands before the content too, whose lines go on as if it were not there.
func (t *tree) floatAmong(n *node, run []item, it item, inFlow bool) []item {
	if styleOf(it.element).Display == computed.DisplayNone {
		n.kids = append(n.kids, t.build(it.element, n))

		return run
	}
	if !holdsNoLine(run) {
		return append(run, it)
	}
	if inFlow {
		run = slices.DeleteFunc(run, func(before item) bool {
			if before.element == nil {
				return false
			}
			n.kids = append(n.kids, t.build(before.element, n))

			return true
		})
	}

	k := t.build(it.element, n)
	k.inLines = nil
	n.kids = append(n.kids, k)
	n.floatsAhead = n.floatsAhead || !onlyCollapsibleSpace(run)

	return run
}

// spaced is items less, in a -webkit-box laid out as flex, the white space between its
// children: Chrome drops it between inline ones too.
func spaced(n *node, inFlexOrGrid bool, items []item) []item {
	if !n.st.WebkitBox || !inFlexOrGrid {
		return items
	}
	return slices.DeleteFunc(items, func(it item) bool {
		return it.text != nil && onlyCollapsibleSpace([]item{it})
	})
}

// tableParts lists the table parts that follow one another from items[i], with the white
// space between them, and the index after the last: what one anonymous table wraps.
func tableParts(items []item, i int) ([]*dom.Node, int) {
	var parts []*dom.Node
	kept, end := 0, i
	for j := i; j < len(items); j++ {
		it := items[j]
		if it.text != nil && isCollapsibleSpace(it.text.Text()) {
			parts = append(parts, it.text)
			continue
		}
		if it.element == nil || it.cut != nil || partOf(it.element) == computed.NoTablePart {
			break
		}
		parts = append(parts, it.element)
		kept, end = len(parts), j+1
	}
	return parts[:kept], end
}

// buildInline gives n inline content alone: its items as its own lines, nodes for those
// not shown, and, as its lines are gathered, for those out of the flow.
func (t *tree) buildInline(n *node, items []item) {
	for _, it := range items {
		if it.element != nil && styleOf(it.element).Display == computed.DisplayNone {
			n.kids = append(n.kids, t.build(it.element, n))
		}
	}
	n.inline = t.inlineOf(n, items, insideMarked(n, false))
}

// outsideMarked reports n a list item whose marker stands outside it.
func outsideMarked(n *node) bool {
	return n.st.ListItem && !n.st.ListInside && n.box.Kind == box.Element
}

// insideMarked is n where it is a list item whose marker stands inside it, nil
// otherwise or when it lays its children out as a flex or grid container.
func insideMarked(n *node, flexOrGrid bool) *node {
	if n.st.ListItem && n.st.ListInside && n.box.Kind == box.Element && !flexOrGrid {
		return n
	}
	return nil
}

// liftFloats moves the floats inside an anonymous block's inline elements to n, where
// they stand before the block.
func (n *node) liftFloats(anon *node) {
	kept := anon.kids[:0]
	for _, k := range anon.kids {
		if k.st.Float == computed.FloatNone {
			kept = append(kept, k)
			continue
		}
		k.parent = n
		n.kids = append(n.kids, k)
		if h := k.st.InitialLetter.Raise; h > 0 {
			n.kids = append(n.kids, raisedRoom(anon, h))
		}
		n.anonymous, n.floatsAhead = true, true
	}
	anon.kids = kept
}

// dropCap is the drop cap that stands before n's lines, nil for none.
func (n *node) dropCap() *node {
	at := slices.IndexFunc(n.kids, func(k *node) bool {
		letter := k.box.Node != nil && dom.Data(k.box.Node).Letter() != nil

		return letter && k.st.Float != computed.FloatNone && k.st.InitialLetter.Size > 0
	})
	if at < 0 {
		return nil
	}

	return n.kids[at]
}

// takePlaced moves to n what stands out of the flow in anon, an anonymous block of no line
// that n does not keep.
func (n *node) takePlaced(anon *node) {
	for _, k := range anon.kids {
		k.parent = n
		n.kids = append(n.kids, k)
	}
	anon.kids = nil
}

// raisedRoom is an empty block of anon's style h tall beside it: the room a
// drop cap raised over its first line takes above the lines.
func raisedRoom(anon *node, h float32) *node {
	s := anon.st.Clone()
	s.Size.Height = computed.Px(h)
	room := &box.Box{Kind: box.AnonymousBlock, Style: s}

	return &node{box: room, st: s, parent: anon.parent, fresh: true, raisedRoom: true}
}

// onlyCollapsibleSpace reports a run of text nodes that white-space collapses away.
func onlyCollapsibleSpace(run []item) bool {
	for _, it := range run {
		if it.text == nil {
			return false
		}
		st := styleOf(it.text)
		if p := dom.DrawnIn(it.text); p != nil {
			st = styleOf(p)
		}
		if !collapses(st.WhiteSpace) || !isCollapsibleSpace(it.text.Text()) {
			return false
		}
	}
	return true
}

// placedAmong reports an element e out of the flow: among inline content it stands where its
// line has got to, whatever its display, and breaks none. A backdrop stands in no line, but
// on the element it is of, where paint finds it.
func placedAmong(e *dom.Node) bool {
	st := styleOf(e)

	return outOfFlow(st.Position) && st.Display != computed.DisplayNone && dom.PseudoOf(e) != dom.Backdrop
}

// holdsNoLine reports a run of white space that collapses away and of elements out of the
// flow, which take no line by themselves.
func holdsNoLine(run []item) bool {
	for _, it := range run {
		placed := it.element != nil && it.cut == nil && placedAmong(it.element)
		if !placed && !onlyCollapsibleSpace([]item{it}) {
			return false
		}
	}

	return true
}

type item struct {
	element *dom.Node
	text    *dom.Node
	// part is a control's part, built already (buildParts).
	part *node
	// cut is set on a part of an inline element blocks cut: inside are the children of
	// the element the part holds, first and last say which of its parts it is.
	cut         *cutInline
	inside      []item
	first, last bool
}

// cutInline is an inline element holding blocks in the flow. They cut it in parts, the
// lines before, between and after them, and stand among its container's children. Its
// box says where the element is, round its parts and its blocks as Chrome's
// getBoundingClientRect; the parts draw it, each a box of its own.
type cutInline struct {
	box    *box.Box
	parts  []*box.Box
	blocks []*dom.Node
	// empty are its parts that hold no line, each by how many of its container's kids
	// stand before it: a place of no size the element's box reaches, as Chrome's.
	empty []int
}

// emptyParts notes a run of no line, after the first before kids of its container, on
// the cut elements whose parts it holds.
func emptyParts(run []item, before int) {
	for _, it := range run {
		if it.cut != nil {
			it.cut.empty = append(it.cut.empty, before)
			emptyParts(it.inside, before)
		}
	}
}

// emptyPart is where a part of no line stands in n, after the first before of its
// kids: under the last of them in the flow, at the start of n's content.
func (n *node) emptyPart(before int) geom.Rect {
	at := geom.Rect{X: n.final.border.l + n.final.padding.l, Y: n.final.border.t + n.final.padding.t}
	for _, k := range n.kids[:before] {
		if k.st.Display != computed.DisplayNone && k.st.Float == computed.FloatNone && !outOfFlow(k.st.Position) {
			at.Y = k.box.Pos.Y + k.box.Size.Y
		}
	}
	return at
}

// lift is items with the blocks inside their inline elements lifted among them, each
// such element cut in parts round its blocks and noted on owner.
func (t *tree) lift(owner *node, items []item) []item {
	if !slices.ContainsFunc(items, func(it item) bool { return it.element != nil && cutByBlocks(it.element) }) {
		return items
	}
	var out []item
	for _, it := range items {
		if it.element == nil || !cutByBlocks(it.element) {
			out = append(out, it)
			continue
		}
		b := &box.Box{Kind: box.Element, Node: it.element, Style: styleOf(it.element)}
		t.placeNodeless(it.element, b)
		cut := &cutInline{box: b}
		owner.cuts = append(owner.cuts, cut)
		owner.contents = append(owner.contents, keyed{it.element, b})
		part := item{element: it.element, cut: cut, first: true}
		for _, in := range t.lift(owner, t.boxed(owner, it.element)) {
			if in.cut != nil || in.element == nil || !inFlowBlock(in.element) || partOf(in.element) != computed.NoTablePart {
				part.inside = append(part.inside, in)
				continue
			}
			cut.blocks = append(cut.blocks, in.element)
			out = append(out, part, in)
			part = item{element: it.element, cut: cut}
		}
		part.last = true
		out = append(out, part)
	}
	return out
}

// placeCuts puts the box of each inline element blocks cut in n round its parts and its
// blocks, once n's children are written, the blocks moved with the inline elements
// position: relative moves. The box of each element counts its blocks where its own
// offset alone moves them, as Chrome's.
func (n *node) placeCuts(of map[*dom.Node]*box.Box) {
	cb := size{n.final.size.w - n.final.padding.horizontal() - n.final.border.horizontal(), none}
	moved := map[*box.Box]bool{}
	holder := n.nearestElement()
	for _, c := range n.cuts {
		for _, e := range c.blocks {
			if b := of[e]; b != nil && b.Parent == n.box && !moved[b] {
				moved[b] = true
				b.Unsettle()
				b.Pos = b.Pos.Add(movedAround(dom.DrawnIn(e), holder, cb))
				b.Stacked, b.StackZ = stackOf(e, holder)
			}
		}
	}
	for _, c := range n.cuts {
		var r geom.Rect
		found := false
		for _, p := range c.parts {
			at, ok := p.Pos, false
			for a := p.Parent; a != nil && !ok; a = a.Parent {
				if ok = a == n.box; !ok {
					at = at.Add(a.Pos)
				}
			}
			if ok {
				r = unionRect(r, geom.Rect{X: at.X, Y: at.Y, W: p.Size.X, H: p.Size.Y}, found)
				found = true
			}
		}
		for _, before := range c.empty {
			at := n.emptyPart(before)
			o := inlineOffset(c.box.Style, cb)
			at.X, at.Y = at.X+o.X, at.Y+o.Y
			r = unionRect(r, at, found)
			found = true
		}
		for _, e := range c.blocks {
			if b := of[e]; b != nil && b.Parent == n.box {
				at := b.Pos.Sub(movedAround(dom.DrawnIn(e), c.box.Node, cb))
				r = unionRect(r, geom.Rect{X: at.X, Y: at.Y, W: b.Size.X, H: b.Size.Y}, found)
				found = true
			}
		}
		c.box.Parent = n.box
		c.box.Parts = &box.Parts{Boxes: c.parts}
		c.box.Unsettle()
		c.box.Pos, c.box.Size = geom.Vec2{X: r.X, Y: r.Y}, geom.Vec2{X: r.W, Y: r.H}
	}
}

// stackOf is whether the nearest positioned inline element holding e below upTo stacks
// it, and at which z-index.
func stackOf(e, upTo *dom.Node) (bool, int) {
	for p := dom.DrawnIn(e); p != nil && p != upTo; p = dom.DrawnIn(p) {
		if st := styleOf(p); isInline(p) && st.Position != computed.Static {
			if st.ZAuto {
				return true, 0
			}
			return true, st.ZIndex
		}
	}
	return false, 0
}

// inFlowBlock reports an element that is a block in the flow of its container.
func inFlowBlock(e *dom.Node) bool {
	st := styleOf(e)
	return st.Display != computed.DisplayNone && !outOfFlow(st.Position) && st.Float == computed.FloatNone &&
		elementBlockLevel(e)
}

// markHeld notes on n's box whether an inline element holds it (box.Box.Held).
func (n *node) markHeld() {
	held := n.box.Kind == box.Element && inInline(n.box.Node)
	if held == n.box.Held {
		return
	}

	n.box.Held = held
	n.box.Unsettle()
}

// inInline reports an element drawn in an inline one, through those of no box between them.
func inInline(e *dom.Node) bool {
	if e == nil {
		return false
	}
	in := dom.DrawnIn(e)
	for in != nil && styleOf(in).Display == computed.Contents {
		in = dom.DrawnIn(in)
	}

	return in != nil && isInline(in)
}

// isInline reports an element whose box is an inline one, its content in its
// container's lines.
func isInline(e *dom.Node) bool {
	st := styleOf(e)
	flows := st.Display == computed.Inline && !outOfFlow(st.Position) && st.Float == computed.FloatNone

	return flows && !isTable(e) && !isField(e)
}

// cutByBlocks reports an inline element holding a block in the flow, through the inline
// elements it holds.
func cutByBlocks(e *dom.Node) bool { return isInline(e) && holdsBlock(e) }

// holdsBlock reports a block in the flow among e's children, those of its display:
// contents children and those of the inline elements it holds; a table part is none,
// standing in the inline table its inline element wraps round it.
func holdsBlock(e *dom.Node) bool {
	for c := range dom.Drawn(e) {
		switch {
		case c.IsText():
		case styleOf(c).Display == computed.Contents:
			if holdsBlock(c) {
				return true
			}
		case partOf(c) != computed.NoTablePart:
		case inRuby(e, c):
		case inFlowBlock(c) || cutByBlocks(c):
			return true
		}
	}
	return false
}

// boxed lists what e's boxes hold of what is drawn in it: all of it, but a closed
// disclosure's own text, which has no style to hide it by.
func (t *tree) boxed(owner *node, e *dom.Node) []item {
	if !closed(e) {
		return t.drawn(owner, e)
	}

	var items []item
	for c := range dom.Drawn(e) {
		if !c.IsText() {
			items = t.flatten(items, owner, c)
		}
	}

	return items
}

// closed reports a disclosure that shows its summary alone.
func closed(e *dom.Node) bool {
	if dom.BehaviourOf(e) != dom.Disclosure {
		return false
	}
	_, open := e.Attr("open")

	return !open && !dom.StateOf(e).Has(dom.Open)
}

// drawn lists all that is drawn in e.
func (t *tree) drawn(owner *node, e *dom.Node) []item {
	var items []item
	for c := range dom.Drawn(e) {
		items = t.flatten(items, owner, c)
	}

	return items
}

// flat lists nodes.
func (t *tree) flat(owner *node, nodes ...*dom.Node) []item {
	var items []item
	for _, c := range nodes {
		items = t.flatten(items, owner, c)
	}

	return items
}

// flatten adds c to items, or what it holds, noted on owner, when it is display: contents.
func (t *tree) flatten(items []item, owner *node, c *dom.Node) []item {
	if c.IsText() {
		return append(items, item{text: c})
	}
	if styleOf(c).Display != computed.Contents {
		return append(items, item{element: c})
	}

	b := &box.Box{Kind: box.Element, Node: c, Style: styleOf(c)}
	t.placeNodeless(c, b)
	owner.contents = append(owner.contents, keyed{c, b})

	return append(items, t.boxed(owner, c)...)
}

func isBlockLevel(st *computed.Computed) bool {
	switch st.Display {
	case computed.Inline, computed.InlineBlock, computed.InlineFlex, computed.InlineGrid:
		return outOfFlow(st.Position)
	case computed.Block, computed.FlexDisplay, computed.GridDisplay, computed.DisplayNone, computed.Contents:
	}
	return true
}

// elementBlockLevel is isBlockLevel for an element, which a table always is. A meter with its
// own look shown as a part of a table stands on a line instead, as in Chrome.
func elementBlockLevel(e *dom.Node) bool {
	st := styleOf(e)
	if meterAsTablePart(e, st) {
		return outOfFlow(st.Position)
	}

	return isBlockLevel(st)
}

func meterAsTablePart(e *dom.Node, st *computed.Computed) bool {
	return dom.TagOf(e) == dom.Meter && st.Appearance.Native() && st.TablePart != computed.NoTablePart
}

// hasBlockChild reports a child that makes the container lay blocks out: one in the flow
// that is block-level, as a float is, or an inline element with a float inside.
func hasBlockChild(items []item) bool {
	for _, it := range items {
		if it.text != nil && floatedLetter(it.text) || it.part != nil {
			return true
		}
		if it.element != nil {
			st := styleOf(it.element)
			if st.Display == computed.DisplayNone || outOfFlow(st.Position) {
				continue
			}
			if elementBlockLevel(it.element) || it.cut != nil ||
				!isAtomicDisplay(st.Display) && floatInside(it.element) {
				return true
			}
		}
	}
	return false
}

// floatedLetter reports a text node whose first letter a floated ::first-letter takes.
func floatedLetter(text *dom.Node) bool {
	g := letterNode(text)
	return g != nil && styleOf(g).Float != computed.FloatNone
}

// floatInside reports a float under the inline element e, through the inline elements
// it holds.
func floatInside(e *dom.Node) bool {
	if isField(e) {
		return false
	}
	for c := range dom.Drawn(e) {
		if c.IsText() {
			if floatedLetter(c) {
				return true
			}
			continue
		}
		st := styleOf(c)
		switch {
		case st.Display == computed.Contents:
			// it has no box for a position or a float of its own
			if floatInside(c) {
				return true
			}
		case st.Display == computed.DisplayNone || outOfFlow(st.Position):
		case st.Float != computed.FloatNone:
			return true
		case !isAtomicDisplay(st.Display) && floatInside(c):
			return true
		}
	}
	return false
}

// anonymous is the block wrapping inline content in a flex, grid or block container: it
// inherits the text properties and nothing else, text-box-trim being none of them.
func (t *tree) anonymous(parent *node) *node {
	st := t.anonymousStyles[parent.st]
	if st == nil {
		s := computed.Initial()
		s.Display = computed.Block
		*s.Text = *parent.st.Text
		s.TextBoxTrim = computed.TrimNone
		st = s
		if t.anonymousStyles == nil {
			t.anonymousStyles = map[*computed.Computed]*computed.Computed{}
		}
		t.anonymousStyles[parent.st] = st
	}
	b := &box.Box{Kind: box.AnonymousBlock, Style: st}
	return &node{box: b, st: st, parent: parent, fresh: true}
}

// write fills the box tree from the laid-out nodes.
func (t *tree) write(n *node, parent *node) {
	t.writeIn(n, parent, true)
}

// gridTracks are a grid container's tracks as laid out, nil for any
// other box.
func (n *node) gridTracks() *box.GridTracks {
	g := n.grid
	isGrid := n.st.Display == computed.GridDisplay || n.st.Display == computed.InlineGrid
	if g == nil || !isGrid {
		return nil
	}
	columns := g.columns.tracks()
	rows := g.rows.tracks()
	return &box.GridTracks{Columns: columns, Rows: rows}
}

// writeIn writes n's box and, when n is new or its layout ran in this one, rebuilds its
// children and text; a kept node laid out from its cache keeps them. placed says n's
// parent placed it this time: an atomic inline keeps its place in a kept span otherwise.
// A still node's subtree is left as it is, what it remembered appended again; its own
// box is written when its parent placed it, as the parent's atoms move into their spans
// from where the write puts them.
func (t *tree) writeIn(n *node, parent *node, placed bool) {
	strayed := n.strayed
	n.strayed = false
	if n.still && !placed && !strayed {
		t.out.Remembering = append(t.out.Remembering, n.rememberedBelow...)
		return
	}
	remembered := len(t.out.Remembering)
	rewrite := t.keep == nil || n.fresh || n.performed == t.gen
	n.fresh = false
	t.writeBox(n, parent, placed)
	if n.still && !strayed {
		t.out.Remembering = append(t.out.Remembering, n.rememberedBelow...)
		return
	}
	t.remember(n)
	defer func() { n.rememberedBelow = append(n.rememberedBelow[:0], t.out.Remembering[remembered:]...) }()
	if !rewrite {
		for _, c := range n.kids {
			// an out-of-flow child stands where its containing block put it, so it moves
			// in n's box when n moves: placed, as that block placed it, n or not
			t.writeIn(c, n, outOfFlow(c.st.Position))
		}
		n.placeCuts(t.out.Of)
		return
	}
	b := n.box
	b.Unsettle()
	b.Children = b.Children[:0]
	if n.inline != nil {
		t.writeText(n)
	}
	for _, c := range n.kids {
		if c.st.Display != computed.DisplayNone {
			b.Append(c.box)
		}
		t.writeIn(c, n, true)
		c.markHeld()
	}
	t.atomsIntoSpans(n)
	t.listMarker(n)
	n.placeCuts(t.out.Of)
}

// shuffled is box.Box.Shuffled for n's box.
func (n *node) shuffled() bool {
	if n.flexOrGrid() {
		// the old box of -webkit-box paints its items as the document has them
		return !n.st.WebkitBox && slices.ContainsFunc(n.kids, func(k *node) bool { return k.st.Order != 0 })
	}

	return n.floatsAhead || n.inline != nil && len(n.kids) > 0
}

// writeBox writes n's box from its final placement: its size and place in its parent's
// box (placed), its edges, what it scrolls, its bars, tracks and columns. It leaves the
// placement in the node's own frame, for what the node holds to be written in.
func (t *tree) writeBox(n *node, parent *node, placed bool) {
	b := n.box
	was, stood := inkShapeOf(b), b.Pos.Sub(b.Sticky)
	outer, in := frameOf(parent), size{}
	if parent != nil {
		in = parent.final.size
	} else if outer = frameOf(n); outer.Vertical() {
		in = t.icb.across()
	}
	if n.placer != nil {
		outer = frameOf(n.placer)
	}
	if n.still {
		// no placing since the last write, which left it in its own frame
		n.final = turnPlaced(n.final, frameOf(n), outer)
	}
	f := turnPlaced(n.final, outer, computed.HorizontalTB)
	b.Size = geom.Vec2{X: f.size.w, Y: f.size.h}
	var framed geom.Vec2
	if n.st.Display != computed.DisplayNone && (placed || !n.atomic) {
		origin := point{}
		if parent != nil {
			origin = parent.absolute
		}
		at := n.absolute
		b.Pos = geom.Vec2{X: at.x - origin.x, Y: at.y - origin.y}
		framed = b.Pos
		if p := n.placer; p != nil {
			b.Pos = placedPos(n, p)
		} else if outer.Vertical() {
			r := turnRect(geom.Rect{X: b.Pos.X, Y: b.Pos.Y, W: n.final.size.w, H: n.final.size.h}, in, outer)
			b.Pos = geom.Vec2{X: r.X, Y: r.Y}
		}
		b.Sticky = geom.Vec2{}
	}
	b.Margin = box.Edges{Top: f.margin.t, Right: f.margin.r, Bottom: f.margin.b, Left: f.margin.l}
	b.Border = box.Edges{Top: f.border.t, Right: f.border.r, Bottom: f.border.b, Left: f.border.l}
	b.Padding = box.Edges{Top: f.padding.t, Right: f.padding.r, Bottom: f.padding.b, Left: f.padding.l}
	b.Content, b.ScrollStart = scrollRange(n.st, f)
	b.Scrollbar = endBars(b.Style, f.scrollbar)
	b.Wrap = box.Edges{Top: n.captionRoom[0], Bottom: n.captionRoom[1]}
	b.Cut = n.cut
	b.Shuffled = n.shuffled()
	b.Discarded = n.discarded
	b.CutsFloats = n.cutsFloats
	b.Option = n.option
	b.Grid = n.gridTracks()
	if n.frag != nil || n.columns != nil || b.Broken || b.Columns != nil {
		n.writeColumns()
		turnBroken(b, framed, in, outer)
	}
	n.final = turnPlaced(n.final, outer, frameOf(n))

	if b.Broken || was != inkShapeOf(b) {
		b.Unsettle()
	}
	if b.Pos != stood && b.Parent != nil {
		b.Parent.Unsettle()
	}
}

// inkShape is what the ink of a box is worked out from that writeBox
// writes, but the pieces columns break it into. Its place is not in it:
// the ink of the box above alone counts it.
type inkShape struct {
	size, content, scrollbar      geom.Vec2
	margin, border, padding, wrap box.Edges
	cut, broken, discarded        bool
}

func inkShapeOf(b *box.Box) inkShape {
	return inkShape{
		size:      b.Size,
		content:   b.Content,
		scrollbar: b.Scrollbar,
		margin:    b.Margin,
		border:    b.Border,
		padding:   b.Padding,
		wrap:      b.Wrap,
		cut:       b.Cut,
		broken:    b.Broken,
		discarded: b.Discarded,
	}
}

// scrollRange is the size of what a box of style st, placed as f, scrolls
// and its least offset: its scrollable overflow, but across a box that
// keeps a stable gutter, the range Chrome gives it once its content
// overflows that way: as long as the content less the padding box but
// the vertical bar that stands, whatever gutter is empty, a right-to-left
// box starting scrolled by its empty gutters (decision 0198).
// placedPos is where n, an out-of-flow box p placed in its own frame, stands in its
// parent's box on the page: its place in p turned onto the page, less the place of its
// parent there, its ancestors up to p being written already.
func placedPos(n, p *node) geom.Vec2 {
	at := geom.Rect{X: n.absolute.x - p.absolute.x, Y: n.absolute.y - p.absolute.y, W: n.final.size.w,
		H: n.final.size.h}
	if mode := frameOf(p); mode.Vertical() {
		at = turnRect(at, p.final.size, mode)
	}
	pos := geom.Vec2{X: at.X, Y: at.Y}
	for a := n.parent; a != nil && a != p; a = a.parent {
		pos = pos.Sub(a.box.Pos)
	}
	return pos
}

func scrollRange(st *computed.Computed, f placed) (geom.Vec2, geom.Vec2) {
	o := f.overflow.rect
	content := geom.Vec2{X: o.r - o.l, Y: o.b - o.t}
	start := geom.Vec2{X: fmin(o.l, 0), Y: fmin(o.t, 0)}
	if isScrollContainer(st) && flatScrollArea(f, content) {
		return geom.Vec2{}, geom.Vec2{}
	}
	if !st.GutterStable || !scrollContainer(st.Overflow.Height) || st.Overflow.Width == computed.Hidden {
		return content, start
	}
	if st.Mode.Vertical() {
		return verticalScrollRange(st, f, content, start)
	}
	g := gutterEdges(st, point{x: f.scrollbar.w, y: f.scrollbar.h})
	w := f.size.w - f.border.l - f.border.r
	bar := float32(0)
	if h := st.Overflow.Height; h == computed.Scroll ||
		h == computed.OverflowAuto && box.Overflows(content.Y, f.size.h-f.border.t-f.border.b-f.scrollbar.h) {
		bar = st.ScrollbarWidth
	}
	port := w - (f.scrollbar.w - fmin(startGutter(st), f.scrollbar.w))
	over := content.X - (w - bar)
	if over <= 0 {
		return content, start
	}
	lo, hi := float32(0), over
	if st.Dir == computed.RTL {
		shift := g.l + g.r - bar
		lo, hi = -(shift + over), -shift
	}
	return geom.Vec2{X: hi - lo + port, Y: content.Y}, geom.Vec2{X: lo, Y: start.Y}
}

// flatScrollArea reports a scroller's content area that, with its
// padding box, has no width or no height: Chrome counts such an area as
// nothing, the scroll size falling back to the padding box.
func flatScrollArea(f placed, content geom.Vec2) bool {
	portW := f.size.w - f.border.l - f.border.r
	portH := f.size.h - f.border.t - f.border.b

	return fmax(content.X, portW) <= 0 || fmax(content.Y, portH) <= 0
}

// verticalScrollRange is scrollRange for a box of a vertical writing mode:
// along its lines, the content less the padding box but the horizontal
// bar that stands, whatever gutter is empty; a box whose blocks start on
// the right starts scrolled to its end.
func verticalScrollRange(st *computed.Computed, f placed, content, start geom.Vec2) (geom.Vec2, geom.Vec2) {
	w, h := f.size.w-f.border.l-f.border.r, f.size.h-f.border.t-f.border.b
	bars := endBars(st, f.scrollbar)
	port := geom.Vec2{X: w - bars.X, Y: h - bars.Y}
	if content.X > port.X && st.Mode.BlockFromRight() {
		// the overflow, from the right, takes in the vertical bar's room
		over := fmax(content.X-w, 0)
		content.X, start.X = over+port.X, -over
	}
	bar := float32(0)
	if o := st.Overflow.Width; o == computed.Scroll || o == computed.OverflowAuto && box.Overflows(content.X, port.X) {
		bar = st.ScrollbarHeight
	}
	if content.Y > port.Y {
		content.Y = fmax(content.Y-(h-bar), 0) + port.Y
	}
	return content, start
}

// markerGap is how far a bullet stands from its item's content, past its own offset, as
// Chrome's; a picture inside its item stands as far from the content after it.
const markerGap = 7

// rtlMarkerPull is how much nearer its content Chrome draws the bullet or the picture of
// a right-to-left item than the mirror of a left-to-right one's.
const rtlMarkerPull = 3.5

// markerContent is what a list item's ::marker shows, in the style it draws in: its
// text, or a picture of its size (list-style-image's, or its gradient's), or its bullet.
type markerContent struct {
	st       *computed.Computed
	text     string
	picture  geom.Vec2
	source   string
	gradient *computed.Gradient
	bullet   bool
	// ascent is the marker font's, rounded as Chrome places a bullet by it.
	ascent float32
}

// markerOf is what n's ::marker shows: the marker string css worked out, its ::marker's
// content or its counter style's, or the list-style-image in their place, false when it
// shows nothing. The style is the ::marker's where a rule styles it, the item's
// otherwise.
func (t *tree) markerOf(n *node) (markerContent, bool) {
	e := n.box.Node
	if e == nil || !n.st.ListItem || dom.TagOf(e) == dom.Summary || n.st.Display == computed.DisplayNone {
		return markerContent{}, false
	}
	data := dom.Data(e)
	m := markerContent{st: n.st}
	if data.Marker() != nil {
		m.st = data.Marker()
	}
	m.ascent = float32(math.Round(float64(t.fonts.Metrics(m.st.Font).Ascent)))
	if data.HasMarkerText() {
		inWord := false
		m.text = shownText(data.MarkerText(), m.st, nil, &inWord)
	}
	if data.Marker() == nil || data.Marker().Content.Kind == computed.ContentNormal {
		switch {
		case n.st.ListGradient != nil:
			// a picture of no size of its own: Chrome's is half the font's ascent square
			side := float32(math.Floor(float64(m.ascent))) / 2
			m.picture, m.gradient = geom.Vec2{X: side, Y: side}, n.st.ListGradient
			return m, true
		case n.st.ListImage != "" && t.images != nil:
			if s, ok := t.images.ImageSize(n.st.ListImage); ok && s.X > 0 && s.Y > 0 {
				m.picture, m.source = s.Scale(1/n.st.ListScale()), n.st.ListImage
				return m, true
			}
		}
	}
	switch {
	case m.text != "":
		return m, true
	case data.HasMarkerText():
		return m, false
	case m.st.ListStyle == computed.ListDisc || m.st.ListStyle == computed.ListCircle ||
		m.st.ListStyle == computed.ListSquare:
		m.bullet = true
		return m, true
	}
	return m, false
}

// bullet is the side of a bullet's square and how far below the font's top it starts,
// as Chrome sizes it from the ascent.
func (m markerContent) bulletRect() (float32, float32) {
	offset := float32(math.Floor(float64(m.ascent * 2 / 3)))
	return float32(math.Floor(float64((offset + 1) / 2))), float32(math.Floor(float64(3 * (m.ascent - offset) / 2)))
}

// insideWidth is how far the marker inside its item puts the content after it, as
// Chrome's: its text; its picture and markerGap; its bullet, two more points and its
// margins, one point before and the font's size after.
func (m markerContent) insideWidth(fonts box.Fonts) float32 {
	switch {
	case m.picture.X > 0:
		return m.picture.X + markerGap
	case m.bullet:
		side, _ := m.bulletRect()
		return side + 2 - 1 + m.st.Font.Size
	}
	return m.textWidth(fonts)
}

// textWidth is how wide the marker's text is, rounded up to the layout unit as any text
// on a line is (pen).
func (m markerContent) textWidth(fonts box.Fonts) float32 {
	width := fonts.Advance(m.st.Font, m.text) + m.st.Spacing(m.text)

	return snapUp(width, unitsPerPoint(fonts))
}

// place puts the marker's box b in the rectangle r its piece takes on a line, on
// baseline lb below r's top: a bullet or a picture at its start, the right end in a
// right-to-left item, whose marker text is drawn as that direction orders it.
func (m markerContent) place(b *box.Box, r geom.Rect, lb float32) {
	b.Style = m.st
	rtl := m.st.Dir == computed.RTL
	switch {
	case m.picture.X > 0:
		b.Pos, b.Size = geom.Vec2{X: r.X, Y: r.Y + lb - m.picture.Y}, m.picture
		if rtl {
			b.Pos.X = r.X + r.W - m.picture.X
		}
		b.Picture, b.Gradient = m.source, m.gradient
	case m.bullet:
		side, top := m.bulletRect()
		b.Pos, b.Size = geom.Vec2{X: r.X, Y: r.Y + lb - m.ascent + top}, geom.Vec2{X: side, Y: side}
		if rtl {
			b.Pos.X = r.X + r.W - side
		}
	default:
		text := m.text
		if rtl {
			text = visualText(text, 1)
		}
		b.Pos, b.Size = geom.Vec2{X: r.X, Y: r.Y}, geom.Vec2{X: r.W, Y: r.H}
		b.Lines = []box.Fragment{{Text: text, Rect: geom.Rect{W: r.W, H: r.H}, Baseline: lb}}
		return
	}
	// a bullet or a picture takes the pointer over all its piece of the line, as Chrome's
	b.Area = geom.Rect{X: r.X - b.Pos.X, Y: r.Y - b.Pos.Y, W: r.W, H: r.H}
}

// listMarker gives a list item its ::marker box, outside the item beside its first line,
// ending where the item's content starts, a bullet or a picture Chrome's distance before
// it, the picture on the line's baseline. An item with nothing else to show has the line
// its marker makes (outside); one with blocks but no line has none, and one whose marker
// stands inside it has it among its lines.
func (t *tree) listMarker(n *node) {
	if n.box.Kind != box.Element || n.st.ListInside {
		return
	}
	mark, ok := t.markerOf(n)
	if !ok {
		return
	}
	lineRect, baseline, ok := markedLine(n)
	if !ok {
		return
	}
	m := &box.Box{Kind: box.Marker, Node: n.box.Node, Style: mark.st}
	left := n.final.border.l + n.final.padding.l
	rtl := n.st.Dir == computed.RTL
	right := n.final.size.w - n.final.border.r - n.final.padding.r
	if n.inline != nil && n.inline.outside {
		left, right = lineRect.X, lineRect.X+lineRect.W
	}
	switch {
	case mark.picture.X > 0:
		m.Pos = geom.Vec2{X: left - mark.picture.X - markerGap, Y: baseline - mark.picture.Y}
		if rtl {
			m.Pos.X = right + markerGap - rtlMarkerPull
		}
		m.Size, m.Picture, m.Gradient = mark.picture, mark.source, mark.gradient
		m.Area = t.markerArea(mark, m, baseline, 0, mark.picture.X, rtl)
	case mark.bullet:
		side, top := mark.bulletRect()
		offset := float32(math.Floor(float64(mark.ascent * 2 / 3)))
		m.Pos = geom.Vec2{X: left - offset - markerGap, Y: baseline - mark.ascent + top}
		if rtl {
			m.Pos.X = right + offset + markerGap - rtlMarkerPull - side
		}
		m.Size = geom.Vec2{X: side, Y: side}
		m.Area = t.markerArea(mark, m, baseline, -1, side+2, rtl)
	default:
		text := mark.text
		w := mark.textWidth(t.fonts)
		m.Pos = geom.Vec2{X: left - w, Y: lineRect.Y}
		if rtl {
			m.Pos.X, text = right, visualText(text, 1)
		}
		m.Size = geom.Vec2{X: w, Y: lineRect.H}
		m.Lines = []box.Fragment{{Text: text, Rect: geom.Rect{W: w, H: lineRect.H}, Baseline: baseline - m.Pos.Y}}
	}
	n.box.Append(m)
}

// markedLine is the line an outside marker stands beside, in n's box, and its baseline:
// n's first line, or the one its marker makes alone.
func markedLine(n *node) (geom.Rect, float32, bool) {
	if c := n.inline; c != nil && c.outside {
		return c.markerLine, c.markerBaseline, true
	}
	line, at, ok := firstLine(n.box, geom.Vec2{})
	if !ok {
		return geom.Rect{}, 0, false
	}
	r := line.Rect
	r.Y += at.Y
	return r, at.Y + line.Baseline, true
}

// markerArea is what an outside marker box m of a bullet or a picture takes the pointer
// over, in m's space, as Chrome's: w wide from x past the bullet's or the picture's left,
// where a right-to-left item's stands as the mirror of a left-to-right one's, and the
// height of the marker's line on the baseline.
func (t *tree) markerArea(mark markerContent, m *box.Box, baseline, x, w float32, rtl bool) geom.Rect {
	if rtl {
		x += rtlMarkerPull
	}
	h, above := LineHeight(t.fonts.Metrics(mark.st.Font), mark.st, PixelsPerPoint(t.fonts))
	return geom.Rect{X: x, Y: baseline - above - m.Pos.Y, W: w, H: h}
}

// firstLine is the first line fragment under b, with its box's place in b.
func firstLine(b *box.Box, at geom.Vec2) (box.Fragment, geom.Vec2, bool) {
	if b.Kind == box.TextRun && len(b.Lines) > 0 {
		return b.Lines[0], at, true
	}
	for _, c := range b.Children {
		if c.Kind == box.Marker {
			continue
		}
		if f, p, ok := firstLine(c, at.Add(c.Pos)); ok {
			return f, p, true
		}
	}
	return box.Fragment{}, geom.Vec2{}, false
}

// keepLayout places every box without rounding. In a kept layout a node untouched by
// this one, laid and placed as the last one left it, is still: its subtree stands as the
// last placing left it, and the passes after leave it alone.
func (t *tree) keepLayout(n *node) { t.keepIn(n, point{}) }

// stillAt reports whether n, placed at at as laid u, is still in this layout, and
// notes both for the next.
func (t *tree) stillAt(n *node, at point, u placed) bool {
	n.still = t.keep != nil && n.touched != t.gen && !n.fresh && n.at == at && n.as == u
	n.at, n.as = at, u

	return n.still
}

// moved says that columns place n, where they cut it and not where its parent has it: it
// is not still, neither in this layout nor in the first one without them.
func (n *node) moved() {
	n.still = false
	n.at = point{none, none}
}

func (t *tree) keepIn(n *node, cumulative point) {
	u := n.laid()
	at := point{cumulative.x + n.unrounded.location.x, cumulative.y + n.unrounded.location.y}
	if t.stillAt(n, at, u) {
		return
	}
	n.final = u
	n.final.scrollbar = n.barRoom(n.final.scrollbar)
	n.absolute = at
	if n.frag != nil {
		// columns cut it in the last layout: its lines are written where they stand without
		n.frag = nil
		n.performed = t.gen
	}
	if n.columns != nil && n.st.Display != computed.DisplayNone {
		t.keepColumns(n)
		return
	}
	for _, c := range n.kids {
		if !outOfFlow(c.st.Position) || c.st.Display == computed.DisplayNone {
			t.keepIn(c, n.absolute)
		}
	}
	for _, c := range n.hoisted {
		t.keepIn(c, n.absolute)
		t.strayUnder(n, c)
	}
}

// strayUnder marks what lies between n and c, a box n placed anew.
func (t *tree) strayUnder(n, c *node) {
	if c.still {
		return
	}
	for b := c.box.Parent; b != nil && b != n.box; b = b.Parent {
		if p := t.nodeOf(b); p != nil {
			p.strayed = true
		}
	}
}

// isCollapsibleSpace reports a node's text of white space alone, a form feed with it: it makes no
// box between blocks.
func isCollapsibleSpace(s string) bool { return strings.Trim(s, blankChars+"\f") == "" }

// collapsesAway reports a line's text of nothing but the characters white-space collapses.
func collapsesAway(s string) bool { return strings.Trim(s, blankChars) == "" }

// markEscapes sets Escapes on each box a containing block placed from
// above and the boxes between it and that block, the last layout's marks
// cleared first when the tree is kept.
func (t *tree) markEscapes(root *node) {
	var marked, before []*box.Box
	if k := t.keep; k != nil {
		marked, before = k.escapedBefore[:0], k.escaped
	}
	for _, b := range before {
		b.Escapes = false
	}
	var walk func(n *node) bool
	walk = func(n *node) bool {
		if n.still && !n.hoistsBelow {
			return false
		}
		for _, h := range n.hoisted {
			for b := h.box; b != nil && b != n.box; b = b.Parent {
				b.Escapes = true
				if !b.Loose {
					b.Unsettle()
				}
				marked = append(marked, b)
			}
		}
		hoists := len(n.hoisted) > 0
		for _, k := range n.kids {
			if walk(k) {
				hoists = true
			}
		}
		n.hoistsBelow = hoists

		return hoists
	}
	walk(root)
	for _, b := range before {
		if !b.Escapes {
			b.Unsettle()
		}
	}
	if k := t.keep; k != nil {
		clear(before)
		k.escaped, k.escapedBefore = marked, before[:0]
	}
}
