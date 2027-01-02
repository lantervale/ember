package paint

import (
	"math"
	"slices"
	"sync"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/draw"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/control"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/kept"
)

// LiveSet is what a paint drew apart from the rest of its drawing, a tree
// of chunks (decision 0286): the live parts, a focused editable field's
// caret, an indeterminate progress's slide, an open select's list, a
// canvas, a paint ahead's scrollbars, each drawn again in its place each
// frame; and the stacking contexts drawn again whole, those whose shown
// values move and those holding a live part in a picture, each holding
// chunks of its own. Each chunk is a gap of the chunk round it, and the
// top ones of the frame's drawing (Gaps); FillGap draws a top chunk again
// in its gap of a replay.
type LiveSet struct {
	// nodes holds the chunks, the frame's own first, each naming its
	// kids by their index; open are the stacking contexts begun and not
	// ended, the frame first, that a chunk drawn now goes under; leaf is
	// the live part whose gap is open, none when negative.
	nodes []chunk
	open  []int
	leaf  int
	// gapless is set when the surface marks no drawing, so no chunk can
	// be a gap of it, and pictured when a live part was drawn in a
	// picture of the whole page, which no chunk can hold: a frame drawn
	// with either paints again whole while the parts move.
	gapless, pictured bool
	// composed has every stacking context that is not a pseudo one be a
	// chunk kept by reference (Frame.Composed, decision 0286): a change
	// inside one has it drawn again alone.
	composed bool
	// byBox finds the chunk of a stacking context's box, built by Rebuild.
	byBox map[*box.Box]int
	// lists are the open selects' lists a paint left out for DrawLists,
	// listsApart set.
	lists      []livePart
	listsApart bool
	// viewport is the paint's, grown by what it drew ahead, which culls
	// what a gap draws; window is the viewport before it grew, which
	// places an open list.
	viewport, window geom.Rect
	// scale is the paint's, in pixels a point.
	scale float32
	// transformed is set when the paint drew a box under a CSS transform
	// that turns or scales; placed when a replay placed a chunk by
	// reference at all.
	transformed, placed bool
	// slabs hold the chunks' clip chains, copied from the paint's, which
	// the next paint reuses.
	slabs [][]clip
	// free are the slots of nodes let go by a rebuild (rebuilt), each
	// keeping its recording's room, that add fills before it appends: a
	// chunk rebuilt every frame grows neither the tree nor what the GPU
	// holds of it.
	free []int
	used int
	// kidGaps is gapsOf's scratch.
	kidGaps []twod.Gap
	// spared are the recordings the last paint kept, spare where each
	// stands by the box of its context, for add to give back to the same
	// context: what no context takes goes at the next reset.
	spared []twod.Recording
	spare  map[*box.Box]int
	// frame is what the paint took of its Frame, for a stacking context
	// drawn again in its gap.
	frame liveFrame
	// gaps is room for Gaps.
	gaps []twod.Gap
}

// chunk is one range of a paint's drawing drawn again apart from the
// rest: a live part, or a stacking context.
type chunk struct {
	from, to twod.Mark
	// part is what is drawn, where the paint had it, also once it is drawn
	// again in a frame placed since: moved is the shift it was drawn under
	// last (painter.shift), which its recording holds.
	part  livePart
	moved geom.Vec2
	kids  []int
	// parent is the chunk this one is a gap of, the frame's own at 0.
	parent int
	// moving is a stacking context whose shown values move, pictured one
	// holding a live part in a picture: each is drawn again whole each
	// frame, its own chunks with it. placeable is a sticky or fixed box
	// (decision 0286), kept by reference (rec, kept by Keep) and drawn
	// again placed by its move. chunk is set once a context is one of the
	// tree, not a context the paint only watched.
	moving, pictured, placeable, chunk bool
	// short is a chunk with a picture that reaches past the surface, whose texture has only
	// what lay on it (inPicture): moved, it is drawn again.
	short bool
	// translating is a moving context whose shown values move by its
	// transform alone (Frame.Translating): kept by reference and placed by
	// the translation while that is all its transform changes by.
	translating bool
	rec         twod.Recording
	kept        bool
	// unclipped is a kept one whose recording holds none of the clips round it (slideBehind).
	unclipped bool
	// rebuild is set on a chunk owning a change of the frame (Rebuild):
	// FillGap draws it again whole in its gap and keeps the drawing in a
	// chunk in its place.
	rebuild bool
	// outside is what the drawing round a stacking context took of it.
	outside standing
	// across and down are set on a placeable one under a clip of its page bounded that way: as
	// the page scrolls the clip moves with it, and the box does not. scroll is the page's then.
	across, down bool
	scroll       geom.Vec2
}

// standing is what the drawing round a stacking context's box takes of the
// box: whether it starts a context and its z-index, which place it,
// whether it, or what it holds, mixes, filters its backdrop or holds a
// canvas, which makes a box round it a picture, and what its clip property
// cuts it to, a clip made outside the box.
type standing struct {
	context, blends, backdrops, canvas bool
	z                                  int
	cut                                clipCut
}

// clipCut is what a box's clip property cuts it to, from its own corner, and
// the box's transform, which turns the cut with it: zero for no clip.
type clipCut struct {
	set  bool
	rect geom.Rect
	xf   geom.Transform2D
}

