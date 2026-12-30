// Package paint draws a laid-out box tree onto a twod canvas, as CSS
// paints: stacking contexts by z-index, backgrounds, borders, shadows,
// text, outlines, opacity and 2D transforms, clipped where overflow says,
// with the old ember/ui's scrollbars on scroll containers.
//
// One simplification holds for now: opacity multiplies the alpha of
// everything under it rather than compositing the subtree as one picture.
// The README lists what else is approximate.
package paint

import (
	"image"
	"math"
	"slices"
	"sort"
	"sync"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/cull"
	"github.com/lantervale/ember/ui/internal/fx"
)

// Surface is what paint draws on; *twod.Canvas is one.
type Surface interface {
	Rect(r geom.Rect, c color.Color)
	RoundRect(r geom.Rect, radius float32, c color.Color)
	RoundRectCorners(r geom.Rect, radii [4]float32, c color.Color)
	BorderCorners(r geom.Rect, radii [4]float32, thickness float32, c color.Color)
	Border(r geom.Rect, radius, thickness float32, c color.Color)
	Glow(r geom.Rect, radius, spread float32, c color.Color)
	Line(a, b geom.Vec2, width float32, c color.Color)
	Circle(center geom.Vec2, radius float32, c color.Color)
	Triangles(points []geom.Vec2, indices []int, c color.Color)
	TrianglesColored(points []geom.Vec2, colors []color.Color, indices []int)
	Text(at geom.Vec2, text string, opts ...twod.TextOption) geom.Vec2
	Image(r geom.Rect, tex *twod.Texture, uv geom.Rect, tint color.Color)
	SmoothImage(r geom.Rect, tex *twod.Texture, uv geom.Rect, tint color.Color)
	GradientRamp(
		r geom.Rect, uv [4]float32, ramp *twod.Texture, kind int, shape geom.Vec3, width float32, tint color.Color)
	NinePatch(r geom.Rect, tex *twod.Texture, left, top, right, bottom float32, tint color.Color)
	PushClip(r geom.Rect)
	PushClipRounded(r geom.Rect, radii [4]float32)
	PushClipMask(r geom.Rect, mask *twod.Texture)
	PopClip()
	Transform() geom.Transform2D
	SetTransform(t geom.Transform2D)
}

// Option sets what paint knows of the game's fonts and images.
type Option func(p *painter)

// Timed has the painter call timed as it paints each stacking context of an element, and
// the func it gives, when not nil, once the context is painted: for a profiler timing them.
func Timed(timed func(e *dom.Node) func()) Option { return func(p *painter) { p.profile = timed } }

// Faces picks the twod face a font draws with; twod.Regular() without it.
func Faces(face func(f computed.Font) *twod.Face) Option { return func(p *painter) { p.face = face } }

// Fonts gives the metrics and advances layout used, for what paint lays
// out itself: an open select's rows. Text sits on layout's baselines.
func Fonts(f box.Fonts) Option { return func(p *painter) { p.fonts = f } }

// Controls finds the live control behind a node (a *control.Checkbox,
// *control.Range, *control.Text…), for the marks that show its state;
// without one, a control is drawn from its attributes and state.
func Controls(find func(n *dom.Node) any) Option { return func(p *painter) { p.control = find } }

// Time is the time in seconds, unscaled, that blinks the caret and slides
// an indeterminate progress; without it the caret stays lit and the
// progress shows its empty bar.
func Time(seconds float32) Option {
	return func(p *painter) { p.time, p.timed = seconds, true }
}

// Viewport is the canvas the document is drawn on: the window, or the
// area of the element hosting it. The root's background covers it.
func Viewport(r geom.Rect) Option { return func(p *painter) { p.viewport, p.hosted = r, true } }

// Scale is how many device pixels make a point: the edges of boxes,
// their borders, shadows and outlines are snapped to them, as Chrome
// snaps them, so a box at a fractional place shows no half-lit seam.
// Text is never snapped. Without it nothing is.
func Scale(pixelsPerPoint float32) Option { return func(p *painter) { p.scale = pixelsPerPoint } }

// Lists keeps an open select's list inside within, in the root's space,
// rather than the viewport: a Document in an iframe has its list shown
// whole over the page round it, in the window (decision 0166). Apart,
// the paint leaves the list out, for DrawLists to draw over that page.
func Lists(within geom.Rect, apart bool) Option {
	return func(p *painter) { p.lists, p.listsIn, p.listsApart = true, within, apart }
}

// Frame is what changes from one paint to the next: the clock, the live
// set and whether its parts are kept apart, and the box to Keep. A host
// keeps one and passes Each(&frame) once, so a frame's paint makes no
// options.
type Frame struct {
	Time float32
	Live *LiveSet
	Keep *box.Box
	// Selection is the text selected outside the fields, nil for none.
	Selection Selection
	// Inactive is the window not being the active one: a selection no
	// ::selection colours is drawn in the inactive colours, as Chrome's.
	Inactive bool
	// Highlight is the system's selection colours, which a selection no
	// ::selection colours is drawn in.
	Highlight Highlight
	// Lists, when set, is where an open select's list is kept, and
	// ListsApart whether it is left out, as the Lists option says.
	Lists      *geom.Rect
	ListsApart bool
	// Moving reports an element whose shown values move with the clock,
	// as an animation of its opacity or its transform: its stacking
	// context is drawn in a gap of its own, again each frame.
	Moving func(*dom.Node) bool
	// Translating reports an element whose shown values move by its
	// transform alone: its stacking context is kept by reference and placed
	// by the translation when that is all its transform changes by.
	Translating func(*dom.Node) bool
	// Composed has every stacking context that is not a pseudo one be a
	// chunk kept by reference (decision 0286): a Document's drawing is a
	// composition of them, and a change inside one has it drawn again
	// alone (LiveSet.Rebuild).
	Composed bool
	// Ahead is how far past the viewport, on each side, the paint draws what
	// a scroll would bring into view: the viewport's clip and the culling
	// grow by it, and the viewport's scrollbars are a live part, drawn
	// apart over the replays a scroll places (decision 0286).
	Ahead geom.Vec2
	// Fixed is the paint's answer: it drew a background fixed to the viewport
	// (background-attachment: fixed, under no transform), which placing the
	// frame by a scroll would move: such a frame is not one to place.
	Fixed bool
}

// Highlight is the colours a system selects text in, as
// platform.Highlight has them: a colour of no alpha is one it does not
// say, Chrome's on macOS in its place.
type Highlight struct {
	Background, Inactive, Text color.Color
}

// Selection is the text a Document has selected, as paint draws it.
type Selection interface {
	// Parts are the rectangles of a text run the selection covers, in the
	// run's space as its fragments' are, or of a br the mark of the line
	// it holds alone, in its box's space.
	Parts(run *box.Box) []Selected
	// Holds reports an element wholly inside the selection: a picture
	// there is tinted.
	Holds(n *dom.Node) bool
}

// Selected is the part of a text run's fragment Line a selection covers:
// Line is -1 for the mark of an empty line, which no fragment holds.
type Selected struct {
	Line int
	Rect geom.Rect
}

// TransformOf is the transform b's own style turns it and what it holds
// by, in the root's space, false when it has none.
func TransformOf(b *box.Box) (geom.Transform2D, bool) {
	st := shown(b)
	if !b.Transformable() || st == nil || !st.Transformed() {
		return geom.Transform2D{}, false
	}
	r := b.Rect()
	return st.TransformAt(geom.V2(r.X, r.Y), b.Size), true
}

// TransformOver is TransformOf for r, a rectangle b holds, or b itself, in
// the root's space: of a box columns cut, about the part r lies in, as
// Chrome turns each part on itself.
func TransformOver(b *box.Box, r geom.Rect) (geom.Transform2D, bool) {
	whole, ok := TransformOf(b)
	if !ok || !b.Broken {
		return whole, ok
	}

	at := b.Rect()
	for _, f := range b.Fragments {
		f.X += at.X
		f.Y += at.Y
		if f.Contains(r.Center()) {
			return shown(b).TransformAt(geom.V2(f.X, f.Y), geom.V2(f.W, f.H)), true
		}
	}

	return whole, true
}