func cutOf(b *box.Box) clipCut {
	st := shown(b)
	if !clipCuts(b, st) {
		return clipCut{}
	}

	c := clipCut{set: true, rect: st.Clip.In(b.Size.X, b.Size.Y)}
	if st.Transformed() {
		c.xf = st.TransformAt(geom.Vec2{}, b.Size)
	}

	return c
}

func standingOf(b *box.Box) standing {
	return standing{
		context:   stacks(b, shown(b)) || heldApart(b),
		blends:    b.Blends,
		backdrops: b.Backdrops,
		canvas:    b.Canvas,
		z:         zOf(b),
		cut:       cutOf(b),
	}
}

// liveFrame is what a stacking context drawn again in its gap takes of
// the paint's Frame and walk.
type liveFrame struct {
	keep     *box.Box
	sel      Selection
	inactive bool
	system   Highlight
	canvas   *box.Box
	// moving and translating are the Frame's, for a chunk drawn again in
	// its gap to record what it holds as the paint did.
	moving, translating func(*dom.Node) bool
}

type liveKind uint8

const (
	liveCaret liveKind = iota
	liveSlide
	liveList
	liveCanvas
	// liveStack is a stacking context drawn again whole: one whose shown
	// values move, or one holding live parts in a picture, as the picture
	// must be.
	liveStack
	// liveBars are a scrolling viewport's scrollbars in a paint ahead:
	// drawn again where the thumb moved, over the replays a scroll places.
	liveBars
)

type livePart struct {
	kind liveKind
	e    entry
	xf   geom.Transform2D
	ink  color.Color
	rect geom.Rect
	list popup
	// timed is a canvas drawn each frame (control.Canvas.Live).
	timed bool
	// alpha is the opacity a stacking context is drawn in, pseudo whether
	// it is a float or a positioned box holding only its flow.
	alpha  float32
	pseudo bool
	// local is the transform of a transformed stacking context at its box
	// (TransformAt) when the paint drew it, transformed set.
	local       geom.Transform2D
	transformed bool
}

// ListsApart reports whether the paint left open lists out for
// DrawLists.
func (l *LiveSet) ListsApart() bool { return l.listsApart }

// Any reports whether the paint drew anything apart: a live part, or a
// stacking context drawn again each frame.
func (l *LiveSet) Any() bool { return len(l.nodes) > 0 && len(l.nodes[0].kids) > 0 }

// Kept reports whether every chunk is a gap of the frame's drawing, so a
// replay of the rest draws them again in their place: not when the
// surface marks no drawing, nor when a live part lies in a picture of
// the whole page.
func (l *LiveSet) Kept() bool { return !l.gapless && !l.pictured }

// Apart reports whether the paint drew the stacking context of n as a
// chunk of its own drawn again whole by Fill each frame, moving or
// holding a live part in its picture: what n shows can move while a
// replay of the rest shows. It is not apart once it stands otherwise in the
// drawing round it.
func (l *LiveSet) Apart(n *dom.Node) bool {
	for i := 1; i < len(l.nodes); i++ {
		k := &l.nodes[i]
		if k.chunk && (k.moving || k.pictured) && k.part.kind == liveStack && k.part.e.b.Node == n {
			return k.outside == standingOf(k.part.e.b)
		}
	}
	return false
}

// Timed reports whether a chunk moves with the clock: all but canvases,
// which change only when invalidated, unless they are drawn each frame.
func (l *LiveSet) Timed() bool {
	for i := 1; i < len(l.nodes); i++ {
		k := &l.nodes[i]
		if !k.chunk || k.part.kind == liveStack && !k.moving {
			continue
		}
		if k.part.kind != liveCanvas || k.part.timed {
			return true
		}
	}
	return false
}

// Gaps are where the top chunks lie in the frame's drawing, in drawing
// order: a recording of the frame kept round them replays with each drawn
// again by Fill. None when nothing was drawn apart, or Kept is false.
func (l *LiveSet) Gaps() []twod.Gap {
	l.gaps = l.gaps[:0]
	if !l.Kept() || len(l.nodes) == 0 {
		return nil
	}
	for _, i := range l.nodes[0].kids {
		k := &l.nodes[i]
		l.gaps = append(l.gaps, twod.Gap{From: k.from, To: k.to})
	}
	return l.gaps
}

func (l *LiveSet) reset() {
	l.transformed, l.placed, l.composed = false, false, false
	clear(l.byBox)
	// a kept chunk's recording keeps its room for its box, one paint: a
	// context painted again records in it, under a new version, and
	// allocates nothing; one out of the paint's reach gives it back at the
	// next reset, so a page holds the room of the contexts it draws
	clear(l.spare)
	clear(l.spared)
	l.spared = l.spared[:0]
	for i := range l.nodes {
		k := &l.nodes[i]
		if k.kept && k.part.e.b != nil {
			if l.spare == nil {
				l.spare = map[*box.Box]int{}
			}
			l.spare[k.part.e.b] = len(l.spared)
			l.spared = append(l.spared, k.rec)
		}
		l.nodes[i] = chunk{kids: k.kids[:0]}
	}
	l.nodes, l.free = l.nodes[:0], l.free[:0]
	l.open = append(l.open[:0], 0)
	l.add(chunk{chunk: true})
	l.leaf = -1
	l.gapless, l.pictured, l.used = false, false, 0
	clear(l.lists)
	l.lists, l.listsApart = l.lists[:0], false
	l.frame = liveFrame{}
}

// add puts k in the tree under the innermost open context, in a slot let
// go or appended, with the room its box's recording kept, and gives its
// index.
func (l *LiveSet) add(k chunk) int {
	i := len(l.nodes)
	switch n := len(l.free); {
	case n > 0:
		// a slot a rebuild let go, with its recording
		i = l.free[n-1]
		l.free = l.free[:n-1]
		k.rec = l.nodes[i].rec
	case i < cap(l.nodes):
		l.nodes = l.nodes[:i+1]
	default:
		l.nodes = append(l.nodes, chunk{})
	}
	if b := k.part.e.b; b != nil && len(l.spare) > 0 {
		if at, ok := l.spare[b]; ok {
			k.rec, l.spared[at] = l.spared[at], twod.Recording{}
			delete(l.spare, b)
		}
	}
	if k.kids == nil {
		k.kids = l.nodes[i].kids[:0]
	}
	l.nodes[i] = k
	if i > 0 {
		parent := l.open[len(l.open)-1]
		l.nodes[i].parent = parent
		l.nodes[parent].kids = append(l.nodes[parent].kids, i)
	}

	return i
}

// release lets the slot of node i and of its kids go, each keeping its
// recording's and its kids' room for add to fill.
func (l *LiveSet) release(i int) {
	for _, kid := range l.nodes[i].kids {
		l.release(kid)
	}
	l.nodes[i] = chunk{rec: l.nodes[i].rec, kids: l.nodes[i].kids[:0]}
	l.free = append(l.free, i)
}

// marker is a surface whose drawing can be marked, to be recorded.
type marker interface{ Mark() twod.Mark }

// Live has the paint keep what it draws apart in set, set emptied first.
func Live(set *LiveSet) Option {
	return func(p *painter) {
		set.reset()
		p.live = set
	}
}

// record keeps part as a chunk, drawn now in its place, and reports
// whether to draw it: not an open list a paint keeps its lists apart
// from. A part in a picture is no chunk: the context holding the picture
// is, drawn again whole.
func (p *painter) record(part livePart, _ geom.Rect) bool {
	if p.live == nil {
		return true
	}
	part.xf = p.unshifted(p.s.Transform())
	part.e.clip = p.live.keep(part.e.clip, p.shift)
	part.e.cut = p.live.keep(part.e.cut, p.shift)
	p.live.viewport, p.live.window = p.viewport, p.window
	if part.kind == liveList && p.listsApart {
		p.live.lists = append(p.live.lists, part)
		return false
	}
	if p.pictures > 0 {
		p.live.pictureHolds()
		return true
	}
	p.live.leaf = p.live.add(chunk{from: p.mark(), part: part, moved: p.shift, chunk: true})
	return true
}

// pictureHolds notes a live part drawn in a picture: the innermost open
// context holds it and is drawn again whole each frame; when that is the
// frame itself, the picture is the whole page's and nothing holds it.
func (l *LiveSet) pictureHolds() {
	top := l.open[len(l.open)-1]
	if top == 0 {
		l.pictured = true
		return
	}
	l.nodes[top].pictured = true
}

// mark is where the surface's drawing is now; a surface that marks none
// leaves the set gapless, its chunks no gaps of the frame.
func (p *painter) mark() twod.Mark {
	m, ok := p.s.(marker)
	if !ok {
		p.live.gapless = true
		return twod.Mark{}
	}
	return m.Mark()
}

// endGap ends the gap of the part record last let draw in its place.
func (p *painter) endGap() {
	if p.live == nil || p.live.leaf < 0 {
		return
	}
	p.live.nodes[p.live.leaf].to = p.mark()
	p.live.leaf = -1
}

// stackAt is a stacking context the paint watches, begun and not ended:
// its chunk's index, open while a gap may end at all.
type stackAt struct {
	at   int
	open bool
}

// stackGap begins watching the stacking context e, under xf in alpha,
// for a chunk of its own should its shown values move or a part be
// drawn in a picture inside it: only outside every picture.
func (p *painter) stackGap(e entry, xf geom.Transform2D, alpha float32, pseudo bool) stackAt {
	moving := p.movesApart(e.b, pseudo)
	if p.live == nil || p.probing || p.pictures > 0 {
		return stackAt{}
	}
	// under the state a replay of its chunk begins in: its own clips
	p.use(e.clip)
	part := livePart{kind: liveStack, e: e, xf: p.unshifted(xf), alpha: alpha, pseudo: pseudo}
	if st := shown(e.b); e.b.Transformable() && st.Transformed() {
		part.local, part.transformed = st.TransformAt(e.at, e.b.Size), true
	}
	translating := moving && part.transformed && p.translating != nil && p.translating(e.b.Node)
	at := p.live.add(chunk{
		from:        p.mark(),
		part:        part,
		moved:       p.shift,
		moving:      moving,
		placeable:   placeable(e.b),
		translating: translating,
		outside:     standingOf(e.b),
	})
	p.live.open = append(p.live.open, at)

	return stackAt{at: at, open: true}
}