// Each has every paint take f as it stands when the paint starts, as
// Time, Live and Keep would.
func Each(f *Frame) Option {
	return func(p *painter) {
		p.time, p.timed, p.keep, p.sel, p.inactive, p.system = f.Time, true, f.Keep, f.Selection, f.Inactive,
			f.Highlight
		if f.Live != nil {
			f.Live.reset()
			f.Live.composed = f.Composed
			p.live = f.Live
		}
		if f.Lists != nil {
			p.lists, p.listsIn, p.listsApart = true, *f.Lists, f.ListsApart
		}
		p.moving, p.translating = f.Moving, f.Translating
		p.ahead = f.Ahead
		f.Fixed = false
		p.frame = f
	}
}

// Keep names a box paint always reaches, though rows around it are out
// of view: the focused one, whose outline may reach into view.
func Keep(b *box.Box) Option { return func(p *painter) { p.keep = b } }

// Images finds background and border images by name; without it they
// are skipped. A texture a game gives here filters as CSS's only when made
// twod.Encoded() (decision 0056), as the Document's own are.
func Images(image func(name string) *twod.Texture) Option {
	return func(p *painter) { p.image = image }
}

// Orientations gives the EXIF orientation each picture Images finds was
// turned upright by, so that an image-orientation of none shows it as
// stored; without it every picture is shown as Images gives it.
func Orientations(orientation func(name string) int) Option {
	return func(p *painter) { p.orientation = orientation }
}

// Vector is a picture drawn from shapes, with no pixels of its own: what
// it asks to be sized by, and its texture drawn at a size.
type Vector interface {
	Intrinsic() box.Intrinsic
	// Texture is the picture drawn w×h device pixels large, scale of
	// them to a point. It may be one of another size, to stretch over
	// the same box, while the picture is being drawn or its size is
	// changing, and nil when there is none yet.
	Texture(w, h int, scale float32) *twod.Texture
	// TileSize is the size to show it at in tiles, for w×h device pixels:
	// that, or another to stretch while the size is changing. ok is false
	// for a picture that has none, and is drawn whole.
	TileSize(w, h int, scale float32) (tw, th int, ts float32, ok bool)
	// Tile is part of it drawn at a size of TileSize's, nil while there is
	// none yet. Its pixels are drawn only once it is in the window.
	Tile(w, h int, scale float32, part image.Rectangle) *twod.Texture
}

// Filters finds the filter element an element's filter: url(#id) names,
// read for an element of size points, nil for none: one in an svg element
// of the Document.
func Filters(graph func(id string, size geom.Vec2) *fx.Graph) Option {
	return func(p *painter) { p.graph = graph }
}

// Vectors finds by name the pictures Images has no texture for because
// they are drawn from shapes, nil for any other: each is drawn at the
// size it is shown at, in device pixels.
func Vectors(vector func(name string) Vector) Option {
	return func(p *painter) { p.vector = vector }
}

type painter struct {
	s Surface
	// label names the element whose pictures are drawn now, "" for none
	// (picturename.go).
	label string
	// profile is Timed's, nil without it.
	profile func(e *dom.Node) func()
	keep    *box.Box
	face    func(computed.Font) *twod.Face
	fonts   box.Fonts
	image   func(string) *twod.Texture
	// orientation is Orientations', nil without it.
	orientation func(string) int
	// shown is Shown's, nil without it.
	shown   func(string, geom.Vec2)
	vector  func(string) Vector
	graph   func(id string, size geom.Vec2) *fx.Graph
	control func(*dom.Node) any
	sel     Selection
	// around is the text round the fragment drawn, which its words are
	// shaped between (box.Fragment's Before and After), and amid the text
	// beside it they are shaped as one with (its Lead and Trail).
	around, amid [2]string
	// inactive and system are Frame's Inactive and Highlight.
	inactive bool
	system   Highlight
	time     float32
	timed    bool
	scale    float32
	// popups are the open selects met, drawn over everything at the end.
	popups []popup
	// lists is set when the open selects' lists are kept in listsIn,
	// left out of the paint when listsApart.
	lists, listsApart bool
	listsIn           geom.Rect
	// top is the top layer: the modal dialogs met, painted over the page
	// in the order they were shown modal.
	top []entry
	// viewport is the canvas: the Viewport option's, or the root's border
	// box. The root's background covers it, a modal dialog's backdrop too,
	// and an open select's list stays in it. canvas is the box whose
	// background it took.
	viewport geom.Rect
	hosted   bool
	// ahead is how far past the viewport the paint draws, and window the
	// viewport before it grew by ahead: where an open list is kept.
	ahead  geom.Vec2
	window geom.Rect
	canvas *box.Box
	// frame is the Frame Each gave, told what the paint drew (Fixed).
	frame *Frame
	// found is the last element box a hit test's walk met holding point,
	// and probe its surface.
	found *box.Box
	// foundAt is the point asked for in the border box found, from its corner.
	foundAt geom.Vec2
	probe   *probe
	// every has a hit test keep in all each box it met holding point, in paint order.
	every bool
	all   []*box.Box
	// slabs hold the walk's clips, reused paint after paint; used of them
	// are taken.
	slabs [][]clip
	used  int
	// clip is the clip chain pushed on the surface now, held of them,
	// those of floor's chain left out: the clips a filtered element's
	// picture is shown in, not drawn in.
	clip  *clip
	held  int
	floor *clip
	// barOrder orders the scrollbars of the stacking context painted now.
	barOrder *barOrder
	// pictures is how many pictures paint has begun and not ended, paged
	// whether one of them is the whole page's.
	pictures int
	paged    bool
	// spread is how far the filters of the elements painted round what
	// is painted now draw it past where it is: so much more of it shows.
	spread float32
	// scratch holds pieces' parts.
	scratch []piece
	// standings are the styles of glyphs standing in vertical lines, by their own.
	standings map[*computed.Computed]*computed.Computed
	// base is the surface's transform as painting starts: the root's
	// space, where the viewport culls.
	base geom.Transform2D
	// whole walks every box, and reached counts those the walk came to
	// under the root.
	whole   bool
	reached int
	// probing is a scan's walk, which tells hit only of the boxes whose
	// ink holds point, in the root's space, and of none when pointless.
	probing, pointless bool
	point              geom.Vec2
	// live, if set, keeps the chunks drawn apart from the rest.
	live *LiveSet
	// moving is Frame.Moving; placing is Placed or PlacedIn, placedClipped
	// and placedIn the latter's clip. shift is how far, in the surface's
	// pixels, the part drawn again in a placed frame and the clips of the
	// boxes scrolled with it are moved from where the frame was built.
	moving        func(*dom.Node) bool
	translating   func(*dom.Node) bool
	placing       bool
	placedClipped bool
	placedIn      geom.Rect
	shift         geom.Vec2
	// chain is use's room for a clip chain.
	chain []*clip
	// glyphsOnly draws text as the shape of its glyphs and decorations,
	// opaque white: the picture background-clip: text shows through.
	glyphsOnly bool
	// lineDecorated is set while the parts of a vertical line are drawn,
	// whose text decorations are drawn along the whole line instead.
	lineDecorated bool
	// lineSelecting is set while the parts of a vertical line are drawn, whose
	// selection's background is drawn along the whole line: lineParts is what of the
	// part drawn it selects, in that part's space.
	lineSelecting bool
	lineParts     []Selected
	// lastText is the last text run's options.
	lastText struct {
		key  textKey
		opts []twod.TextOption
	}
}

// slab is how many clips a slab holds.
const slab = 64

// newClip is c kept in the painter's slabs, which never move, so the
// clip chains pointing into them hold for the walk.
func (p *painter) newClip(c clip) *clip {
	c.placed = p.shift != (geom.Vec2{})
	i, j := p.used/slab, p.used%slab
	if i == len(p.slabs) {
		p.slabs = append(p.slabs, make([]clip, slab))
	}
	p.used++
	p.slabs[i][j] = c
	return &p.slabs[i][j]
}

// free empties p of the page it walked, keeping its room, and puts it back
// in pool: walked again and again for another page, it would hold this
// one's boxes, and the Document they are of, for as long.
func (p *painter) free(pool *sync.Pool) {
	taken := (p.used + slab - 1) / slab
	for _, clips := range p.slabs[:taken] {
		clear(clips)
	}

	clear(p.chain[:cap(p.chain)])
	clear(p.popups[:cap(p.popups)])
	clear(p.top[:cap(p.top)])

	if p.probe != nil {
		clips := p.probe.clips
		clear(clips[:cap(clips)])
		*p.probe = probe{clips: clips[:0]}
	}

	*p = painter{
		probe:   p.probe,
		scratch: p.scratch[:0],
		chain:   p.chain[:0],
		popups:  p.popups[:0],
		top:     p.top[:0],
		slabs:   p.slabs,
	}
	pool.Put(p)
}