// movesApart reports whether the stacking context of b is drawn in a
// chunk of its own, again each frame a replay of the rest shows: its
// shown values move (Frame.Moving) and, no pseudo context, it holds all
// it draws.
func (p *painter) movesApart(b *box.Box, pseudo bool) bool {
	return p.live != nil && !p.probing && p.moving != nil && !pseudo && b.Node != nil && p.moving(b.Node)
}

// endStackGap ends the watch of the stacking context begun at: it is a
// chunk when it moves, or a part was drawn in a picture inside it, drawn
// again whole in its gap, or when it is placeable; else its kids become
// those of the context round it and its slot is let go.
func (p *painter) endStackGap(at stackAt) {
	if !at.open {
		return
	}
	l := p.live
	l.open = l.open[:len(l.open)-1]
	k := &l.nodes[at.at]
	k.to = p.mark()
	parent := &l.nodes[l.open[len(l.open)-1]]
	composed := l.composed && !k.part.pseudo && k.part.e.b.Node != nil && inPage(k.part.e.b)
	if !k.moving && !k.pictured && !k.placeable && !composed {
		parent.kids = parent.kids[:len(parent.kids)-1]
		parent.kids = append(parent.kids, k.kids...)
		if k.short {
			parent.short = true
			if len(l.open) == 1 {
				p.drewFixed()
			}
		}
		for _, kid := range k.kids {
			l.nodes[kid].parent = k.parent
		}
		// the kids are the parent's now: the slot keeps the room alone
		k.kids = k.kids[:0]
		l.release(at.at)
		return
	}
	k.chunk = true
	if k.placeable {
		k.across, k.down = boundedClips(k.part.e.clip)
		k.scroll = pageScroll(k.part.e.b)
	}
	k.part.e.clip = l.keep(k.part.e.clip, p.shift)
	k.part.e.cut = l.keep(k.part.e.cut, p.shift)
	l.frame = liveFrame{keep: p.keep, sel: p.sel, inactive: p.inactive, system: p.system, canvas: p.canvas,
		moving: p.moving, translating: p.translating}
	l.viewport, l.window, l.scale = p.viewport, p.window, p.scale
}

// keep is a copy of the clip chain c in l's slabs, each where the paint would have it: one made
// under shift, of a part drawn again, is moved back.
func (l *LiveSet) keep(c *clip, shift geom.Vec2) *clip {
	if c == nil {
		return nil
	}
	parent := l.keep(c.parent, shift)
	i, j := l.used/slab, l.used%slab
	if i == len(l.slabs) {
		l.slabs = append(l.slabs, make([]clip, slab))
	}
	l.used++
	kept := &l.slabs[i][j]
	*kept = *c
	kept.parent = parent
	if kept.placed {
		kept.xf.Origin = kept.xf.Origin.Sub(shift)
		kept.placed = false
	}

	return kept
}

// painters keeps painters between paints, with their scratch room.
//
//nolint:gochecknoglobals // a sync.Pool every paint shares
var painters = sync.Pool{New: func() any { return new(painter) }}

// FillGap draws set's top chunk i again on s, in the gap a recording of the
// frame round set.Gaps() left for it: a live part as Paint with opts drew
// it at the clock's time seconds, under its own clips and transform; a
// stacking context whole, its own chunks with it, or, kept by reference
// on a canvas given PlaceBy, placed by its box's move.
func FillGap(s Surface, set *LiveSet, i int, time float32, opts ...Option) {
	p := pooled[painter](&painters)
	defer p.free(&painters)
	*p = painter{
		s: s, base: s.Transform(),
		scratch: p.scratch[:0], chain: p.chain[:0], popups: p.popups[:0], top: p.top[:0], slabs: p.slabs,
	}
	for _, o := range opts {
		o(p)
	}
	p.time, p.timed = time, true
	p.viewport, p.window = set.viewport, set.window
	f := set.frame
	p.keep, p.sel, p.inactive, p.system, p.canvas = f.keep, f.sel, f.inactive, f.system, f.canvas
	p.moving, p.translating = f.moving, f.translating
	saved := s.Transform()
	p.fillChunk(set, set.nodes[0].kids[i])
	p.use(nil)
	s.SetTransform(saved)
}

// underShift is xf, a transform of the paint, moved by the shift of a part drawn again, and
// unshifted the way back.
func (p *painter) underShift(xf geom.Transform2D) geom.Transform2D {
	xf.Origin = xf.Origin.Add(p.shift)

	return xf
}

func (p *painter) unshifted(xf geom.Transform2D) geom.Transform2D {
	xf.Origin = xf.Origin.Sub(p.shift)

	return xf
}

// drawPart draws part as paint drew it, under its own clips and
// transform.
func (p *painter) drawPart(part livePart) {
	p.s.SetTransform(p.underShift(part.xf))
	switch part.kind {
	case liveCaret:
		p.use(part.e.clip)
		p.drawCaret(part.e, part.ink)
	case liveSlide:
		p.use(part.e.clip)
		p.slide(part.rect, part.ink)
	case liveList:
		p.use(nil)
		p.drawList(part.list, p.place(part.list))
	case liveCanvas:
		p.use(part.e.clip)
		if m, ok := p.machine(part.e.b.Node).(*control.Canvas); ok {
			p.canvasAt(part.e, m, part.rect)
		}
	case liveStack:
		p.use(part.e.clip)
		p.stack(part.e, part.alpha, part.pseudo)
	case liveBars:
		p.use(part.e.clip)
		p.bars(BarsOf(part.e.b, part.e.at), part.alpha)
	}
}

// NeedsFrames reports what the chunks ask of the frames to come: blink,
// a caret that changes at each half second; move, a slide, an open list
// or a stacking context drawn again each frame. A canvas asks nothing:
// one drawn each frame holds a Document, which asks for its own frames,
// and the others change only when invalidated; the scrollbars of a paint
// ahead move only with a scroll, which asks itself.
func (l *LiveSet) NeedsFrames() (bool, bool) {
	blink, move := false, false
	for i := 1; i < len(l.nodes); i++ {
		k := &l.nodes[i]
		if !k.chunk {
			continue
		}
		switch k.part.kind {
		case liveCaret:
			blink = true
		case liveSlide, liveList:
			move = true
		case liveStack:
			if k.moving {
				move = true
			}
		case liveCanvas, liveBars:
		}
	}

	return blink, move
}

// placeable reports whether b is drawn as a chunk of its own to be placed
// by its move (decision 0286): a sticky box, a fixed one or a ::backdrop,
// each moved in the page by a scroll and nothing else. Each starts a
// stacking context, so its drawing is all of it: nothing of it is
// hoisted out.
func placeable(b *box.Box) bool {
	if b.Kind != box.Element || b.Node == nil || b.Style == nil {
		return false
	}
	return b.Style.Position == computed.Sticky || b.Style.Position == computed.FixedPosition || isBackdrop(b)
}

// Keep records each placeable or translating chunk, and every chunk but
// the moving ones of a composed paint, round its kids' gaps, on the
// canvas c the paint drew on, to be drawn again by reference, placed. One
// it cannot keep is drawn again whole.
func (l *LiveSet) Keep(c *twod.Canvas) {
	// what no context took back goes now, not at the next paint: its keys
	// are boxes, which hold the tree they were in
	clear(l.spare)
	clear(l.spared)
	l.spared = l.spared[:0]
	if !l.Kept() {
		return
	}
	for i := 1; i < len(l.nodes); i++ {
		l.keepChunk(c, i)
	}
}

// keepChunk records chunk i on c, where it is one to draw again by reference.
func (l *LiveSet) keepChunk(c *twod.Canvas, i int) {
	k := &l.nodes[i]
	placed := k.placeable && !k.moving || k.translating || l.composed && !k.moving && k.part.kind == liveStack
	keep := k.chunk && !k.pictured && placed
	k.kept = keep && c.KeepBetween(k.from, k.to, l.gapsOf(k), &k.rec)
}

// keepHeld records the chunks in chunk i, which a drawing of i alone made anew.
func (l *LiveSet) keepHeld(c *twod.Canvas, i int) {
	for _, kid := range l.nodes[i].kids {
		l.keepChunk(c, kid)
		l.keepHeld(c, kid)
	}
}

// pageScroll is how far the page b is in is scrolled.
func pageScroll(b *box.Box) geom.Vec2 {
	for b.Parent != nil {
		b = b.Parent
	}

	return b.Scroll
}

// boundedClips reports whether a clip of the chain c but the viewport's is bounded across,
// and whether one is down.
func boundedClips(c *clip) (bool, bool) {
	across, down := false, false
	for ; c != nil; c = c.parent {
		if c.by != nil && c.by.Kind == box.Viewport {
			continue
		}
		across = across || c.rect.W < unbounded
		down = down || c.rect.H < unbounded
	}

	return across, down
}

// gapsOf is where k's kids lie in its drawing, in a scratch slice read
// before the next call.
func (l *LiveSet) gapsOf(k *chunk) []twod.Gap {
	l.kidGaps = l.kidGaps[:0]
	for _, i := range k.kids {
		kid := &l.nodes[i]
		l.kidGaps = append(l.kidGaps, twod.Gap{From: kid.from, To: kid.to})
	}
	return l.kidGaps
}

// PlacesAll reports whether each of boxes is a chunk kept by reference,
// which a replay draws again placed by its move: a frame in which only
// they and the viewport's scroll moved places everything, painting
// nothing. Not one that a clip scrolling away over it may cut otherwise.
func (l *LiveSet) PlacesAll(boxes []*box.Box) bool {
	for _, b := range boxes {
		if !l.places(b) {
			return false
		}
	}
	return true
}

func (l *LiveSet) places(b *box.Box) bool {
	for i := 1; i < len(l.nodes); i++ {
		k := &l.nodes[i]
		if k.kept && k.part.e.b == b {
			by := pageScroll(b).Sub(k.scroll)

			across, down := k.across && by.X != 0, k.down && by.Y != 0

			return !across && !down || l.cutAlike(k, across, down)
		}
	}
	return false
}

// Placed has FillGap draw a chunk kept by reference by reference, placed
// by its box's move since the paint; without it, or PlacedIn, a kept
// chunk is drawn again whole.
func Placed() Option {
	return func(p *painter) { p.placing, p.placedClipped = true, false }
}