// clip is one overflow clip inside its parent's, in the space of xf: the
// transform of the stacking context it was met in. round and radii, when
// radii aren't all zero, are the curve it also cuts to (decision 0058):
// the padding box rounded by its inner radii, while rect stops at the
// scrollbars' gutter. by is the box whose overflow it is. A clip-path's
// clip has its shape instead, and rect its bounds (decision 0119). A clip
// property's is its rect, by the box it cuts, which it cuts the fixed boxes
// of too (decision 0246).
type clip struct {
	rect    geom.Rect
	round   geom.Rect
	radii   radii
	xf      geom.Transform2D
	parent  *clip
	by      *box.Box
	shape   *clipShape
	cssClip bool
	// placed marks a clip made while a part is drawn again moved in a
	// placed frame (painter.shift): it carries the move already.
	placed bool
}

// Paint draws t onto s.
func Paint(s Surface, t *box.Tree, opts ...Option) {
	if t == nil || t.Root == nil {
		return
	}
	mode := cull.Now()
	if mode == cull.Check {
		checkPaint(s, t, opts)
	}
	paintOn(s, t, opts, mode == cull.Off)
}

// paintOn draws t onto s, walking every box when whole and else only
// those whose ink shows (decision 0101), and returns how many boxes under
// the root the walk reached.
func paintOn(s Surface, t *box.Tree, opts []Option, whole bool) int {
	inked(t)
	p := pooled[painter](&painters)
	defer p.free(&painters)
	*p = painter{
		s: s, base: s.Transform(), whole: whole,
		scratch: p.scratch[:0], chain: p.chain[:0], popups: p.popups[:0], top: p.top[:0], slabs: p.slabs,
	}
	for _, o := range opts {
		o(p)
	}
	p.start(t.Root)
	on, grouped := p.s.(Pictures)
	if grouped = grouped && t.Grouped; grouped {
		// the page is one picture, never one to place: said in each paint, or the next
		// would draw a screen ahead for nothing
		p.drewFixed()
		on.BeginPicture()
		p.pictures++
		p.paged = true
	}
	p.canvasBackground(t.Root)
	p.page(t)
	p.use(nil)
	if grouped {
		p.pictures--
		on.DrawPicture(on.EndPicture(0))
	}
	p.drawPopups()
	return p.reached
}

// page paints root's stacking context, then the top layer over it, each
// element of it under its ::backdrop's box, both stacking contexts of their
// own, free of their ancestors' clips, transforms and opacity, gathered
// before any paints, so their order is the top layer's whatever the tree
// holds and whatever an ancestor hides. A tree the Document marks with no
// top layer is not walked for one.
func (p *painter) page(t *box.Tree) {
	root := t.Root
	start := entry{b: root, at: root.Pos}
	if !t.NoTopLayer {
		p.gatherTop(start)
	}
	p.context(start, 1)
	for len(p.top) > 0 {
		i := 0
		for j := range p.top {
			if p.layer(p.top[j].b) < p.layer(p.top[i].b) {
				i = j
			}
		}
		e := p.top[i]
		p.top = slices.Delete(p.top, i, i+1)
		saved := p.s.Transform()
		p.s.SetTransform(p.base)
		if bd, ok := backdropOf(e, p.scale); ok && !p.probing {
			p.context(bd, 1)
		}
		p.context(e, 1)
		p.s.SetTransform(saved)
	}
}

// start takes the viewport from the Viewport option, or else the root's
// border box.
func (p *painter) start(root *box.Box) {
	if !p.hosted {
		p.viewport = geom.Rect{X: root.Pos.X, Y: root.Pos.Y, W: root.Size.X, H: root.Size.Y}
	}
	p.window = p.viewport
	p.viewport = ahead(p.viewport, p.ahead)
}

// drewFixed notes a background fixed to the viewport in the frame.
func (p *painter) drewFixed() {
	if p.frame != nil {
		p.frame.Fixed = true
	}
}

// ahead is r grown by by on each side.
func ahead(r geom.Rect, by geom.Vec2) geom.Rect {
	return geom.Rect{X: r.X - by.X, Y: r.Y - by.Y, W: r.W + 2*by.X, H: r.H + 2*by.Y}
}

// reach is r, what the viewport shows of its page beside its bars, as far as the paint
// draws ahead of it. A scroll is placed by up to a whole window, the bars' room included,
// so a paint ahead reaches that far past the bars too.
func (p *painter) reach(r geom.Rect) geom.Rect {
	if p.ahead == (geom.Vec2{}) {
		return r
	}

	return p.viewport
}

// scrollOf is how far b's content is scrolled as the paint draws it: a
// viewport's on whole device pixels, as Chrome's compositor places a
// scrolled layer, so that a scroll a recording is placed by moves it by
// whole pixels (decision 0286).
func (p *painter) scrollOf(b *box.Box) geom.Vec2 { return ScrollOf(b, p.scale) }

// ScrollOf is how far b's content is scrolled as a paint at scale pixels a
// point draws it: a viewport's on whole device pixels, as scrollOf says.
func ScrollOf(b *box.Box, scale float32) geom.Vec2 {
	if b.Kind != box.Viewport || scale <= 0 {
		return b.Scroll
	}

	return geom.V2(snapped(b.Scroll.X, scale), snapped(b.Scroll.Y, scale))
}

// snapped is v, in points, on the nearest whole pixel at scale pixels a point.
func snapped(v, scale float32) float32 {
	return float32(roundPixel(float64(v*scale))) / scale
}

// roundPixel is v, in device pixels, rounded to the nearest whole one: a
// half rounds up, and so does a value a hair under one. An edge on a
// half pixel in exact arithmetic lands on the same pixel whatever the
// float noise of the scroll it came through, so a frame placed by a
// scroll draws it where a whole paint at that scroll does (decision
// 0286).
func roundPixel(v float64) float64 {
	const hair = 1.0 / 2048

	return math.Floor(v + 0.5 + hair)
}

// canvasBackground paints the root's background over the whole viewport,
// or body's when the root has none, as CSS's canvas does; that box then
// leaves it out of its own decoration. Without either, a root drawn in
// the dark scheme has the canvas Chrome's dark Canvas colour, where a
// light one leaves the window's own showing. Its picture is placed in the
// root element's box its origin names, as Chrome places it, so in a
// viewport that scrolls it scrolls with the page, unless it is fixed.
func (p *painter) canvasBackground(root *box.Box) {
	at := root.Pos
	if root.Kind == box.Viewport {
		if len(root.Children) == 0 {
			return
		}
		at = root.Pos.Sub(p.scrollOf(root))
		root = root.Children[0]
		at = at.Add(root.Pos)
	}
	border := geom.Rect{X: at.X, Y: at.Y, W: root.Size.X, H: root.Size.Y}
	src := root
	if !hasBackground(shown(root)) {
		src = bodyBox(root)
	}
	if src == nil || !hasBackground(shown(src)) {
		if st := shown(root); st != nil && st.Dark {
			p.s.Rect(p.viewport, darkCanvas)
		}
		return
	}
	p.canvas = src
	st := shown(src)
	mixing := p.beginLayers(p.viewport, st)
	defer mixing.end()
	if st.Background.A > 0 {
		p.s.Rect(p.viewport, st.Background)
	}
	for i := st.BackgroundLayers() - 1; i >= 0; i-- {
		l := st.BackgroundLayer(i)
		area, _ := backgroundBox(root, border, root.Border, radii{}, or(l.Origin, computed.UnderPadding))
		if l.Attachment == computed.AttachFixed {
			area = p.window
			p.drewFixed()
		}
		mixing.layer(l.Blend, func() { p.canvasPicture(area, &l, st) })
	}
}

// canvasPicture draws l, a picture of the canvas placed in area, over the
// paint's viewport. One tiling both ways is drawn in the window as a
// paint of the window alone draws it, then in the bands the paint reaches
// ahead of it (decision 0286): tiled over the grown viewport in one go, a
// small picture would pass the bound past which its copies are drawn in
// one repeating draw, and the window would show other triangles than a
// paint of the window draws, sampling the tiles a level apart on their
// seams. Any other picture is drawn once, over the whole viewport.
func (p *painter) canvasPicture(area geom.Rect, l *computed.BackgroundLayer, st *computed.Computed) {
	views := []geom.Rect{p.viewport}
	if l.Repeat.X != computed.TileNoRepeat && l.Repeat.Y != computed.TileNoRepeat {
		views = roundWindow(p.viewport, p.window)
	}
	for _, view := range views {
		p.backgroundImage(view, area, radii{}, l, st, 1)
	}
}