// PlacedIn is Placed with the chunk cut to clip, the viewport in the
// canvas's pixels: for a frame painted a screen ahead of it.
func PlacedIn(clip geom.Rect) Option {
	return func(p *painter) { p.placing, p.placedIn, p.placedClipped = true, clip, true }
}

// At is where paint draws b's border box's top-left, in the root's
// space: its position under its ancestors, each scrolled as ScrollOf
// says at scale pixels a point and drawn where drawnAt says, b too.
func At(b *box.Box, scale float32) geom.Vec2 {
	at := b.Pos
	if up := b.Parent; up != nil {
		at = At(up, scale).Sub(ScrollOf(up, scale)).Add(at)
	}

	return drawnAt(b, at, scale)
}

// fillChunk draws chunk k again where its box is now: in a placed frame,
// moved from where the frame was built by its box's move since (the
// page's scroll, a sticky box's hold). One kept by reference is replayed
// placed by that move, when the surface is a canvas placing it; else the
// chunk is drawn again whole under it.
func (p *painter) fillChunk(set *LiveSet, k int) {
	node := &set.nodes[k]
	if node.rebuild {
		p.rebuilt(set, k)
		return
	}
	move := p.placedMove(node.part)
	c, ok := p.s.(*twod.Canvas)
	if by, placed := p.translated(node); node.kept && ok && p.placing && placed {
		if p.placeKept(set, k, c, move, by) {
			return
		}
		move = move.Add(by)
	}
	p.drawMoved(node.part, move)
}

// placeKept draws chunk k, kept by reference, where its box is now, moved by move with the page and by
// by by its transform: placed, or drawn again and kept where that would show it wrong. It reports
// whether it did.
func (p *painter) placeKept(set *LiveSet, k int, c *twod.Canvas, move, by geom.Vec2) bool {
	node := &set.nodes[k]
	if behind := by != (geom.Vec2{}) && !p.uncut(node, by); behind || node.unclipped {
		if !p.slideBehind(set, k, c, move, by) {
			p.rebuilt(set, k)
		}
		return true
	}

	since := move.Add(by).Sub(node.moved)
	cut := node.short && since != (geom.Vec2{}) || p.pastAhead(since)
	rides := p.sliding && !node.part.transformed
	between := !rides && straight(node.part.xf) && !p.onPixels(move.Sub(node.moved))
	if cut || between {
		p.rebuilt(set, k)
		return true
	}

	if !wholePixels(by) {
		kept.Between()
	}
	placing := twod.Placing{Offset: since, Clip: p.placedIn, Clipped: p.placedClipped}

	return p.replayPlaced(set, k, c, node.part.e.clip, placing)
}

// replayPlaced replays what was kept of chunk k under placing, its kids drawn in their gaps under round,
// the clips round it, and reports whether it could.
func (p *painter) replayPlaced(set *LiveSet, k int, c *twod.Canvas, round *clip, placing twod.Placing) bool {
	node := &set.nodes[k]
	set.placed = true
	under := func() {
		p.shift = node.moved
		p.use(nil)
		c.SetTransform(p.underShift(node.part.xf))
		p.use(round)
	}

	under()
	replayed := c.ReplayAroundAt(&node.rec, placing, func(gap int) {
		p.fillChunk(set, node.kids[gap])
		under()
	})
	p.shift = geom.Vec2{}

	return replayed
}

// drawMoved draws part again where its box is now, which move takes it to on the surface.
func (p *painter) drawMoved(part livePart, move geom.Vec2) {
	part, move = p.fromItsPixel(part, move)

	p.use(nil)
	p.shift = move
	p.drawPart(part)
	p.use(nil)
	p.shift = geom.Vec2{}
}

// fromItsPixel is part and move with the part of a pixel its box moved by taken out of the one and
// given to the other: what stands in the box is put on pixels from where the box is now (drawnAt),
// not from where it was painted first.
func (p *painter) fromItsPixel(part livePart, move geom.Vec2) (livePart, geom.Vec2) {
	if !p.placing || p.scale <= 0 || part.kind != liveStack {
		return part, move
	}

	moved := At(part.e.b, p.scale).Sub(part.e.at)
	rest := moved.Sub(geom.V2(p.wholeOf(moved.X), p.wholeOf(moved.Y)))
	part.e.at = part.e.at.Add(rest)

	return part, move.Sub(part.xf.BasisXform(rest))
}

// wholeOf is the whole pixels in v, how far a box moved. A half of one is none: a box is put on a
// pixel by as much, and the clips round it, which the shift moves too, stay where they are.
func (p *painter) wholeOf(v float32) float32 {
	pixels := math.Abs(float64(v * p.scale))
	whole := math.Ceil(pixels - 0.5 - pixelNoise)

	return float32(math.Copysign(max(whole, 0), float64(v))) / p.scale
}

// pastAhead reports whether a chunk that moved by so much since it was drawn may show what it has
// not: it was drawn as far past the window as a paint is, from where the page stood then. The page
// itself is never placed further than that from its paint, but a chunk is drawn again wherever the
// page stands, and may be placed as far the other way.
func (p *painter) pastAhead(moved geom.Vec2) bool {
	ahead := draw.Bounds(p.base, geom.Rect{W: p.window.X - p.viewport.X, H: p.window.Y - p.viewport.Y})
	if ahead.W <= 0 && ahead.H <= 0 {
		return false
	}

	return max(moved.X, -moved.X) > ahead.W || max(moved.Y, -moved.Y) > ahead.H
}

// placedMove is how far part's box moved on the surface since the paint,
// when the frame is placed: the page's scroll, a sticky box's hold. The
// move shifts the part's transform origin and places its recording, both
// in the surface's space: where the box stands now under the transform
// it is drawn under now, less where it stood under the paint's. An open
// list has no box: it is placed by its own place().
func (p *painter) placedMove(part livePart) geom.Vec2 {
	if !p.placing || part.e.b == nil {
		return geom.Vec2{}
	}
	at := At(part.e.b, p.scale)
	was := part.xf.Xform(part.e.at)
	now := p.outerNow(part).Xform(at)

	return now.Sub(was)
}

// outerNow is the transform part is drawn under now, for a context without its box's own:
// the base, then that of each transformed box round it where the box stands now, as page
// and context have them. Where none of them moved it is part.xf to the bit, so a clip met
// in that one is known for one (view). What an element draws inside itself, an iframe's
// page, a caret, is under the element's own transform too.
func (p *painter) outerNow(part livePart) geom.Transform2D {
	if part.kind == liveStack {
		return p.roundNow(part.e.b)
	}

	return p.insideNow(part.e.b)
}

// roundNow is the transform b is drawn under now, its own left out: the base for one of the
// top layer and a ::backdrop, which page draws free of their ancestors' transforms.
func (p *painter) roundNow(b *box.Box) geom.Transform2D {
	if b.Parent == nil || isBackdrop(b) || p.topLayer(b) {
		return p.base
	}

	return p.insideNow(b.Parent)
}

// insideNow is the transform what b holds is drawn under now.
func (p *painter) insideNow(b *box.Box) geom.Transform2D {
	round := p.roundNow(b)
	st := shown(b)
	if !b.Transformable() || !st.Transformed() {
		return round
	}

	return round.Mul(st.TransformAt(At(b, p.scale), b.Size))
}

// Placed reports whether the last replay placed a chunk by reference: a
// translation added to float positions, which a check holds within a
// tolerance.
func (l *LiveSet) Placed() bool { return l.placed }

func wholePixels(by geom.Vec2) bool { return by == geom.V2(float32(int(by.X)), float32(int(by.Y))) }

// pixelNoise is how far from a whole pixel a move by whole ones may come out, computed in floats.
const pixelNoise = 1.0 / 256

// onPixels reports whether by, how far a box moved with the scroll, is of whole pixels of the
// screen. A sticky box in a smaller or larger one is held back by parts of them, and its text,
// which stands on steps of a pixel, is not moved by as much.
func (p *painter) onPixels(by geom.Vec2) bool {
	if p.scale <= 0 {
		return true
	}

	pixels := p.screenPixels()
	off := func(v float32) float64 {
		moved := float64(v * pixels)

		return math.Abs(moved - math.Round(moved))
	}

	return off(by.X) <= pixelNoise && off(by.Y) <= pixelNoise
}

// uncut reports whether all that k's box draws lies in the window and in every clip round
// it, where it was drawn and moved from there by by. The recording holds those clips, which
// would move with it: a track that slides behind the edges of its box would take them along.
func (p *painter) uncut(k *chunk, by geom.Vec2) bool {
	b := k.part.e.b
	loose := func(c *box.Box) bool { return c.Loose }
	if slices.ContainsFunc(b.Children, loose) {
		// its own ink says nothing of what stands otherwise in it
		return false
	}
	if rootClipped(b) {
		return false
	}

	under := k.part.xf.Mul(k.part.local)
	ink := geom.Rect{X: k.part.e.at.X + b.Ink.X, Y: k.part.e.at.Y + b.Ink.Y, W: b.Ink.W, H: b.Ink.H}
	inside := func(ink, r geom.Rect) bool {
		drawn := draw.Bounds(under, ink)
		moved := geom.Rect{X: drawn.X + by.X, Y: drawn.Y + by.Y, W: drawn.W, H: drawn.H}

		return within(drawn, r) && within(moved, r)
	}

	if !straight(p.base) || !inside(ink, draw.Bounds(p.base, p.viewport)) {
		return false
	}
	for c := k.part.e.clip; c != nil; c = c.parent {
		if c.shape != nil || c.radii != (radii{}) || !straight(c.xf) {
			return false
		}
		if !inside(grow(ink, inkSlack), draw.Bounds(c.xf, c.rect)) {
			return false
		}
	}

	return true
}

// rootClipped reports whether b is in the page of an iframe that something round it cuts: what does is
// not known here.
func rootClipped(b *box.Box) bool { return dom.Data(rootOf(b)).Clipped() }

// straight reports whether a rectangle is one under xf too, its sides along the axes: its
// bounds hold no more than itself.
func straight(xf geom.Transform2D) bool { return xf.X.Y == 0 && xf.Y.X == 0 }