// roundWindow cuts outer into inner and what is left of outer round it: a
// band above and one below inner, the whole width of outer, and one on
// each side; outer alone when inner is not inside it.
func roundWindow(outer, inner geom.Rect) []geom.Rect {
	if intersect(outer, inner) != inner {
		return []geom.Rect{outer}
	}
	top := geom.Rect{X: outer.X, Y: outer.Y, W: outer.W, H: inner.Y - outer.Y}
	bottom := geom.Rect{X: outer.X, Y: inner.Y + inner.H, W: outer.W, H: outer.Y + outer.H - inner.Y - inner.H}
	left := geom.Rect{X: outer.X, Y: inner.Y, W: inner.X - outer.X, H: inner.H}
	right := geom.Rect{X: inner.X + inner.W, Y: inner.Y, W: outer.X + outer.W - inner.X - inner.W, H: inner.H}

	out := []geom.Rect{inner}
	for _, band := range []geom.Rect{top, bottom, left, right} {
		if band.W > 0 && band.H > 0 {
			out = append(out, band)
		}
	}

	return out
}

// bodyBox is the box of the root element's body child, wherever the
// root's display or the body's position put it: an anonymous table
// wrapper, or a positioned body's containing block.
//
// A root that is no html has none: a body in it is an element as any other.
func bodyBox(root *box.Box) *box.Box {
	if root.Node == nil || dom.TagOf(root.Node) != dom.HTML {
		return nil
	}

	return bodyUnder(root, root.Node)
}

func bodyUnder(b *box.Box, html *dom.Node) *box.Box {
	for _, c := range b.Children {
		if c.Kind == box.Element && c.Node != nil && dom.TagOf(c.Node) == dom.Body && dom.ParentOf(c.Node) == html {
			return c
		}
		if c.Node == nil || c.Node == html {
			if body := bodyUnder(c, html); body != nil {
				return body
			}
		}
	}
	return nil
}

func hasBackground(st *computed.Computed) bool { return st.Background.A > 0 || st.HasBackgroundImage() }

// entry is a box to paint, its border box's top-left in the root's space
// and the clips of its ancestors within its stacking context.
type entry struct {
	b    *box.Box
	at   geom.Vec2
	clip *clip
	// pseudo marks a positioned box with z-index auto: painted in its
	// place as if it made a stacking context, though its positioned
	// descendants and the contexts in it belong to the context around it.
	pseudo bool
	// atomic marks an inline-level box laid out whole, an inline-block or
	// an inline table, flex or grid: in the flow, painted whole with its
	// line's text, as if it made a stacking context.
	atomic bool
	// bars is the order of the scrollbars of the context a box painted in
	// its place belongs to, kept for when it is drawn again alone.
	bars *barOrder
	// cut is where a line clamp ends the floats of the flow b is in, nil out of one.
	cut *clip
}

// layers are a stacking context's descendants in paint order.
type layers struct {
	negative, flow, floats, positioned, positive []entry
	// scrollers have their bars drawn over the flow, the root's over everything.
	scrollers []entry
	// barred are the boxes in the context whose bars or resizer lie over
	// what they scroll, wherever their own pass draws them.
	barred []*box.Box
}

// spareLayers keeps layers between frames, so a frame's are made once.
//
//nolint:gochecknoglobals // a sync.Pool every paint shares
var spareLayers = sync.Pool{New: func() any { return new(layers) }}

func newLayers() *layers { return pooled[layers](&spareLayers) }

// pooled is a *T from pool, which holds only *T: new when it held none.
func pooled[T any](pool *sync.Pool) *T {
	if v, ok := pool.Get().(*T); ok {
		return v
	}
	return new(T)
}

// free empties l, keeping its room, for the next stack.
func (l *layers) free() {
	for _, s := range []*[]entry{&l.negative, &l.flow, &l.floats, &l.positioned, &l.positive, &l.scrollers} {
		clear(*s)
		*s = (*s)[:0]
	}
	clear(l.barred)
	l.barred = l.barred[:0]
	spareLayers.Put(l)
}

// context paints a box that starts a stacking context, and everything in
// it: its own decoration, negative z-indexes, the flow's decorations then
// its text and outlines, positioned boxes and zero z-indexes, then
// positive ones, as Chrome does.
func (p *painter) context(e entry, alpha float32) { p.stack(e, alpha, false) }

// stack paints e and what stacks with it: everything in it when it is a
// stacking context, or only its flow when pseudo, the rest having been
// hoisted into the context around it.
// inFlow paints e's in-flow children in their passes: their boxes, the
// borders tables collapse over them, then
// the floats, each whole, then their text, markers and inline boxes in tree order, and
// their inline-blocks, each whole, as CSS 2.1's appendix E paints a line's content, then
// e's and their control marks, then e's and their outlines.
func (p *painter) inFlow(e entry, l *layers, alpha float32) {
	p.flowBoxes(e, l, alpha)
	for _, c := range l.floats {
		p.stack(c, alpha, true)
	}
	// A control laid out round its parts draws them under its generated
	// content, as Chrome's shadow tree.
	if marked(e.b) && parted(e.b) {
		p.use(e.clip)
		p.marks(e, alpha)
	}
	for _, c := range l.flow {
		if marked(c.b) && parted(c.b) && !c.atomic {
			p.use(c.clip)
			p.marks(c, alpha)
		}
	}
	for _, c := range l.flow {
		switch c.b.Kind {
		case box.TextRun:
			p.use(c.clip)
			p.text(c, alpha)
		case box.Marker:
			p.use(c.clip)
			p.marker(c, alpha)
		case box.Element:
			if c.atomic {
				p.stack(c, alpha, true)
				break
			}
			if inlineBox(c.b) {
				p.use(c.clip)
				p.decorate(c, alpha)
			}
			if p.sel != nil && c.b.Node != nil && dom.TagOf(c.b.Node) == dom.Br {
				p.use(c.clip)
				p.lineBreak(c, alpha)
			}
		case box.AnonymousBlock, box.Viewport, box.ControlPart:
		}
	}
	if marked(e.b) && !parted(e.b) {
		p.use(e.clip)
		p.marks(e, alpha)
	}
	for _, c := range l.flow {
		if marked(c.b) && !parted(c.b) && !c.atomic {
			p.use(c.clip)
			p.marks(c, alpha)
		}
	}
	p.use(e.clip)
	p.outline(e, alpha)
	for _, c := range l.flow {
		if outlined(c.b) && !c.atomic {
			p.use(c.clip)
			p.outline(c, alpha)
		}
	}
}

// flowBoxes paints the boxes of e's flow, but inline boxes, painted with
// their text, and those painted whole with their line, then the borders
// tables collapse over them.
func (p *painter) flowBoxes(e entry, l *layers, alpha float32) {
	for _, c := range l.flow {
		if c.b.Kind == box.Element && !c.atomic && !inlineBox(c.b) {
			p.use(c.clip)
			p.decorate(c, alpha)
		}
	}
	if e.b.Collapsed != nil {
		p.use(e.clip)
		p.collapsedBorders(e, alpha)
	}
	for _, c := range l.flow {
		if c.b.Collapsed != nil && !c.atomic {
			p.use(c.clip)
			p.collapsedBorders(c, alpha)
		}
	}
}

// shaped is e cut by its clip-path, false where the clip-path leaves
// nothing, and on a scan by its border box where it is masked.
func (p *painter) shaped(e entry, st *computed.Computed) (entry, bool) {
	b := e.b
	if s, ok := clipShapeOf(b, e.at, st); ok {
		if s.bounds.W <= 0 || s.bounds.H <= 0 {
			return e, false
		}
		cut := s
		e.clip = p.newClip(clip{rect: cut.bounds, xf: p.s.Transform(), parent: e.clip, shape: &cut})
	}
	if p.probing && b.Kind == box.Element && st.Masked() {
		// Chrome hits a masked element's content in its border box alone,
		// wherever its mask is clear or reaches.
		e.clip = p.newClip(clip{rect: geom.Rect{X: e.at.X, Y: e.at.Y, W: b.Size.X, H: b.Size.Y}, xf: p.s.Transform(),
			parent: e.clip})
	}
	return e, true
}

func (p *painter) stack(e entry, alpha float32, pseudo bool) {
	b, st := e.b, shown(e.b)
	if pseudo && e.bars == nil {
		e.bars = p.barOrder
	}
	whole, in := e, alpha
	if b.Kind == box.Element {
		alpha *= st.Opacity
		if b.Held && !p.topLayer(b) {
			alpha *= heldOpacity(b)
		}
	}
	gap := p.stackGap(whole, p.s.Transform(), in, pseudo)
	if alpha <= 0 && !p.probing {
		p.endStackGap(gap)
		return
	}
	if p.modal(b) && p.probing {
		p.use(nil)
		p.probed(b, p.viewport)
	}
	saved, around := p.s.Transform(), e.clip
	if b.Transformable() && st.Transformed() {
		p.transform(saved, st.TransformAt(e.at, b.Size))
	}
	e, shows := p.shaped(e, st)
	if !shows {
		p.s.SetTransform(saved)
		p.endStackGap(gap)
		return
	}
	defer p.attribute(b, st)()
	group := p.beginGroup(e, st, &alpha)
	var mask *masking
	var filters *filtering
	endHeld := p.beginHeldMasks(e, around, group, &alpha)
	if b.Kind == box.Element {
		mask = p.beginMask(e, st, around, group, &alpha)
		p.showBackdrop(group, e, st)
		filters = p.beginFilters(e, st)
	}
	p.use(e.clip)
	p.decorate(e, alpha)
	l, hoisted := newLayers(), newLayers()
	defer l.free()
	defer hoisted.free()
	if pseudo {
		p.collect(e, l, hoisted)
	} else {
		p.collect(e, l, l)
	}
	sortZ(l.negative)
	sortZ(l.positive)
	p.content(e, l, alpha, pseudo)
	p.endFilters(filters, e.clip)
	p.endMask(mask, e, st)
	endHeld()
	p.endGroup(group, e.clip)
	p.use(around)
	p.s.SetTransform(saved)
	p.endStackGap(gap)
}

// content draws what e holds, collected in l, and the bars over it.
func (p *painter) content(e entry, l *layers, alpha float32, pseudo bool) {
	order := p.barOrder
	p.barOrder = e.bars
	if !pseudo {
		p.barOrder = p.barOrderOf(e.b, l)
	}
	inFlow, last := barsApart(p.takeBars(l.scrollers, alpha), e.b)

	for _, c := range l.negative {
		p.context(c, alpha)
	}
	p.inFlow(e, l, alpha)

	p.scrollbars(inFlow, alpha)
	if !pseudo {
		p.barsAfter(beforeAll)
	}

	for i, c := range l.positioned {
		p.stack(c, alpha, c.pseudo)
		p.barsAfter(i)
	}
	for i, c := range l.positive {
		p.context(c, alpha)
		p.barsAfter(len(l.positioned) + i)
	}

	p.scrollbars(last, alpha)

	if !pseudo && p.barOrder != nil {
		p.barOrder.drawn = true
	}
	p.barOrder = order
}

// scrollbars paints the bars of the scrollers in view.
func (p *painter) scrollbars(scrollers []entry, alpha float32) {
	for _, c := range scrollers {
		area := geom.Rect{X: c.at.X, Y: c.at.Y, W: c.b.Size.X, H: c.b.Size.Y}
		if p.missed(c, area) {
			continue
		}
		live := c.b.Kind == box.Viewport && p.ahead != (geom.Vec2{})
		if live && !p.record(livePart{kind: liveBars, e: c, alpha: alpha}, area) {
			continue
		}
		p.use(c.clip)
		p.bars(BarsOf(c.b, c.at), alpha)
		if live {
			p.endGap()
		}
	}
}

// collect sorts e's descendants, but those whose ink and all they hold
// is out of view or off a scan's point (sight): its flow into own, down
// to but not into
// the stacking contexts it holds, and those contexts and the positioned
// boxes into outer, the layers of the context they stack in. A positioned
// box with z-index auto goes into outer's positioned layer in tree order,
// and its own positioned descendants and contexts after it into outer too.
// A float goes into own's floats, painted whole between the flow's boxes and
// its text, its positioned descendants and contexts into outer likewise.
func (p *painter) collect(e entry, own, outer *layers) {
	b := e.b
	inner := e.clip
	if r, ok := clipRect(b, e.at); ok {
		if b.Kind == box.Viewport {
			r = p.reach(r)
		}
		round, rr := clipRound(b, e.at)
		inner = p.newClip(clip{rect: r, round: round, radii: rr, xf: p.s.Transform(), parent: e.clip, by: b})
		if barred(b) {
			own.scrollers = append(own.scrollers, e)
			if coversContent(b) {
				outer.barred = append(outer.barred, b)
			}
		}
	}
	if skipsContents(b) {
		return
	}
	origin := e.at.Sub(p.scrollOf(b))
	run, extra := p.reachable(b, origin, inner)
	if extra != nil {
		run = append(run[:len(run):len(run)], extra)
	}
	see := p.sight(inner)
	cut := p.clampCut(e, origin)
	from := outer.marks()
	items := b.Kind == box.Element && holdsItems(shown(b))
	if items && b.Shuffled {
		run = byOrder(run)
	}
	for _, c := range run {
		at := drawnAt(c, origin.Add(c.Pos), p.scale)
		if see.misses(c, at) {
			continue
		}
		p.reached++
		st := shown(c)
		ce := entry{b: c, at: at, clip: p.cutByClip(c, st, at, p.placedClip(c, st, inner))}
		if st.TablePart == computed.TableCaption && shown(b).Table {
			ce.clip = e.clip
		}
		if cut != nil {
			p.cutByClamp(&ce, st, b, cut)
		}
		if c.Discarded {
			p.collectPositioned(ce, outer)
			continue
		}
		p.sortChild(ce, st, b, items, own, outer)
	}
	if b.Shuffled {
		outer.inDocumentOrder(b, from)
	}
}

// skipsContents reports an element whose contents are never drawn nor
// hit, as content-visibility: hidden has them, though laid out; it skips
// nothing in an inline box, which size containment leaves out.
func skipsContents(b *box.Box) bool {
	if b.Kind != box.Element {
		return false
	}
	st := shown(b)
	return st != nil && st.ContentVisibility == computed.ContentHidden && st.Display != computed.Inline
}

// placing is how a box paints among those of the context it stands in.
type placing uint8

const (
	// standsNowhere is a box of the top layer or a backdrop, painted by page.
	standsNowhere placing = iota
	// standsThrough is a box of no element: its own drawing in the flow,
	// what it holds as if its parent held it.
	standsThrough
	// standsWhole is a stacking context, or a box painted as one: with all it
	// holds, at its z-index.
	standsWhole
	// standsInPlace is a positioned box of z-index auto: its flow in its place,
	// the positioned boxes and contexts it holds in the context round it.
	standsInPlace
	standsFloating
	standsInFlow
)

// placingOf is how c, a box under b with style st, paints, and the
// z-index it stacks at.
func (p *painter) placingOf(c *box.Box, st *computed.Computed, b *box.Box) (placing, int) {
	switch {
	case isBackdrop(c), p.topLayer(c):
		return standsNowhere, 0
	case b.Kind == box.Viewport && c.Kind == box.Element:
		// the root element makes the root stacking context, under its viewport
		return standsWhole, 0
	}

	return placedAlone(c, st)
}

// placedAlone is placingOf by c and its style alone, whatever the top layer
// and the box over it.
func placedAlone(c *box.Box, st *computed.Computed) (placing, int) {
	switch {
	case c.Kind != box.Element:
		return standsThrough, 0
	case heldApart(c):
		// it stacks inside the faint or masked element, a stacking context
		return standsWhole, zOf(c)
	case stacks(c, st):
		return standsWhole, zIndexOf(c, st)
	case c.Stacked:
		// A block a positioned inline element holds stacks with it, as that element does.
		return standsWhole, c.StackZ
	case st.Position != computed.Static:
		return standsInPlace, 0
	case st.Float != computed.FloatNone:
		return standsFloating, 0
	}

	return standsInFlow, 0
}

// heldOpacity is the opacity b takes from the inline elements that hold it: 1 for a box
// that is not Held.
func heldOpacity(b *box.Box) float32 {
	opacity := float32(1)
	if !b.Held {
		return opacity
	}
	for n := range b.HeldIn() {
		opacity *= dom.Data(n).Shown.Opacity
	}

	return opacity
}