// translated is how far, in the surface's pixels, the transform of k's
// box moved its drawing since the paint, and whether that is all it
// changed by: a translating chunk is placed by it; one whose transform
// turned or scaled since is drawn again whole. The translation is in the
// box's own space, under its ancestors' transforms and the zoom (part.xf),
// which take it to the surface. An untransformed chunk moved nothing.
func (p *painter) translated(k *chunk) (geom.Vec2, bool) {
	part := &k.part
	if !part.transformed {
		return geom.Vec2{}, true
	}
	now := shown(part.e.b).TransformAt(part.e.at, part.e.b.Size)
	if now.X != part.local.X || now.Y != part.local.Y {
		return geom.Vec2{}, false
	}

	return part.xf.BasisXform(now.Origin.Sub(part.local.Origin)), true
}

// Chunks calls f with the box of each stacking context the tree holds
// as a chunk of its own, the frame's root left out: what a change inside
// one can be drawn again by alone.
func (l *LiveSet) Chunks(f func(b *box.Box, moving bool)) {
	for i := 1; i < len(l.nodes); i++ {
		k := &l.nodes[i]
		if !k.chunk || k.part.kind != liveStack || k.part.e.b == nil {
			continue
		}
		f(k.part.e.b, k.moving)
	}
}

// StartsContext reports whether b, as shown, starts a stacking context: a
// part a paint draws apart, that a change inside can have drawn again
// alone.
func StartsContext(b *box.Box) bool {
	return b.Kind == box.Element && b.Style != nil && stacks(b, shown(b))
}

// Composed has every stacking context of the paint that is not a pseudo
// one be a chunk kept by reference, as Frame.Composed does.
func Composed() Option {
	return func(p *painter) {
		if p.live != nil {
			p.live.composed = true
		}
	}
}

// Rebuild marks the chunks owning the boxes changed this frame, each the
// nearest stacking context of the tree round its box, for FillGap to draw
// again whole in their gaps, and reports whether every box has one: a box
// of the page itself, outside every chunk, has not, and the frame paints
// whole. So it does when a chunk's box stands otherwise in the drawing round
// it, which only a whole paint draws again. The tree's ink must stand.
func (l *LiveSet) Rebuild(boxes []*box.Box) bool {
	l.index()
	for i := range l.nodes {
		l.nodes[i].rebuild = false
	}
	for _, b := range boxes {
		owner, ok := l.owner(b)
		if !ok {
			return false
		}
		k := &l.nodes[owner]
		stands := standingOf(k.part.e.b)
		if k.outside != stands {
			return false
		}
		if stands.blends || stands.backdrops {
			return false // it holds a reader, which the change may bring into view (readers)
		}
		k.rebuild = true
	}
	return true
}

// index maps each chunk that is a stacking context to its box.
func (l *LiveSet) index() {
	if l.byBox == nil {
		l.byBox = map[*box.Box]int{}
	}
	clear(l.byBox)
	for i := 1; i < len(l.nodes); i++ {
		k := &l.nodes[i]
		if k.chunk && k.part.kind == liveStack && k.part.e.b != nil {
			l.byBox[k.part.e.b] = i
		}
	}
}

// owner is the chunk of the nearest stacking context round b, b's own
// included.
func (l *LiveSet) owner(b *box.Box) (int, bool) {
	for ; b != nil; b = b.Parent {
		if i, ok := l.byBox[b]; ok {
			return i, true
		}
	}
	return 0, false
}

// rebuilt draws the chunk k again whole in its gap, moved by its box's
// move since the paint, and keeps the drawing as a chunk in k's place of
// the tree, its kids recorded afresh under it, so the frames after draw it
// by reference again. The slots of k and its old kids are let go first,
// so the fresh chunk takes k's slot and its recording's room, which the
// GPU keys its buffers by, and its kids the old kids': a chunk rebuilt
// every frame grows nothing. It gives the slot of the fresh chunk.
func (p *painter) rebuilt(set *LiveSet, k int) int {
	node := &set.nodes[k]
	part := node.part
	parent := node.parent
	slot := slices.Index(set.nodes[parent].kids, k)
	move := p.placedMove(part)
	set.nodes[parent].kids = slices.Delete(set.nodes[parent].kids, slot, slot+1)
	set.release(k)
	live, open := p.live, set.open
	p.live, set.open, set.leaf = set, append(set.open[:0], parent), -1

	p.drawMoved(part, move)

	p.live, set.open = live, open
	kids := set.nodes[parent].kids
	fresh := kids[len(kids)-1]
	set.nodes[parent].kids = slices.Insert(kids[:len(kids)-1], slot, fresh)
	f := &set.nodes[fresh]
	c, ok := p.s.(*twod.Canvas)
	f.kept = ok && f.chunk && (!f.moving || f.translating) && c.KeepBetween(f.from, f.to, set.gapsOf(f), &f.rec)
	clear(set.byBox)

	return fresh
}

// inPage reports whether b lies in the page: under its root element, which
// is the page itself and no chunk of it.
func inPage(b *box.Box) bool { return b.Parent != nil && b.Parent.Kind != box.Viewport }

// HasLists reports whether the paint drew an open select's list, in a
// chunk or left out for DrawLists: a frame that holds one paints whole,
// as a chunk drawn again in its gap would draw the list in its place.
func (l *LiveSet) HasLists() bool {
	if len(l.lists) > 0 {
		return true
	}
	for i := 1; i < len(l.nodes); i++ {
		if l.nodes[i].chunk && l.nodes[i].part.kind == liveList {
			return true
		}
	}
	return false
}