// sortChild puts ce, a box under b with style st, into the layer of own or
// outer it paints in, then collects what it holds; items says b lays out
// flex or grid items.
func (p *painter) sortChild(ce entry, st *computed.Computed, b *box.Box, items bool, own, outer *layers) {
	how, z := p.placingOf(ce.b, st, b)
	switch how {
	case standsNowhere:
	case standsThrough:
		own.flow = append(own.flow, ce)
		p.collect(ce, own, outer)
	case standsWhole:
		outer.stackAt(ce, z)
	case standsInPlace:
		ce.pseudo = true
		outer.positioned = append(outer.positioned, ce)
		p.hoist(ce, outer)
	case standsFloating:
		ce.pseudo = true
		own.floats = append(own.floats, ce)
		p.hoist(ce, outer)
	case standsInFlow:
		ce.atomic = items || atomicInline(st)
		own.flow = append(own.flow, ce)
		if ce.atomic {
			p.hoist(ce, outer)
		} else {
			p.collect(ce, own, outer)
		}
	}
}

// stackAt puts e in the layer of its z-index.
func (l *layers) stackAt(e entry, z int) {
	switch {
	case z < 0:
		l.negative = append(l.negative, e)
	case z > 0:
		l.positive = append(l.positive, e)
	default:
		l.positioned = append(l.positioned, e)
	}
}

// hoist collects into outer the positioned boxes and stacking contexts
// under e, a box painted whole in its place, which collects its flow
// itself.
func (p *painter) hoist(e entry, outer *layers) {
	flow := newLayers()
	p.collect(e, flow, outer)
	flow.free()
}

// atomicInline reports a box laid out whole on a line, painted with its
// line's text as CSS 2's appendix E paints an inline-block.
func atomicInline(st *computed.Computed) bool {
	return st.Display == computed.InlineBlock || st.Display == computed.InlineFlex || st.Display == computed.InlineGrid
}

// holdsItems reports a flex or grid container, whose items paint as
// inline-blocks do.
func holdsItems(st *computed.Computed) bool {
	switch st.Display {
	case computed.FlexDisplay, computed.InlineFlex, computed.GridDisplay, computed.InlineGrid:
		return true
	case computed.Inline, computed.Block, computed.InlineBlock, computed.DisplayNone, computed.Contents:
	}
	return false
}

// collectPositioned collects into outer the positioned boxes under e, a box past a
// line-clamp's last line: e and the rest it holds are never drawn, as Chrome's.
func (p *painter) collectPositioned(e entry, outer *layers) {
	var own, held layers
	p.collect(e, &own, &held)
	keep := func(to *[]entry, from []entry) {
		for _, c := range from {
			if shown(c.b).Position != computed.Static {
				*to = append(*to, c)
			}
		}
	}
	keep(&outer.negative, held.negative)
	keep(&outer.positioned, held.positioned)
	keep(&outer.positive, held.positive)
	outer.barred = append(outer.barred, held.barred...)
}

// placedClip is the clip of c, a child of the box inner is the clip in: inner, less,
// for an absolutely or fixed positioned box, the clips of the boxes under its
// containing block, whose overflow it lies outside. A clip property's clip
// stays, as Chrome keeps it on the fixed boxes inside.
func (p *painter) placedClip(c *box.Box, st *computed.Computed, inner *clip) *clip {
	if c.Kind != box.Element || st.Position != computed.Absolute && st.Position != computed.FixedPosition {
		return inner
	}
	absolute := st.Position == computed.Absolute
	var kept []*clip
	for below, a := c, c.Parent; inner != nil && a != nil && a.Parent != nil; below, a = a, a.Parent {
		if absolute && below.InPositionedInline() {
			break
		}
		if as := shown(a); as.HoldsFixed() || absolute && as.HoldsAbsolute() {
			break
		}
		for inner != nil && inner.by == a {
			if inner.cssClip {
				kept = append(kept, inner)
			}
			inner = inner.parent
		}
	}
	for i := len(kept) - 1; i >= 0; i-- {
		k := *kept[i]
		k.parent = inner
		inner = p.newClip(k)
	}
	return inner
}

// cutByClip is inner cut to c's clip property, for an absolutely or fixed
// positioned box with one, in the space of its own transform (decision 0246).
func (p *painter) cutByClip(c *box.Box, st *computed.Computed, at geom.Vec2, inner *clip) *clip {
	if !clipCuts(c, st) {
		return inner
	}
	r := st.Clip.In(c.Size.X, c.Size.Y)
	r.X, r.Y = r.X+at.X, r.Y+at.Y
	xf := p.s.Transform()
	if st.Transformed() {
		xf = xf.Mul(st.TransformAt(at, c.Size))
	}
	return p.newClip(clip{rect: r, xf: xf, parent: inner, by: c, cssClip: true})
}

// clipCuts reports a box of style st its clip property cuts: an absolutely
// or fixed positioned element with one.
func clipCuts(b *box.Box, st *computed.Computed) bool {
	positioned := st.Position == computed.Absolute || st.Position == computed.FixedPosition

	return b.Kind == box.Element && st.Clip.Set && positioned
}

// reachable is what of b's children, placed from origin, can show inside
// c: the run of them whose rows, widened by the ink they draw past their
// boxes, c's rect reaches, found by binary search, and the one holding the
// box Keep names when it falls outside the run. That holds when the
// children stack down in block order, each in flow, untransformed, drawing
// nothing outside its box but ink and holding no box a containing block
// above placed, as a long list's or table's rows do; otherwise, or under a
// transform, all of them show.
func (p *painter) reachable(b *box.Box, origin geom.Vec2, c *clip) ([]*box.Box, *box.Box) {
	kids := b.Children
	if len(kids) < 32 || c == nil || c.xf != geom.Identity2D() || p.s.Transform() != geom.Identity2D() {
		return kids, nil
	}
	prev, reach := float32(math.Inf(-1)), float32(0)
	for _, k := range kids {
		st := shown(k)
		if k.Kind != box.Element || k.Escapes || k.Pos.Y < prev || st.Position != computed.Static || st.Transformed() ||
			k.Content.X > k.Size.X || k.Content.Y > k.Size.Y {
			return kids, nil
		}
		prev = k.Pos.Y + k.Size.Y
		reach = max(reach, inkReach(st))
	}
	reach = max(reach, inkMargin) + p.spread
	top, bottom := c.rect.Y-origin.Y-reach, c.rect.Y+c.rect.H-origin.Y+reach
	from := sort.Search(len(kids), func(i int) bool { return kids[i].Pos.Y+kids[i].Size.Y > top })
	to := max(from, sort.Search(len(kids), func(i int) bool { return kids[i].Pos.Y >= bottom }))
	var extra *box.Box
	for k := p.keep; k != nil; k = k.Parent {
		if k.Parent == b {
			if i := slices.Index(kids, k); i >= 0 && (i < from || i >= to) {
				extra = k
			}
			break
		}
	}
	return kids[from:to], extra
}

// inkMargin is how far, at least, the rows around the view are walked for
// ink their descendants draw past them, unseen until walked: enough for
// kit's largest glow, a 24-point blur spread by 4.
const inkMargin = 48

// inkReach is how far what a box of style st draws may reach past it: its
// shadows, its outline, and its text's glyphs and shadows.
func inkReach(st *computed.Computed) float32 {
	r := max(shadowReach(st.Shadows), st.Font.Size+shadowReach(st.TextShadows)) + filterReach(st.Filters)
	if st.OutlineStyle != computed.BorderNone {
		r = max(r, outlineReach(st)-st.OutlineOffset+max(st.OutlineOffset, 0))
	}
	return r
}

// startsContext reports whether a box paints as a stacking context by its
// style alone: a positioned one with a z-index, a fixed or sticky one
// whatever its z-index, as Chrome's, or one less than opaque, clipped by a
// clip-path, filtered, masked, mixed or isolated, or one whose will-change
// names one of these, or that animates one.
func startsContext(st *computed.Computed) bool {
	return st.Position != computed.Static && !st.ZAuto || st.Position == computed.FixedPosition ||
		st.Position == computed.Sticky || st.Opacity < 1 ||
		!st.ClipPath.None() || len(st.Filters) > 0 || len(st.BackdropFilters) > 0 || st.Masked() ||
		st.BlendMode != computed.BlendNormal || st.Isolate || st.Stacks || st.StacksByWillChange()
}

// stacks is startsContext for b, of style st, which does so too by a transform or a
// perspective, where they apply to it, and by its z-index alone where it is an item of a flex or grid container.
func stacks(b *box.Box, st *computed.Computed) bool {
	inSpace := (st.Transformed() || st.GivesPerspective()) && b.Transformable()

	return startsContext(st) || inSpace || !st.ZAuto && isItem(b)
}

// isItem reports a box a flex or grid container lays out.
func isItem(b *box.Box) bool {
	return b.Parent != nil && b.Parent.Kind == box.Element && holdsItems(shown(b.Parent))
}

// zIndexOf is the z-index b, of style st, stacks at: 0 for auto, and for one that has neither
// a position nor a container it is an item of, which it does not apply to.
func zIndexOf(b *box.Box, st *computed.Computed) int {
	if st.ZAuto || st.Position == computed.Static && !isItem(b) {
		return 0
	}

	return st.ZIndex
}

// zOf is b's z-index, that of the inline element stacking it for a box one holds.
func zOf(b *box.Box) int {
	switch {
	case b.Stacked && !stacks(b, shown(b)):
		return b.StackZ
	case heldApart(b):
		return heldZ(b)
	}

	return zIndexOf(b, shown(b))
}

// setsApart reports whether an inline element of style st is shown as one with the blocks it
// holds: a faint or a masked one.
func setsApart(st *computed.Computed) bool { return st.Opacity < 1 || st.Masked() }

// heldApart reports whether an inline element that sets apart what it holds holds b.
func heldApart(b *box.Box) bool {
	for n := range b.HeldIn() {
		if setsApart(dom.Data(n).Shown) {
			return true
		}
	}

	return false
}

// heldZ is the z-index of the outermost inline element holding b that sets it apart: b
// stacks inside it, whatever its own.
func heldZ(b *box.Box) int {
	z := 0
	for n := range b.HeldIn() {
		if st := dom.Data(n).Shown; setsApart(st) {
			z = stackedAt(st)
		}
	}

	return z
}

// stackedAt is the z-index an element of style st stacks at, zero for auto and for one
// that is not positioned.
func stackedAt(st *computed.Computed) int {
	if st.Position == computed.Static || st.ZAuto {
		return 0
	}

	return st.ZIndex
}

func sortZ(es []entry) {
	slices.SortStableFunc(es, func(a, b entry) int { return zOf(a.b) - zOf(b.b) })
}

// use puts c's chain on the surface, popping what is not in it.
func (p *painter) use(c *clip) {
	if c == p.clip {
		return
	}
	for range p.held {
		p.s.PopClip()
	}
	p.clip, p.held = c, 0
	p.chain = p.chain[:0]
	for k := c; k != nil && k != p.floor; k = k.parent {
		p.chain = append(p.chain, k)
	}
	xf := p.s.Transform()
	for i := len(p.chain) - 1; i >= 0; i-- {
		p.s.SetTransform(p.shifted(p.chain[i]))
		if k := p.chain[i]; k.shape != nil {
			if s, ok := p.s.(shaped); ok {
				s.pushShape(k.shape)
			} else {
				p.s.PushClipMask(k.rect, masks.mask(k.shape, p.maskScale()))
			}
			p.held++
			continue
		}
		if k := p.chain[i]; k.radii != (radii{}) {
			p.s.PushClipRounded(k.round, k.radii)
			p.held++
		}
		p.s.PushClip(p.chain[i].rect)
		p.held++
	}
	p.s.SetTransform(xf)
}

// unbounded stands for an axis overflow leaves visible.
const unbounded = 1e6

// clipRect is the scrollport b clips its content to, if its overflow
// clips on either axis or a collapsed row or column cut it: its padding
// box less its scrollbars' gutter, a table's less its captions, which
// stand outside its clip as Chrome's table wrapper holds them. The
// overflow of a table's row, column or group of them clips nothing, as
// Chrome's.
func clipRect(b *box.Box, at geom.Vec2) (geom.Rect, bool) {
	o := shown(b).Overflow
	if b.Cut {
		o = computed.Size[computed.Overflow]{Width: computed.Clip, Height: computed.Clip}
	}
	if paintContained(b) {
		o = clipVisible(o)
	}
	if b.Kind != box.Element && b.Kind != box.Viewport || o.Width == computed.Visible && o.Height == computed.Visible ||
		paintsCells(shown(b)) {
		return geom.Rect{}, false
	}
	r := padding(b, at)
	if shown(b).Table {
		r.Y, r.H = r.Y+b.Wrap.Top, max(r.H-b.Wrap.Vertical(), 0)
	}
	bar := b.Scrollbar
	// A stable gutter no bar stands in clips nothing: the content shows
	// under it, as in Chrome.
	if oy := shown(b).Overflow.Height; b.Kind == box.Element && oy != computed.Scroll &&
		(oy != computed.OverflowAuto || !box.Overflows(b.Content.Y, r.H-bar.Y)) {
		bar.X = 0
	}
	r.W, r.H = max(r.W-bar.X, 0), max(r.H-bar.Y, 0)
	if shown(b).Dir == computed.RTL {
		r.X += bar.X
	}
	if !b.Cut {
		r = withClipMargin(b, r)
	}
	if o.Width == computed.Visible {
		r.X, r.W = -unbounded, 2*unbounded
	}
	if o.Height == computed.Visible {
		r.Y, r.H = -unbounded, 2*unbounded
	}
	return r, true
}

// paintContained reports an element whose paint containment clips what
// it holds to its padding box: contain: paint, or a content-visibility
// other than visible. An inline box, a table's parts and a ruby's
// annotations take none.
func paintContained(b *box.Box) bool {
	if b.Kind != box.Element {
		return false
	}
	st := shown(b)
	if st == nil || st.Display == computed.Inline || st.TablePart != computed.NoTablePart {
		return false
	}
	if st.Ruby == computed.RubyText {
		return false
	}
	return st.Contain&computed.ContainPaint != 0 || st.ContentVisibility != computed.ContentVisible
}

// withClipMargin is r, b's padding box clip, moved on each axis b's own
// style clips (overflow: clip, or a visible axis under paint
// containment) to the box overflow-clip-margin names, out by its length.
// A clip that scrolls takes no margin.
func withClipMargin(b *box.Box, r geom.Rect) geom.Rect {
	st := shown(b)
	margin := st.ClipMargin
	if margin == (computed.ClipMargin{}) {
		return r
	}

	from := r
	switch margin.Box {
	case computed.ClipFromContent:
		from = geom.Rect{X: r.X + b.Padding.Left, Y: r.Y + b.Padding.Top,
			W: r.W - b.Padding.Horizontal(), H: r.H - b.Padding.Vertical()}
	case computed.ClipFromBorder:
		from = geom.Rect{X: r.X - b.Border.Left, Y: r.Y - b.Border.Top,
			W: r.W + b.Border.Horizontal(), H: r.H + b.Border.Vertical()}
	case computed.ClipFromPadding:
	}

	contained := paintContained(b)
	clips := func(o computed.Overflow) bool { return o == computed.Clip || contained && o == computed.Visible }
	if clips(st.Overflow.Width) {
		r.X, r.W = from.X-margin.Px, max(from.W+2*margin.Px, 0)
	}
	if clips(st.Overflow.Height) {
		r.Y, r.H = from.Y-margin.Px, max(from.H+2*margin.Px, 0)
	}
	return r
}

// clipVisible is o with each visible axis clipped.
func clipVisible(o computed.Size[computed.Overflow]) computed.Size[computed.Overflow] {
	if o.Width == computed.Visible {
		o.Width = computed.Clip
	}
	if o.Height == computed.Visible {
		o.Height = computed.Clip
	}
	return o
}

// clipRound is the curve b's clip also cuts to, when its overflow clips
// on both axes and it has rounded corners: its padding box and the inner
// radii its background is painted with, as Chrome rounds an overflow clip.
// With an axis left visible its corners don't cut, and it has none.
func clipRound(b *box.Box, at geom.Vec2) (geom.Rect, radii) {
	st := shown(b)
	if st.Overflow.Width == computed.Visible || st.Overflow.Height == computed.Visible {
		return geom.Rect{}, radii{}
	}
	return padding(b, at), radiiOf(st, b.Size).inside(b.Border)
}

func scrolls(st *computed.Computed) bool {
	is := func(o computed.Overflow) bool { return o == computed.Scroll || o == computed.OverflowAuto }
	return is(st.Overflow.Width) || is(st.Overflow.Height)
}

func padding(b *box.Box, at geom.Vec2) geom.Rect {
	return geom.Rect{
		X: at.X + b.Border.Left, Y: at.Y + b.Border.Top,
		W: b.Size.X - b.Border.Horizontal(), H: b.Size.Y - b.Border.Vertical(),
	}
}

// inlineBox reports the box of an inline element laid out in lines, one
// fragment a line: not an atomic inline, which takes no fragments, nor a
// block whose fragments are its parts in the columns that cut it.
func inlineBox(b *box.Box) bool { return b.Kind == box.Element && len(b.Fragments) > 0 && !b.Broken }

// shown is the style b is painted with: its node's Shown, which holds
// running transitions' values, or for an anonymous box the nearest
// node's; its Style when no node has one, and for a viewport, whose node
// is the root element.
func shown(b *box.Box) *computed.Computed {
	if b.Kind == box.Viewport {
		return b.Style
	}
	for a := b; a != nil; a = a.Parent {
		if a.Node != nil {
			if s := dom.Data(a.Node).Shown; s != nil {
				return s
			}
			break
		}
	}
	return b.Style
}

// snap is r with its edges on device pixels, unless no Scale was given. Where what is drawn is
// transformed past the paint's base, a Document's zoom, they are those of the space it is drawn in,
// before the transform, as in Chrome: the pixels of the screen don't lie along r's edges there.
func (p *painter) snap(r geom.Rect) geom.Rect {
	if p.scale <= 0 {
		return r
	}

	x, y := p.onItsPixel(geom.V2(r.X, r.Y))
	right, foot := p.onItsPixel(geom.V2(r.X+r.W, r.Y+r.H))

	return geom.Rect{X: x, Y: y, W: right - x, H: foot - y}
}

// onItsPixel is at on the nearest pixel, of the screen or of the space drawn in (snap).
func (p *painter) onItsPixel(at geom.Vec2) (float32, float32) {
	if p.snapScale() <= 0 {
		return snapped(at.X, p.scale), snapped(at.Y, p.scale)
	}
	xf := p.s.Transform()

	return p.onPixel(at.X, xf.Origin.X), p.onPixel(at.Y, xf.Origin.Y)
}

// snapY is y on the nearest row of the pixels that snap puts edges on, as Chrome draws a line's
// glyphs on its baseline rounded so.
func (p *painter) snapY(y float32) float32 {
	if p.scale <= 0 {
		return y
	}
	_, y = p.onItsPixel(geom.V2(0, y))

	return y
}

// onPixel is v, on an axis the transform moves by origin, on the nearest
// device pixel.
func (p *painter) onPixel(v, origin float32) float32 {
	xf := p.s.Transform()
	// k is device pixels per point of the space the base draws into: the
	// window's, when the base is a Document's zoom.
	k := p.scale / xf.X.X
	return (float32(roundPixel(float64((v*xf.X.X+origin)*k)))/k - origin) / xf.X.X
}

// snapScale is how many device pixels a point of what is drawn takes, 0
// where snap leaves things as they are: under a transform past the base,
// the base moved by the shift of a part drawn again in a placed frame
// excepted, a move of whole device pixels, on which snapping lands as a
// whole paint's does.
func (p *painter) snapScale() float32 {
	xf := p.s.Transform()
	base := p.base
	base.Origin = base.Origin.Add(p.shift)
	if p.scale <= 0 || xf != base || xf.X.Y != 0 || xf.Y.X != 0 || xf.X.X <= 0 || xf.X.X != xf.Y.Y {
		return 0
	}
	return p.scale
}

func fade(c color.Color, alpha float32) color.Color { c.A *= alpha; return c }

// isBackdrop reports whether b is the box of an element's ::backdrop.
func isBackdrop(b *box.Box) bool {
	return b.Node != nil && dom.PseudoOf(b.Node) == dom.Backdrop
}

// backdropOf is the entry of the ::backdrop box of e, an element of the
// top layer, placed as its children are.
func backdropOf(e entry, scale float32) (entry, bool) {
	origin := e.at.Sub(e.b.Scroll)
	for _, c := range e.b.Children {
		if isBackdrop(c) {
			return entry{b: c, at: drawnAt(c, origin.Add(c.Pos), scale)}, true
		}
	}
	return entry{}, false
}

// gatherTop puts every box of the top layer under e into p.top, placed as
// collect places children, whatever its ancestors paint, but none under an
// element that skips its contents.
func (p *painter) gatherTop(e entry) {
	if skipsContents(e.b) {
		return
	}

	origin := e.at.Sub(p.scrollOf(e.b))
	for _, c := range e.b.Children {
		ce := entry{b: c, at: drawnAt(c, origin.Add(c.Pos), p.scale)}
		if !isBackdrop(c) && p.topLayer(c) {
			p.top = append(p.top, ce)
		}
		p.gatherTop(ce)
	}
}

// drawnAt is where the corner of b is drawn, which layout has at at: moved as stickySnap says, and
// on a whole pixel, at scale pixels a point, where b is made larger or smaller, turned or skewed, as
// Chrome puts a box there before it transforms it. One that is only moved keeps its part of a pixel.
func drawnAt(b *box.Box, at geom.Vec2, scale float32) geom.Vec2 {
	at = at.Add(stickySnap(b, scale))
	if scale <= 0 || !reshaped(b) {
		return at
	}

	return geom.V2(snapped(at.X, scale), snapped(at.Y, scale))
}

// reshaped reports whether b's transform does more than move it.
func reshaped(b *box.Box) bool {
	st := shown(b)
	if !b.Transformable() || !st.Transformed() {
		return false
	}
	t := st.TransformAt(geom.Vec2{}, b.Size)
	differ := func(a, b float32) bool { return abs(a-b) > turnNoise }

	return differ(t.X.X, 1) || differ(t.X.Y, 0) || differ(t.Y.X, 0) || differ(t.Y.Y, 1)
}

// turnNoise is how far a whole turn may come out from none, computed in floats.
const turnNoise = 1e-6

// stickySnap is how far b, moved by the viewport's scroll as a sticky or a
// fixed box, is drawn from where layout put it: the viewport's scroll is
// drawn snapped to device pixels (ScrollOf), so the move it gave b is
// too, and b lands where it did at a whole scroll. A box moved by
// another scroller's scroll, drawn unsnapped, moves unsnapped.
func stickySnap(b *box.Box, scale float32) geom.Vec2 {
	if b.Sticky == (geom.Vec2{}) || scale <= 0 || !movedByTheViewport(b) {
		return geom.Vec2{}
	}
	snappedMove := geom.V2(snapped(b.Sticky.X, scale), snapped(b.Sticky.Y, scale))

	return snappedMove.Sub(b.Sticky)
}

// movedByTheViewport reports whether the scroll that moves b is the
// viewport's: b is fixed or a ::backdrop, or sticky with no scroll
// container between it and the viewport.
func movedByTheViewport(b *box.Box) bool {
	if b.Style == nil {
		return false
	}
	if b.Style.Position == computed.FixedPosition || isBackdrop(b) {
		return true
	}
	if b.Style.Position != computed.Sticky {
		return false
	}
	for a := b.Parent; a != nil; a = a.Parent {
		if a.Kind == box.Viewport {
			return true
		}
		if a.Kind == box.Element && a.Style != nil && scrolls(a.Style) && a.Parent != nil && a.Parent.Kind != box.Viewport {
			return false
		}
	}
	return false
}

// shifted is the transform clip c is pushed under: its own, moved by the
// shift of a part drawn again in a placed frame when c scrolls with the
// page, which the viewport's clip and a clip made under the shift do not.
func (p *painter) shifted(c *clip) geom.Transform2D {
	xf := c.xf
	if p.shift == (geom.Vec2{}) || c.placed || c.by != nil && c.by.Kind == box.Viewport {
		return xf
	}
	xf.Origin = xf.Origin.Add(p.shift)

	return xf
}

// transform draws what follows under local over outer, a box's CSS
// transform, and notes a turn or a scale, which takes the box's glyphs
// off the pixel grid.
func (p *painter) transform(outer, local geom.Transform2D) {
	p.s.SetTransform(outer.Mul(local))
	if p.live != nil && (local.X != geom.V2(1, 0) || local.Y != geom.V2(0, 1)) {
		p.live.transformed = true
	}
}
