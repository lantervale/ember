package paint

import (
	"iter"
	"math"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/draw"
	textshape "github.com/lantervale/ember/internal/shape"
	"github.com/lantervale/ember/twod"
	"github.com/lantervale/ember/ui/internal/box"
)

//nolint:gochecknoglobals // fixed values every paint reads; Go has no constant colours, tables or shapes
var whole = geom.Rect{W: 1, H: 1}

// piece is one part of an element's border box: the whole box, or one
// line's fragment of a split inline, with the border edges it carries.
type piece struct {
	rect  geom.Rect
	edges box.Edges
}

// pieces are b's parts in the root's space, b's border box at at: one per
// part of an inline split over lines or by bidi, its left and right edges
// where its Ends say, else on the first and the last; one per column of a
// block columns cut, the top edge on the first and the bottom edge on the
// last, as Chrome slices it; else the box itself. Lines past a line-clamp's last are left out, the
// last shown with no right edge, as Chrome draws them.
// They go in p's scratch, valid until the next call.
func (p *painter) pieces(b *box.Box, at geom.Vec2) []piece {
	shown := len(b.Fragments) - b.Hidden
	if b.Hidden > 0 && shown <= 0 {
		p.scratch = p.scratch[:0]
		return p.scratch
	}
	if len(b.Fragments) <= 1 {
		s := framed(b)
		p.scratch = append(p.scratch[:0], piece{geom.Rect{X: at.X, Y: at.Y + b.Wrap.Top, W: s.X, H: s.Y}, b.Border})
		return p.scratch
	}
	out := slices.Grow(p.scratch[:0], shown)[:shown]
	p.scratch = out
	for i, f := range b.Fragments[:shown] {
		e := b.Border
		switch first, last := i == 0, i == len(b.Fragments)-1; {
		case b.Broken:
			if !first {
				e.Top = 0
			}
			if !last {
				e.Bottom = 0
			}
		case len(b.Ends) == len(b.Fragments):
			if b.Ends[i]&box.LeftEnd == 0 {
				e.Left = 0
			}
			if b.Ends[i]&box.RightEnd == 0 {
				e.Right = 0
			}
		default:
			if !first {
				e.Left = 0
			}
			if !last {
				e.Right = 0
			}
		}
		out[i] = piece{geom.Rect{X: at.X + f.X, Y: at.Y + f.Y, W: f.W, H: f.H}, e}
	}
	return out
}

// legendGap is where a fieldset's border stops for the legend set on it, in the root's
// space.
func legendGap(b *box.Box, at geom.Vec2) (geom.Rect, bool) {
	if b.Wrap.Top <= 0 || b.Node == nil || dom.TagOf(b.Node) != dom.Fieldset {
		return geom.Rect{}, false
	}
	for _, c := range b.Children {
		if c.Kind == box.Element && c.Node != nil && dom.TagOf(c.Node) == dom.Legend {
			return geom.Rect{X: at.X + c.Pos.X, Y: at.Y + c.Pos.Y, W: c.Size.X, H: c.Size.Y}, true
		}
	}
	return geom.Rect{}, false
}

// around is r without the columns of gap above gap's bottom: what is left of it, right
// of it and below it.
func around(r, gap geom.Rect) []geom.Rect {
	right, bottom := gap.X+gap.W, gap.Y+gap.H
	return []geom.Rect{
		{X: r.X, Y: r.Y, W: gap.X - r.X, H: r.H},
		{X: right, Y: r.Y, W: r.X + r.W - right, H: r.H},
		{X: gap.X, Y: bottom, W: gap.W, H: r.Y + r.H - bottom},
	}
}

// rowBackground paints a table row's background behind each of its own
// cells, over a cell's whole box when it spans rows, as Chrome paints
// rows (CSS 2.1 §17.5.1): a row below never paints over a cell spanning
// into it from above, and the gaps border-spacing leaves show what's
// under the row. A cell columns cut is painted behind each of its parts.
func (p *painter) rowBackground(row *box.Box, at geom.Vec2, paint cellPaint) {
	for _, cell := range row.Children {
		for _, r := range cellRects(cell, at.Add(cell.Pos)) {
			paint(p.snap(r), geom.Rect{})
		}
	}
}

// cellPaint paints what a table part shows behind one cell, or one part
// of a cell columns cut: the cell's rectangle in the root's space, and
// the box the part's picture is placed in, zero for the part's own box.
type cellPaint func(cell, place geom.Rect)

// cellRects are the border boxes of a table cell at at, in the root's
// space: its box, or its parts in the columns that cut it (Broken), each
// where the cut put it, since Pos and Size are then their union's.
func cellRects(cell *box.Box, at geom.Vec2) []geom.Rect {
	if !cell.Broken || len(cell.Fragments) == 0 {
		return []geom.Rect{{X: at.X, Y: at.Y, W: cell.Size.X, H: cell.Size.Y}}
	}
	out := make([]geom.Rect, 0, len(cell.Fragments))
	for _, f := range cell.Fragments {
		out = append(out, geom.Rect{X: at.X + f.X, Y: at.Y + f.Y, W: f.W, H: f.H})
	}

	return out
}

// groupBackground paints a row group's background behind the cells of
// its rows, as a row's.
func (p *painter) groupBackground(group *box.Box, at geom.Vec2, paint cellPaint) {
	for _, row := range group.Children {
		p.rowBackground(row, at.Add(row.Pos), paint)
	}
}

// columnBackground paints the background of a table's column, or of a
// group of them, behind what its cells have between its sides: the
// layer under the rows' (CSS 2.1 §17.5.1). at is the column's place. In
// a table columns cut, each cell's part is painted behind by the
// column's piece in the same column of the cut, the picture placed in
// that piece, as Chrome places it.
func (p *painter) columnBackground(col *box.Box, at geom.Vec2, paint cellPaint) {
	table, origin := col.Parent, at.Sub(col.Pos)
	if table != nil && table.Style != nil && table.Style.TablePart == computed.TableColumnGroup {
		table, origin = table.Parent, origin.Sub(table.Pos)
	}
	if table == nil {
		return
	}
	pieces := columnPieces(col, table, at, origin)
	cells := func(row *box.Box, rowAt geom.Vec2) {
		for _, cell := range row.Children {
			for _, part := range cellRects(cell, rowAt.Add(cell.Pos)) {
				for _, piece := range pieces {
					if behind := intersect(part, piece); behind.W > 0 && behind.H > 0 {
						paint(p.snap(behind), piece)
					}
				}
			}
		}
	}
	for _, k := range table.Children {
		switch partOf(k) {
		case computed.TableRowGroup, computed.TableHeaderGroup, computed.TableFooterGroup:
			for _, row := range k.Children {
				cells(row, origin.Add(k.Pos).Add(row.Pos))
			}
		case computed.TableRow, computed.NoTablePart:
			cells(k, origin.Add(k.Pos))
		case computed.TableCell, computed.TableColumn, computed.TableColumnGroup, computed.TableCaption:
		}
	}
}

// columnPieces are the pieces of a table's column col, at at, in the
// root's space: its box, or, for a table columns cut, its box in each
// part of the table (Fragments, at tableAt), cut to the flow that part
// holds and moved where the cut put the part, the column laid out as the
// table's first part's flow goes on. A piece holding none of the flow is
// left out.
func columnPieces(col, table *box.Box, at, tableAt geom.Vec2) []geom.Rect {
	if !table.Broken || len(table.Fragments) == 0 {
		return []geom.Rect{{X: at.X, Y: at.Y, W: col.Size.X, H: col.Size.Y}}
	}
	own := geom.Rect{X: at.X - tableAt.X, Y: at.Y - tableAt.Y, W: col.Size.X, H: col.Size.Y}
	vertical := table.Style != nil && table.Style.Mode.Vertical()
	fromRight := table.Style != nil && table.Style.Mode.BlockFromRight()
	first := table.Fragments[0]
	out := make([]geom.Rect, 0, len(table.Fragments))
	var advance float32
	for _, f := range table.Fragments {
		piece, held := columnPiece(own, first, f, advance, vertical, fromRight)
		if held {
			out = append(out, moved(piece, tableAt))
		}
		advance += blockExtent(f, vertical)
	}

	return out
}

// columnPiece is own, a column's box in its table's space, cut to the
// flow the table's part f holds, which begins advance past the flow's
// start, the first part's start edge, and moved where f stands. held is
// false where f holds none of the column.
func columnPiece(own, first, f geom.Rect, advance float32, vertical, fromRight bool) (geom.Rect, bool) {
	extent := blockExtent(f, vertical)
	from, to := advance, advance+extent
	colFrom, colTo := flowRange(own, first, vertical, fromRight)
	from, to = max(from, colFrom), min(to, colTo)
	if to <= from {
		return geom.Rect{}, false
	}
	switch {
	case vertical && fromRight:
		right := f.X + f.W - (from - advance)
		return geom.Rect{X: right - (to - from), Y: f.Y + own.Y - first.Y, W: to - from, H: own.H}, true
	case vertical:
		return geom.Rect{X: f.X + from - advance, Y: f.Y + own.Y - first.Y, W: to - from, H: own.H}, true
	default:
		return geom.Rect{X: f.X + own.X - first.X, Y: f.Y + from - advance, W: own.W, H: to - from}, true
	}
}

// flowRange is where own, a box laid out in the flow the table's first
// part, first, begins, starts and ends along the flow, from the flow's
// start; both in the table's space.
func flowRange(own, first geom.Rect, vertical, fromRight bool) (float32, float32) {
	switch {
	case vertical && fromRight:
		right := first.X + first.W
		return right - (own.X + own.W), right - own.X
	case vertical:
		return own.X - first.X, own.X - first.X + own.W
	default:
		return own.Y - first.Y, own.Y - first.Y + own.H
	}
}

// blockExtent is how much flow f holds: its height, its width in a
// vertical writing mode.
func blockExtent(f geom.Rect, vertical bool) float32 {
	if vertical {
		return f.W
	}
	return f.H
}

// hiddenEmpty reports a cell that empty-cells: hide leaves undrawn: its borders apart
// and nothing in it, white space aside; an element, even an empty one, is something.
func hiddenEmpty(b *box.Box, st *computed.Computed) bool {
	if !st.EmptyCellsHide || partOf(b) != computed.TableCell || sharesBorders(b) {
		return false
	}
	for _, c := range b.Children {
		if c.Kind != box.TextRun || len(c.Lines) > 0 {
			return false
		}
	}
	if b.Node == nil {
		return true
	}
	for c := range dom.ChildrenOf(b.Node) {
		if !c.IsText() {
			return false
		}
	}

	return true
}

// sharesBorders reports a table that collapses its borders, or a cell of one: the table
// draws them all, over its cells.
func sharesBorders(b *box.Box) bool {
	if b.Collapsed != nil {
		return true
	}
	if partOf(b) != computed.TableCell {
		return false
	}
	for a := b.Parent; a != nil && a.Style != nil; a = a.Parent {
		if a.Style.Table {
			return a.Collapsed != nil
		}
	}
	return false
}

// collapsedBorders draws the borders of a table that collapses them (CSS 2.1 §17.6.2):
// each edge of its grid once, in the style that won it. A groove or an outset is dark
// then light across its width, a ridge or an inset light then dark, a double two lines
// as a box's.
func (p *painter) collapsedBorders(e entry, alpha float32) {
	if len(e.b.Collapsed) == 0 || p.probing || !shown(e.b).Visible {
		return
	}
	for _, ed := range e.b.Collapsed {
		r := p.snap(geom.Rect{X: e.at.X + ed.Rect.X, Y: e.at.Y + ed.Rect.Y, W: ed.Rect.W, H: ed.Rect.H})
		c := fade(ed.Color, alpha)
		if r.W <= 0 || r.H <= 0 || c.A <= 0 {
			continue
		}
		switch ed.Style {
		case computed.BorderDashed, computed.BorderDotted:
			p.dashes(r, ed.Across, ed.Style == computed.BorderDotted, c)
		case computed.BorderDouble:
			w := r.W
			if ed.Across {
				w = r.H
			}
			outer, inner, ok := doubleCut(w, p.maskScale())
			if !ok {
				p.s.Rect(r, c)
				continue
			}
			a, b := r, r
			if ed.Across {
				a.H, b.Y, b.H = outer, r.Y+inner, r.H-inner
			} else {
				a.W, b.X, b.W = outer, r.X+inner, r.W-inner
			}
			p.s.Rect(a, c)
			p.s.Rect(b, c)
		case computed.BorderGroove, computed.BorderOutset, computed.BorderRidge, computed.BorderInset:
			first, second := shades(c)
			if ed.Style == computed.BorderRidge || ed.Style == computed.BorderInset {
				first, second = second, first
			}
			a, b := r, r
			if ed.Across {
				a.H = r.H / 2
				b.Y, b.H = r.Y+a.H, r.H-a.H
			} else {
				a.W = r.W / 2
				b.X, b.W = r.X+a.W, r.W-a.W
			}
			p.s.Rect(a, first)
			p.s.Rect(b, second)
		case computed.BorderNone, computed.BorderAuto, computed.BorderSolid:
			p.s.Rect(r, c)
		}
	}
}

// partOf is the part of a table b's element is shown as: none for an
// anonymous box, as the anonymous rows of a table are.
func partOf(b *box.Box) computed.TablePart {
	if b.Kind != box.Element || b.Style == nil {
		return computed.NoTablePart
	}
	return b.Style.TablePart
}

// background paints e's background colour, its row's for a table row,
// then its layers from the last to the first, over r rounded by radius
// with borders of edges: placed in strip, r itself but for a line of an
// inline, whose box is its lines end to end. A colour painted in the box
// and the layers over it share one clip to r, so those showing in all of
// it draw as one batch.
func (p *painter) background(e entry, r, strip geom.Rect, edges box.Edges, radius radii, st *computed.Computed,
	alpha float32) {
	b := e.b
	n := st.BackgroundLayers()
	if st.Background.A > 0 && !tracked(b) && !paintsCells(st) && st.HasBackgroundImage() {
		p.s.PushClip(r)
		defer p.s.PopClip()
	}
	var text *twod.Picture
	if clipsText(st) {
		text = p.textMask(e)
	}
	mixing := p.beginLayers(r, st)
	defer mixing.end()
	if st.Background.A > 0 && !tracked(b) {
		c := fade(st.Background, alpha)
		switch {
		case paintsCells(st):
			p.behindCellsIn(b, e.at, r, st, func(cell, _ geom.Rect) { p.fill(cell, radii{}, c) })
		case silhouetted(b, st):
			p.maskedFill(b, r, edges, radius, st, alpha)
		default:
			which := or(st.BackgroundLayer(n-1).Clip, computed.UnderBorder)
			clip, rounding := backgroundBox(b, r, edges, radius, which)
			p.throughText(text, which, func() { p.fill(clip, rounding, fade(st.Background, alpha)) })
		}
	}
	for i := n - 1; i >= 0; i-- {
		if l := st.BackgroundLayer(i); l.Image.Drawn() {
			layer := func() { p.backgroundLayer(b, r, strip, edges, radius, &l, st, alpha) }
			if paintsCells(st) && !tracked(b) {
				mixing.layer(l.Blend, func() {
					p.behindCellsIn(b, e.at, r, st, func(cell, place geom.Rect) {
						in, area := r, strip
						if place != (geom.Rect{}) {
							in, area = place, place
						}
						p.s.PushClip(cell)
						p.backgroundLayer(b, in, area, edges, radius, &l, st, alpha)
						p.s.PopClip()
					})
				})
				continue
			}
			mixing.layer(l.Blend, func() { p.throughText(text, l.Clip, layer) })
		}
	}
}

// behindCellsIn paints, with paint, what a table's row, row group, column
// or column group b, at at, shows behind each of its cells, drawing piece
// of b: all of them for a box in one piece, since a cell spanning rows
// reaches past its row's box; those within the piece for a box columns
// cut, each of whose pieces is drawn in turn, so a cell's part is painted
// once, with the piece of its column.
func (p *painter) behindCellsIn(b *box.Box, at geom.Vec2, piece geom.Rect, st *computed.Computed, paint cellPaint) {
	if !b.Broken {
		p.behindCells(b, at, st, paint)
		return
	}
	p.behindCells(b, at, st, func(cell, place geom.Rect) {
		if cell.Overlaps(piece) {
			paint(cell, place)
		}
	})
}

// moved is r moved by by.
func moved(r geom.Rect, by geom.Vec2) geom.Rect {
	return geom.Rect{X: r.X + by.X, Y: r.Y + by.Y, W: r.W, H: r.H}
}

// behindCells paints, with paint, what a table's row, row group, column or
// column group b, at at, shows behind each of its cells.
func (p *painter) behindCells(b *box.Box, at geom.Vec2, st *computed.Computed, paint cellPaint) {
	switch st.TablePart {
	case computed.TableRow:
		p.rowBackground(b, at, paint)
	case computed.TableRowGroup, computed.TableHeaderGroup, computed.TableFooterGroup:
		p.groupBackground(b, at, paint)
	case computed.TableColumn, computed.TableColumnGroup:
		p.columnBackground(b, at, paint)
	case computed.NoTablePart, computed.TableCell, computed.TableCaption:
	}
}

// paintsCells reports whether st's element paints its background colour
// behind its cells, out of its own box: a table's row, row group, column
// or column group.
func paintsCells(st *computed.Computed) bool {
	switch st.TablePart {
	case computed.TableRow, computed.TableRowGroup, computed.TableHeaderGroup, computed.TableFooterGroup,
		computed.TableColumn,
		computed.TableColumnGroup:
		return true
	case computed.NoTablePart, computed.TableCell, computed.TableCaption:
	}
	return false
}

// backgroundLayer paints l, a layer of b's background, as background does.
func (p *painter) backgroundLayer(b *box.Box, r, strip geom.Rect, edges box.Edges, radius radii,
	l *computed.BackgroundLayer, st *computed.Computed, alpha float32) {
	view, rounding := backgroundBox(b, r, edges, radius, or(l.Clip, computed.UnderBorder))
	area, _ := backgroundBox(b, strip, edges, radius, or(l.Origin, computed.UnderPadding))
	if strip != r {
		area, _ = backgroundBox(b, strip, b.Border, radius, or(l.Origin, computed.UnderPadding))
	}
	switch l.Attachment {
	case computed.AttachFixed:
		if !transformed(b) {
			area = p.window
			p.drewFixed()
		}
	case computed.AttachLocal:
		pad := inside(r, edges)
		view = intersect(view, pad)
		area.X, area.Y = area.X-b.Scroll.X, area.Y-b.Scroll.Y
		area.W, area.H = area.W+max(b.Content.X-pad.W, 0), area.H+max(b.Content.Y-pad.H, 0)
	case computed.AttachScroll:
	}
	p.backgroundImage(view, area, rounding, l, st, alpha)
}

// transformed reports whether b or a box round it is turned, moved or
// scaled by its style, where Chrome places a fixed background in b's box
// as a scrolling one.
func transformed(b *box.Box) bool {
	for ; b != nil; b = b.Parent {
		if st := shown(b); b.Kind == box.Element && st != nil && st.Transformed() {
			return true
		}
	}
	return false
}

func or(b, initial computed.BackgroundBox) computed.BackgroundBox {
	if b == computed.InitialBox {
		return initial
	}
	return b
}

// backgroundBox is the box of b, whose border box is r with borders of
// edges and corners of radius, that which names, and its corners.
func backgroundBox(
	b *box.Box, r geom.Rect, edges box.Edges, radius radii, which computed.BackgroundBox,
) (geom.Rect, radii) {
	switch which {
	case computed.UnderPadding:
		return inside(r, edges), radius.inside(edges)
	case computed.UnderContent:
		in := box.Edges{
			Top: edges.Top + b.Padding.Top, Right: edges.Right + b.Padding.Right,
			Bottom: edges.Bottom + b.Padding.Bottom, Left: edges.Left + b.Padding.Left,
		}
		return inside(r, in), radius.inside(in)
	case computed.InitialBox, computed.UnderBorder, computed.FillBox, computed.StrokeBox, computed.ViewBox,
		computed.NoClip,
		computed.UnderText:
	}
	return r, radius
}

// clonesPieces reports an inline element over several lines each of whose pieces is decorated as a
// box of its own, box-decoration-break: clone.
func clonesPieces(b *box.Box, st *computed.Computed) bool {
	return st.ClonesDecoration && !b.Broken && len(b.Fragments) > 1
}

// slicedWidth is how wide the pieces ps of b are end to end, where the lines of an inline are slices of
// one box that its background's picture is placed in, 0 where each piece is placed in itself.
func slicedWidth(b *box.Box, st *computed.Computed, ps []piece) float32 {
	if len(ps) <= 1 || b.Broken || clonesPieces(b, st) {
		return 0
	}

	var total float32
	for _, pc := range ps {
		total += pc.rect.W
	}

	return total
}

// decoratedSize is the size of the box that the corners of pc, a piece of b, are of.
func decoratedSize(b *box.Box, st *computed.Computed, pc piece) geom.Vec2 {
	if clonesPieces(b, st) {
		return geom.V2(pc.rect.W, pc.rect.H)
	}

	return framed(b)
}

// pieceRadii are the corners of a piece of b, size that of the box they are of: the pieces of one
// sliced box are square.
func pieceRadii(b *box.Box, st *computed.Computed, size geom.Vec2) radii {
	if len(b.Fragments) > 1 && !clonesPieces(b, st) {
		return radii{}
	}

	return radiiOf(st, size)
}

// decorate paints an element's shadows, background and border, on each
// of its pieces; a sliced inline's are square.
func (p *painter) decorate(e entry, alpha float32) {
	b, st := e.b, shown(e.b)
	if b.Kind == box.Viewport && p.probing {
		// The whole viewport takes the pointer, as a browser's canvas does
		// for the root element, so the wheel scrolls the page from anywhere.
		p.probed(b, geom.Rect{X: e.at.X, Y: e.at.Y, W: b.Size.X, H: b.Size.Y})
		return
	}
	if b.Kind != box.Element || !st.Visible || p.culled(e, inkOf(e, st)) {
		return
	}
	ps := p.pieces(b, e.at)
	if p.probing {
		for _, pc := range ps {
			p.probed(b, p.snap(pc.rect))
		}
		return
	}
	if hiddenEmpty(b, st) {
		return
	}
	total, laid := slicedWidth(b, st, ps), float32(0)
	for _, pc := range ps {
		r := p.snap(pc.rect)
		size := decoratedSize(b, st, pc)
		radius := pieceRadii(b, st, size)
		for i := len(st.Shadows) - 1; i >= 0; i-- {
			if sh := st.Shadows[i]; !sh.Inset {
				grown := shadowRadii(st, size, radius, sh.Spread)
				p.shadow(r, radius, grown, sh, alpha)
			}
		}
		if b != p.canvas {
			strip := r
			if total > 0 {
				strip = geom.Rect{X: r.X - laid, Y: r.Y, W: total, H: r.H}
				laid += pc.rect.W
			}
			p.background(e, r, strip, pc.edges, radius, st, alpha)
		}
		for i := len(st.Shadows) - 1; i >= 0; i-- {
			if sh := st.Shadows[i]; sh.Inset {
				p.insetShadow(inside(r, pc.edges), radius.inside(pc.edges), sh, alpha)
			}
		}
		out := outsets(st.BorderImageOutset, st.Border)
		grown := p.snap(geom.Rect{X: r.X - out.Left, Y: r.Y - out.Top, W: r.W + out.Left + out.Right,
			H: r.H + out.Top + out.Bottom})
		if tex, k := p.borderImage(st.BorderImage, st, grown); tex != nil {
			slice := slicePixels(st.BorderImage.Slice, tex, k)
			widths := imageWidths(grown, st.BorderImageWidth, st.Border, slicePoints(slice, k))
			if st.BorderImage.Source != "" && p.shapes(st.BorderImage.Source) == nil {
				p.drew(st.BorderImage.Source, tex, st, borderShown(grown, tex.Size(), slice, widths))
			}
			p.picture(grown, tex, slice, widths, st.BorderImageRepeat, st.BorderImage.Fill, alpha)
		} else if gap, ok := legendGap(b, e.at); ok {
			for _, clip := range around(r, p.snap(gap)) {
				p.s.PushClip(clip)
				p.border(r, pc.edges, radius, st, alpha)
				p.s.PopClip()
			}
		} else if !sharesBorders(b) {
			p.border(r, pc.edges, radius, st, alpha)
		}
	}
	p.columnRules(e, st, alpha)
	p.selection(e, alpha)
}

// columnRules draws a multi-column container's column-rule in the middle
// of each gap between two columns holding content, as high as the
// columns, row by row, as a border of its style would be drawn.
func (p *painter) columnRules(e entry, st *computed.Computed, alpha float32) {
	c := e.b.Columns
	w := st.ColumnRuleWidth
	if c == nil || st.ColumnRuleStyle == computed.BorderNone || w <= 0 {
		return
	}
	rule := computed.Blank()
	rule.BorderStyle.Left, rule.BorderColor.Left = st.ColumnRuleStyle, st.ColumnRuleColor
	switch st.ColumnRuleStyle {
	case computed.BorderInset:
		rule.BorderStyle.Left = computed.BorderRidge
	case computed.BorderOutset:
		rule.BorderStyle.Left = computed.BorderGroove
	case computed.BorderNone, computed.BorderAuto, computed.BorderSolid, computed.BorderDashed, computed.BorderDotted,
		computed.BorderGroove,
		computed.BorderRidge, computed.BorderDouble:
	}
	b := e.b
	left, top := e.at.X+b.Border.Left+b.Padding.Left, e.at.Y+b.Border.Top+b.Padding.Top
	right := e.at.X + b.Size.X - b.Border.Right - b.Padding.Right
	for _, r := range c.Rows {
		for k := 1; k < r.Count; k++ {
			x := left + float32(k)*(c.Width+c.Gap) - (c.Gap+w)/2
			if st.Dir == computed.RTL {
				x = right - float32(k)*(c.Width+c.Gap) + (c.Gap-w)/2
			}
			p.border(p.snap(geom.Rect{X: x, Y: top + r.Top, W: w, H: r.Height}), box.Edges{Left: w}, radii{}, rule, alpha)
		}
	}
}

// find is img's texture through Images, its pixelated copy when st's
// image-rendering says so.
func (p *painter) find(img computed.Image, st *computed.Computed) *twod.Texture {
	if img.Source == "" {
		return nil
	}
	if v := p.shapes(img.Source); v != nil {
		w, h := pixels(v.Intrinsic().Natural(geom.V2(defaultWidth, defaultHeight)), 1)
		return v.Texture(w, h, 1)
	}
	if p.image == nil {
		return nil
	}
	tex := p.image(img.Source)
	if tex != nil && st.ImageOrientation == computed.OrientNone && p.orientation != nil {
		tex = stored(tex, p.orientation(img.Source))
	}
	if tex == nil || st.ImageRendering != computed.RenderPixelated {
		return tex
	}
	return pixelated(tex)
}

// borderImage is img's picture, a border image of st over area, and how
// many of its pixels make one of the picture's own: a picture of shapes
// is drawn at the screen's density, as Chrome rasterises it, its slices
// scaled to match, and a gradient, which has no size of its own, at the
// area's size (gradientPicture).
func (p *painter) borderImage(img computed.Image, st *computed.Computed, area geom.Rect) (*twod.Texture, float32) {
	if img.Source == "" && img.Gradient != nil {
		return gradientPicture(img.Gradient, geom.V2(area.W, area.H), max(p.scale, 1))
	}
	v := p.shapes(img.Source)
	if v == nil {
		return p.find(img, st), img.Scale()
	}
	asked := v.Intrinsic().Natural(geom.V2(defaultWidth, defaultHeight))
	natural := asked.Scale(1 / img.Scale())
	tex := p.drawn(v, natural)
	if tex == nil || natural.X <= 0 {
		return nil, 1
	}
	return tex, tex.Size().X / natural.X
}

// scaled is what a picture of shapes asks for where density of its pixels
// make one point: its lengths divided, its proportions kept.
func scaled(in box.Intrinsic, density float32) box.Intrinsic {
	in.Width /= density
	in.Height /= density

	return in
}

// defaultWidth and defaultHeight are the size CSS gives a picture that
// asks for none where no area sizes it.
const defaultWidth, defaultHeight = 300, 150

// shapes is the picture of shapes name names, nil for any other.
func (p *painter) shapes(name string) Vector {
	if name == "" || p.vector == nil {
		return nil
	}
	return p.vector(name)
}

// drawn is v's texture for a box of size points: as many device pixels
// as the box takes, so the picture is drawn once, at the size it shows.
func (p *painter) drawn(v Vector, size geom.Vec2) *twod.Texture {
	scale := p.scale
	if scale <= 0 {
		scale = 1
	}
	w, h := pixels(size, scale)
	return v.Texture(w, h, scale)
}

// pixels is size points in whole pixels at scale pixels a point, never
// under one.
func pixels(size geom.Vec2, scale float32) (int, int) {
	side := func(v float32) int { return max(int(math.Round(float64(v*scale))), 1) }
	return side(size.X), side(size.Y)
}

// inside is r less edges: a border box's padding box.
func inside(r geom.Rect, e box.Edges) geom.Rect {
	return geom.Rect{X: r.X + e.Left, Y: r.Y + e.Top, W: r.W - e.Horizontal(), H: r.H - e.Vertical()}
}

// maxTiles bounds how many copies of a repeated image are drawn one by
// one, so a tiny image over a big box can't flood the draw list: a
// picture with more is drawn once, repeating (repeated).
const maxTiles = 4096

// backgroundImage draws l's picture, a picture or a gradient, at its
// background-size in area, the padding box rounded by radius: placed by
// background-position, tiled from there as background-repeat says,
// clipped to view. view is area but for the canvas of a viewport that
// scrolls, whose image is placed in the root element's box and tiles over
// the canvas.
func (p *painter) backgroundImage(view, area geom.Rect, radius radii, l *computed.BackgroundLayer,
	st *computed.Computed,
	alpha float32) {
	if len(l.Image.Filters) > 0 {
		p.filteredLayer(view, area, radius, l, st, alpha)
		return
	}
	if len(l.Image.Fades) > 0 {
		p.crossFade(view, area, radius, l, st, alpha)
		return
	}
	p.tiled(view, area, radius, l, st, alpha, fade(color.White, alpha), false)
}

// layerGradient is the gradient l draws: its own, or an image()'s
// fallback colour while its picture is not there; nil for a picture.
func (p *painter) layerGradient(l *computed.BackgroundLayer, st *computed.Computed) *computed.Gradient {
	if l.Image.Gradient != nil {
		return l.Image.Gradient
	}
	if l.Image.Fallback == nil || p.shapes(l.Image.Source) != nil || p.find(l.Image, st) != nil {
		return nil
	}
	return l.Image.Fallback
}

// tiled draws l's picture tinted by tint, as its shape alone when shape
// is set: its alpha, whatever its colours. st is its element's style.
func (p *painter) tiled(view, area geom.Rect, radius radii, l *computed.BackgroundLayer, st *computed.Computed,
	alpha float32, tint color.Color, shape bool) {
	g := p.layerGradient(l, st)
	var tex *twod.Texture
	var natural box.Intrinsic
	vec := p.shapes(l.Image.Source)
	switch {
	case g != nil:
	case vec != nil:
		natural = scaled(vec.Intrinsic(), l.Image.Scale())
	default:
		if tex = p.find(l.Image, st); tex == nil {
			return
		}
		if natural = box.Sized(tex.Size().Scale(1 / l.Image.Scale())); natural.Ratio <= 0 {
			return
		}
	}
	if area.W <= 0 || area.H <= 0 || view.W <= 0 || view.H <= 0 {
		return
	}
	at, ok := p.placeTiles(l, natural, area)
	if !ok {
		return
	}
	first, rep, gap := at.first, at.rep, at.gap
	if g != nil && first == area && view == area {
		p.gradient(area, radius, g, alpha)
		return
	}
	first = p.snapped(first, area, rep)
	alone := rep == computed.NoRepeat
	if vec != nil && alone && !shape && p.backgroundInTiles(vec, first, view, radius, tint) {
		return
	}
	switch {
	case vec != nil:
		if tex = p.drawn(vec, geom.V2(first.W, first.H)); tex == nil {
			return
		}
	case g == nil:
		p.drew(l.Image.Source, tex, st, geom.V2(first.W, first.H))
	}
	p.clipTo(view, radius, alone && insideAll(corners(first), view, radius))
	defer p.s.PopClip()
	if shape {
		tex = silhouette(tex)
	}
	// Turned or skewed, tiles reach a point past the view for its clip to
	// anti-alias their edges; a picture alone smooths its own.
	grid := tilesOver(grow(view, p.slant()), first, rep, gap)
	if g == nil && gap == (geom.Vec2{}) && grid.count() > maxTiles {
		p.repeated(grid, tex, tint)
		return
	}
	grid.each(func(tile geom.Rect) {
		switch {
		case g != nil:
			p.gradientIn(tile, radii{}, g, alpha, 0)
		case alone:
			p.s.SmoothImage(tile, tex, texels(tex), tint)
		default:
			p.s.Image(tile, tex, texels(tex), tint)
		}
	})
}

// clipTo cuts to view, its corners rounded unless inside says that what is drawn stays clear of them.
func (p *painter) clipTo(view geom.Rect, radius radii, inside bool) {
	if radius.zero() || inside {
		p.s.PushClip(view)
		return
	}

	p.s.PushClipRounded(view, radius)
}

// tilePlace is where a background's picture goes in its area: its first
// copy, how it repeats from there and the room left between its copies.
type tilePlace struct {
	first geom.Rect
	rep   computed.BackgroundRepeat
	gap   geom.Vec2
}

// placeTiles places l's picture, which asks to be sized by natural, in
// area; false when its size is nothing.
func (p *painter) placeTiles(l *computed.BackgroundLayer, natural box.Intrinsic, area geom.Rect) (tilePlace, bool) {
	size := tileSize(l.Size, natural, geom.V2(area.W, area.H), p.snapScale())
	if size.X <= 0 || size.Y <= 0 {
		return tilePlace{}, false
	}

	at := tilePlace{rep: l.Repeat}
	size = roundTile(size, at.rep, l.Size, area)
	pos := l.Position
	at.first = geom.Rect{
		X: place(pos.X, pos.FromRight, area.X, area.W, size.X),
		Y: place(pos.Y, pos.FromBottom, area.Y, area.H, size.Y),
		W: size.X, H: size.Y,
	}
	at.gap.X, at.rep.X, at.first.X = spaceTiles(at.rep.X, area.X, area.W, at.first.X, size.X)
	at.gap.Y, at.rep.Y, at.first.Y = spaceTiles(at.rep.Y, area.Y, area.H, at.first.Y, size.Y)

	return at, true
}

// repeated draws every copy of tex over grid in one draw: a copy of tex
// that repeats, read once a tile over the span of the copies, so a
// picture of a pixel fills a box of any size.
func (p *painter) repeated(grid tiling, tex *twod.Texture, tint color.Color) {
	wrap := repeating(tex)
	nudge := texels(wrap)
	uv := grid.uv()
	uv.X += nudge.X
	uv.Y += nudge.Y

	p.s.Image(grid.span(), wrap, uv, tint)
}

// snapped is first, the placed copy of a background image in area, on the
// device pixels Chrome puts it on: along an axis it doesn't repeat on,
// one placed at or after the area's start starts on a pixel; one that
// doesn't repeat at all also ends on the pixel nearest its length from
// there. One starting before the area, or repeating, keeps its place.
func (p *painter) snapped(first, area geom.Rect, rep computed.BackgroundRepeat) geom.Rect {
	at := p.snap(first)
	if rep == computed.NoRepeat {
		at = p.snap(geom.Rect{X: at.X, Y: at.Y, W: first.W, H: first.H})
	} else {
		at.W, at.H = first.W, first.H
	}
	if rep.X == computed.TileNoRepeat && first.X >= area.X {
		first.X, first.W = at.X, at.W
	}
	if rep.Y == computed.TileNoRepeat && first.Y >= area.Y {
		first.Y, first.H = at.Y, at.H
	}

	return first
}

// roundTile is size made a whole number of copies of the area along each
// axis rep rounds, the nearest; when one axis alone is, the other side
// follows to keep the tile's proportions unless background-size bs gives
// it.
func roundTile(size geom.Vec2, rep computed.BackgroundRepeat, bs computed.BackgroundSize, area geom.Rect) geom.Vec2 {
	whole := func(extent, tile float32) float32 {
		return extent / max(float32(math.Round(float64(extent/tile))), 1)
	}
	out := size
	if rep.X == computed.TileRound {
		out.X = whole(area.W, size.X)
	}
	if rep.Y == computed.TileRound {
		out.Y = whole(area.H, size.Y)
	}
	scaled := bs.Scale != computed.ScaleNone
	switch {
	case rep.X == computed.TileRound && rep.Y != computed.TileRound && (scaled || bs.Height.Kind == computed.Auto):
		out.Y = size.Y * out.X / size.X
	case rep.Y == computed.TileRound && rep.X != computed.TileRound && (scaled || bs.Width.Kind == computed.Auto):
		out.X = size.X * out.Y / size.Y
	}
	return out
}

// spaceTiles lays copies of a tile along an axis of an area from origin of
// length extent as tiling t says, the first placed at start: for space,
// as many as fit whole, the first and the last at its ends, and it
// returns the room left between them, the tiling and the first's start;
// with fewer than two the picture is placed alone, as by no-repeat. Any
// other tiling is returned as it is.
func spaceTiles(t computed.Tiling, origin, extent, start, tile float32) (float32, computed.Tiling, float32) {
	if t != computed.TileSpace {
		return 0, t, start
	}
	n := float32(math.Floor(float64(extent / tile)))
	if n < 2 {
		return 0, computed.TileNoRepeat, start
	}
	return (extent - n*tile) / (n - 1), computed.TileSpace, origin
}

// tileSize is the size a background image is drawn at in a padding box
// of size area, as background-size gives it. natural is what the picture
// asks to be sized by: its size and proportions for one of pixels,
// nothing for a gradient, any of a width, a height and proportions for
// one drawn from shapes. A side it doesn't ask for comes from the other
// through its proportions, else is the area's; with proportions alone
// auto is contain, and with nothing cover and contain are the area.
// Chrome rounds the side contain scales to a whole device pixel, px to a
// point, and so does this when px is known.
func tileSize(bs computed.BackgroundSize, natural box.Intrinsic, area geom.Vec2, px float32) geom.Vec2 {
	whole := func(v float32) float32 {
		if px <= 0 {
			return v
		}
		return max(float32(math.Round(float64(v*px))), 1) / px
	}
	shape := natural.Proportions()
	contain := func(scale computed.BackgroundScale) geom.Vec2 {
		kx, ky := area.X/shape.X, area.Y/shape.Y
		if (kx < ky) == (scale == computed.ScaleContain) {
			h := shape.Y * kx
			if scale == computed.ScaleContain {
				h = whole(h)
			}
			return geom.V2(area.X, h)
		}
		w := shape.X * ky
		if scale == computed.ScaleContain {
			w = whole(w)
		}
		return geom.V2(w, area.Y)
	}
	shaped := shape.X > 0 && shape.Y > 0
	switch bs.Scale {
	case computed.ScaleCover, computed.ScaleContain:
		if !shaped {
			return area
		}
		return contain(bs.Scale)
	case computed.ScaleNone:
	}
	w, fixedW := bs.Width.Resolve(area.X)
	h, fixedH := bs.Height.Resolve(area.Y)
	w, h = max(w, 0), max(h, 0)
	switch {
	case fixedW && fixedH:
	case fixedW && shaped:
		h = shape.Y * w / shape.X
	case fixedW:
		h = natural.Natural(area).Y
	case fixedH && shaped:
		w = shape.X * h / shape.Y
	case fixedH:
		w = natural.Natural(area).X
	case shaped && natural.Width <= 0 && natural.Height <= 0:
		return contain(computed.ScaleContain)
	default:
		return natural.Natural(area)
	}
	return geom.V2(w, h)
}

// corners are r's four corners.
func corners(r geom.Rect) []geom.Vec2 {
	return []geom.Vec2{{X: r.X, Y: r.Y}, {X: r.X + r.W, Y: r.Y}, {X: r.X + r.W, Y: r.Y + r.H}, {X: r.X, Y: r.Y + r.H}}
}

// tiling is where the copies of a background image go over a view: the
// first and its copies before and after, step apart, along the axes it
// repeats on, from x0, y0 to x1, y1.
type tiling struct {
	first          geom.Rect
	step           geom.Vec2
	x0, y0, x1, y1 float32
}

// tilesOver is how the background image first tiles view: alone when rep
// doesn't repeat, else it and its copies before and after, gap apart,
// along the axes rep repeats.
func tilesOver(view, first geom.Rect, rep computed.BackgroundRepeat, gap geom.Vec2) tiling {
	t := tiling{
		first: first,
		step:  geom.V2(first.W+gap.X, first.H+gap.Y),
		x0:    first.X,
		y0:    first.Y,
		x1:    first.X + first.W,
		y1:    first.Y + first.H,
	}
	if rep.X != computed.TileNoRepeat {
		t.x0 = first.X - float32(math.Ceil(float64((first.X-view.X-seam)/t.step.X)))*t.step.X
		t.x1 = view.X + view.W
	}
	if rep.Y != computed.TileNoRepeat {
		t.y0 = first.Y - float32(math.Ceil(float64((first.Y-view.Y-seam)/t.step.Y)))*t.step.Y
		t.y1 = view.Y + view.H
	}

	return t
}

// across and down are how many copies the tiling has along each axis.
func (t tiling) across() int { return copies(t.x0, t.x1, t.step.X) }
func (t tiling) down() int   { return copies(t.y0, t.y1, t.step.Y) }

// copies is how many copies step apart start from at before end, less
// seam.
func copies(at, end, step float32) int {
	if end-seam <= at || step <= 0 {
		return 0
	}

	return int(math.Ceil(float64((end - seam - at) / step)))
}

// count is how many copies the tiling draws.
func (t tiling) count() int { return t.across() * t.down() }

// each calls draw with each copy, across then down, up to maxTiles.
func (t tiling) each(draw func(tile geom.Rect)) {
	n := 0
	for j := range t.down() {
		for i := range t.across() {
			if n++; n > maxTiles {
				return
			}
			draw(geom.Rect{
				X: t.x0 + float32(i)*t.step.X,
				Y: t.y0 + float32(j)*t.step.Y,
				W: t.first.W,
				H: t.first.H,
			})
		}
	}
}

// span is the rectangle the copies cover.
func (t tiling) span() geom.Rect {
	return geom.Rect{X: t.x0, Y: t.y0, W: t.x1 - t.x0, H: t.y1 - t.y0}
}

// uv is the part of a repeating picture seen over span, in copies: one
// copy a tile, the first at 0..1.
func (t tiling) uv() geom.Rect {
	return geom.Rect{
		X: (t.x0 - t.first.X) / t.first.W,
		Y: (t.y0 - t.first.Y) / t.first.H,
		W: (t.x1 - t.x0) / t.first.W,
		H: (t.y1 - t.y0) / t.first.H,
	}
}

// seam is how far short of a view's end a tile may start and not be
// drawn: the rounding a tile size that divides its area leaves.
const seam = 1e-3

// place is where an image of length img starts along an area from origin
// of length extent, at l from the start, or from the end when fromEnd: a
// percentage puts the image's point at the area's point.
func place(l computed.Length, fromEnd bool, origin, extent, img float32) float32 {
	off := l.At(extent - img)
	if fromEnd {
		return origin + extent - img - off
	}
	return origin + off
}

// slicePixels is a border image's slice in tex's pixels: a percentage of
// the picture's height or width, a number k pixels. A slice of 100% all
// round is the whole picture, said as no slice (picture).
func slicePixels(s computed.Sides[computed.ImageSlice], tex *twod.Texture, k float32) computed.Sides[float32] {
	if s == computed.WholeSlice() {
		return computed.Sides[float32]{}
	}
	size := tex.Size()
	side := func(sl computed.ImageSlice, extent float32) float32 {
		if sl.Pct {
			return sl.V * extent / 100
		}
		return sl.V * k
	}
	return computed.Sides[float32]{
		Top:    side(s.Top, size.Y),
		Right:  side(s.Right, size.X),
		Bottom: side(s.Bottom, size.Y),
		Left:   side(s.Left, size.X),
	}
}

// slicePoints is a slice in a picture's pixels in points, k pixels a
// point: what border-image-width auto takes.
func slicePoints(px computed.Sides[float32], k float32) computed.Sides[float32] {
	if k <= 0 {
		return px
	}
	return computed.Sides[float32]{Top: px.Top / k, Right: px.Right / k, Bottom: px.Bottom / k, Left: px.Left / k}
}

// picture stretches tex over r, or when slice is set draws it cut by
// slice, its sides widths thick, its edges and centre laid by repeat.
func (p *painter) picture(
	r geom.Rect, tex *twod.Texture, slice, widths computed.Sides[float32], repeat [2]computed.ImageRepeat, fill bool,
	alpha float32,
) {
	tint := fade(color.White, alpha)
	if slice == (computed.Sides[float32]{}) {
		p.s.SmoothImage(r, tex, whole, tint)
		return
	}
	p.ninePatch(r, tex, slice, widths, repeat, tint, fill)
}

// imageWidths is how thick a border image's sides are drawn over r, as
// border-image-width w gives them: times the border's width, a length, a
// share of r's side, or the slice's own size. When two opposite sides
// would overlap, all four shrink by the same factor until they meet.
func imageWidths(
	r geom.Rect, w computed.Sides[computed.ImageWidth], border, slice computed.Sides[float32],
) computed.Sides[float32] {
	side := func(iw computed.ImageWidth, b, s, extent float32) float32 {
		switch iw.Kind {
		case computed.WidthLength:
			return iw.V
		case computed.WidthPercent:
			return iw.V * extent / 100
		case computed.WidthMixed:
			return max(iw.V+iw.Pct*extent/100, 0)
		case computed.WidthAuto:
			return s
		case computed.WidthTimes:
		}
		return iw.V * b
	}
	out := computed.Sides[float32]{
		Top:    side(w.Top, border.Top, slice.Top, r.H),
		Right:  side(w.Right, border.Right, slice.Right, r.W),
		Bottom: side(w.Bottom, border.Bottom, slice.Bottom, r.H),
		Left:   side(w.Left, border.Left, slice.Left, r.W),
	}
	f := float32(1)
	if across := out.Left + out.Right; across > 0 {
		f = min(f, r.W/across)
	}
	if down := out.Top + out.Bottom; down > 0 {
		f = min(f, r.H/down)
	}
	if f < 1 {
		out = computed.Sides[float32]{Top: out.Top * f, Right: out.Right * f, Bottom: out.Bottom * f, Left: out.Left * f}
	}
	return out
}

func (p *painter) fill(r geom.Rect, radius radii, c color.Color) {
	switch {
	case radius.zero():
		p.s.Rect(r, c)
	case radius.uniform():
		p.s.RoundRect(r, radius[0], c)
	default:
		p.s.RoundRectCorners(r, radius, c)
	}
}

// shadow paints an outer box-shadow: the box moved by its offset and
// grown by its spread, sharp, or blurred as CSS blurs it, a Gaussian of
// sigma half the blur on a mesh three sigmas round it; either way
// clipped to outside the border box r, as CSS draws it, so a
// translucent box never shows its own shadow.
func (p *painter) shadow(r geom.Rect, radius, grown radii, sh computed.Shadow, alpha float32) {
	c := fade(sh.Color, alpha)
	if c.A <= 0 {
		return
	}
	s := geom.Rect{X: r.X + sh.X - sh.Spread, Y: r.Y + sh.Y - sh.Spread, W: r.W + 2*sh.Spread, H: r.H + 2*sh.Spread}
	if sh.Blur <= 0 {
		if radius.zero() {
			for _, part := range outside(s, r) {
				p.s.Rect(part, c)
			}
			return
		}
		p.fill(s, grown, c)
		return
	}
	m := shadowMesh(shadowKey{
		size: geom.V2(s.W, s.H), rounding: grown, shadow: computed.Shadow{Blur: sh.Blur}, color: c, outer: true,
		box: geom.Rect{X: r.X - s.X, Y: r.Y - s.Y, W: r.W, H: r.H}, boxRounding: radius,
	})
	xf := p.s.Transform()
	p.s.SetTransform(xf.Mul(geom.Transform2D{X: geom.V2(1, 0), Y: geom.V2(0, 1), Origin: geom.V2(s.X, s.Y)}))
	p.s.TrianglesColored(m.points, m.colors, m.indices)
	p.s.SetTransform(xf)
}

// outside is what of a lies outside b, in up to four rectangles: the
// bands above and below b, then those beside it.
func outside(a, b geom.Rect) []geom.Rect {
	ix0, iy0 := max(a.X, b.X), max(a.Y, b.Y)
	ix1, iy1 := min(a.X+a.W, b.X+b.W), min(a.Y+a.H, b.Y+b.H)
	if ix1 <= ix0 || iy1 <= iy0 {
		return []geom.Rect{a}
	}
	var out []geom.Rect
	for _, r := range []geom.Rect{
		{X: a.X, Y: a.Y, W: a.W, H: iy0 - a.Y},
		{X: a.X, Y: iy1, W: a.W, H: a.Y + a.H - iy1},
		{X: a.X, Y: iy0, W: ix0 - a.X, H: iy1 - iy0},
		{X: ix1, Y: iy0, W: a.X + a.W - ix1, H: iy1 - iy0},
	} {
		if r.W > 0 && r.H > 0 {
			out = append(out, r)
		}
	}
	return out
}

// gridMesh is a mesh over the grid of xs by ys, each point c with alpha
// times its colour's.
func gridMesh(xs, ys []float32, c color.Color, alpha func(x, y float32) float32) *mesh {
	m := &mesh{points: make([]geom.Vec2, 0, len(xs)*len(ys)), colors: make([]color.Color, 0, len(xs)*len(ys))}
	for _, y := range ys {
		for _, x := range xs {
			k := c
			k.A = c.A * alpha(x, y)
			m.points, m.colors = append(m.points, geom.V2(x, y)), append(m.colors, k)
		}
	}
	n := len(xs)
	m.indices = make([]int, 0, 6*(len(xs)-1)*(len(ys)-1))
	blank := func(t ...int) bool {
		for _, i := range t {
			if m.colors[i].A > 0 {
				return false
			}
		}
		return true
	}
	for j := 0; j+1 < len(ys); j++ {
		for i := 0; i+1 < n; i++ {
			a := j*n + i
			if !blank(a, a+1, a+n+1) {
				m.indices = append(m.indices, a, a+1, a+n+1)
			}
			if !blank(a, a+n+1, a+n) {
				m.indices = append(m.indices, a, a+n+1, a+n)
			}
		}
	}
	m.compact()
	return m
}

// compact keeps only the points m's triangles use, in their order.
func (m *mesh) compact() {
	at := make([]int, len(m.points))
	for i := range at {
		at[i] = -1
	}
	var points []geom.Vec2
	var colors []color.Color
	for j, i := range m.indices {
		if at[i] < 0 {
			at[i] = len(points)
			points, colors = append(points, m.points[i]), append(colors, m.colors[i])
		}
		m.indices[j] = at[i]
	}
	m.points, m.colors = points, colors
}

// insetShadow paints an inset box-shadow inside the padding box pad: all
// of it but a hole, pad moved by the offset and shrunk by the spread. A
// blurred one is CSS's Gaussian blur of that shape (sigma half the blur),
// exact because a rectangle's blur separates: 1 - gx(x)·gy(y), drawn as a
// mesh dense round the hole's edges. A rounded box's goes through
// roundedInset.
func (p *painter) insetShadow(pad geom.Rect, rounding radii, sh computed.Shadow, alpha float32) {
	c := fade(sh.Color, alpha)
	if c.A <= 0 || pad.W <= 0 || pad.H <= 0 {
		return
	}
	if !rounding.zero() {
		p.roundedInset(pad, rounding, sh, c)
		return
	}
	hole := geom.Rect{
		X: pad.X + sh.X + sh.Spread, Y: pad.Y + sh.Y + sh.Spread,
		W: pad.W - 2*sh.Spread, H: pad.H - 2*sh.Spread,
	}
	hole = grow(hole, 0)
	p.s.PushClip(pad)
	defer p.s.PopClip()
	sigma := max(sh.Blur, 0) / 2
	if sigma <= 0 {
		for _, band := range []geom.Rect{
			{X: pad.X, Y: pad.Y, W: pad.W, H: hole.Y - pad.Y},
			{X: pad.X, Y: hole.Y + hole.H, W: pad.W, H: pad.Y + pad.H - hole.Y - hole.H},
			{X: pad.X, Y: hole.Y, W: hole.X - pad.X, H: hole.H},
			{X: hole.X + hole.W, Y: hole.Y, W: pad.X + pad.W - hole.X - hole.W, H: hole.H},
		} {
			if band.W > 0 && band.H > 0 {
				p.s.Rect(band, c)
			}
		}
		return
	}
	xs := blurNodes(pad.X, pad.X+pad.W, hole.X, hole.X+hole.W, sigma)
	ys := blurNodes(pad.Y, pad.Y+pad.H, hole.Y, hole.Y+hole.H, sigma)
	m := gridMesh(xs, ys, c, func(x, y float32) float32 {
		return 1 - blurredInterval(x, hole.X, hole.X+hole.W, sigma)*blurredInterval(y, hole.Y, hole.Y+hole.H, sigma)
	})
	p.s.TrianglesColored(m.points, m.colors, m.indices)
}

// blurOffsets are where, in sigmas from an edge, a blurred edge is sampled.
//
//nolint:gochecknoglobals // fixed values every paint reads; Go has no constant colours, tables or shapes
var blurOffsets = []float32{-3, -2, -1.5, -1, -0.5, 0, 0.5, 1, 1.5, 2, 3}

// blurNodes are the mesh's coordinates from lo to hi along one axis:
// its ends, and samples round the hole's edges a and b.
func blurNodes(lo, hi, a, b, sigma float32) []float32 {
	out := []float32{lo, hi}
	for _, e := range []float32{a, b} {
		for _, t := range blurOffsets {
			if v := e + t*sigma; v > lo && v < hi {
				out = append(out, v)
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// blurredInterval is the Gaussian blur, by sigma, of the interval [a, b]
// seen at x: 1 well inside it, 0 well outside.
func blurredInterval(x, a, b, sigma float32) float32 {
	cdf := func(v float32) float64 { return 0.5 * math.Erfc(-float64(v)/(float64(sigma)*math.Sqrt2)) }
	return float32(cdf(x-a) - cdf(x-b))
}

// roundedInset paints an inset shadow in a rounded padding box: its hole
// rounded by the box's radii less the spread, each point shaded by the
// Gaussian of its distance to the hole, sigma half the blur (a quarter
// point at least, an antialiased edge where there is no blur), on a mesh
// dense round the hole's edges and through the corners, its cells
// clipped to the rounded box so nothing shows past the corners.
func (p *painter) roundedInset(pad geom.Rect, rounding radii, sh computed.Shadow, c color.Color) {
	m := shadowMesh(shadowKey{size: geom.V2(pad.W, pad.H), rounding: rounding, shadow: sh, color: c})
	if len(m.indices) == 0 {
		return
	}
	xf := p.s.Transform()
	p.s.SetTransform(xf.Mul(geom.Transform2D{X: geom.V2(1, 0), Y: geom.V2(0, 1), Origin: geom.V2(pad.X, pad.Y)}))
	p.s.TrianglesColored(m.points, m.colors, m.indices)
	p.s.SetTransform(xf)
}

// shadowKey is what a blurred shadow's mesh depends on: its box's size,
// not where it is, so a moved or scrolled box keeps its mesh; outer for
// an outer shadow, whose box is the spread one.
type shadowKey struct {
	size     geom.Vec2
	rounding radii
	shadow   computed.Shadow
	color    color.Color
	outer    bool
	// box and boxRounding are an outer shadow's border box, in its own
	// space, which clips it.
	box         geom.Rect
	boxRounding radii
}

type mesh struct {
	points  []geom.Vec2
	colors  []color.Color
	indices []int
}

// shadowMeshes keeps the meshes made, up to maxMeshes and, all told,
// maxMeshPoints, then starts over with the last; shadowPoints are theirs.
//
//nolint:gochecknoglobals // a cache every paint shares, under its mutex
var (
	shadowMeshes   = map[shadowKey]*mesh{}
	shadowPoints   int
	shadowMeshesMu sync.Mutex
)

const (
	maxMeshes     = 256
	maxMeshPoints = 1 << 21
)

// shadowMesh is the mesh of k's shadow in its box's own space, made once.
func shadowMesh(k shadowKey) *mesh {
	shadowMeshesMu.Lock()
	defer shadowMeshesMu.Unlock()
	if m, ok := shadowMeshes[k]; ok {
		return m
	}
	if len(shadowMeshes) >= maxMeshes {
		clear(shadowMeshes)
		shadowPoints = 0
	}
	build := buildInsetMesh
	if k.outer {
		build = buildOuterMesh
	}
	m := build(k)
	if shadowPoints += len(m.points); shadowPoints > maxMeshPoints {
		clear(shadowMeshes)
		shadowPoints = len(m.points)
	}
	shadowMeshes[k] = m
	return m
}

// buildOuterMesh shades each point by the Gaussian blur of the spread
// box: separable for a square one; for a rounded one exact across each
// row, its span's two edges, and summed down the rows within four
// sigmas, an eighth of a sigma apart. Each point is then cleared under
// the border box. Its nodes run three sigmas round the box, every sigma
// (a point and a half at least) through the shadow's corners and four
// sigmas past them, at the border box's edges and through its rounded
// corners every boxStep; nodes closer than minNodeGap merge, and the
// points no triangle uses go.
func buildOuterMesh(k shadowKey) *mesh {
	w, h := k.size.X, k.size.Y
	sigma := k.shadow.Blur / 2
	corner := max(k.rounding[0], k.rounding[1], k.rounding[2], k.rounding[3]) + 4*sigma
	step := max(sigma, 1.5)
	boxCorner := max(k.boxRounding[0], k.boxRounding[1], k.boxRounding[2], k.boxRounding[3])
	nodes := func(length, b0, b1 float32) []float32 {
		lo, hi := -3*sigma, length+3*sigma
		out := blurNodes(lo, hi, 0, length, sigma)
		if !k.rounding.zero() {
			for d := range stepsThrough(0, corner, step, maxCornerSteps) {
				out = append(out, min(lo+d, hi), max(hi-d, lo))
			}
		}
		for d := range stepsThrough(boxStep(boxCorner), boxCorner, boxStep(boxCorner), maxCornerSteps) {
			out = append(out, b0+d, b1-d)
		}
		out = slices.DeleteFunc(out, func(v float32) bool { return v < lo || v > hi })
		slices.Sort(out)
		out = thin(out, minNodeGap)
		out = append(out, b0-clipEdge, b0, b1, b1+clipEdge)
		out = slices.DeleteFunc(out, func(v float32) bool { return v < lo || v > hi })
		slices.Sort(out)
		return slices.Compact(out)
	}
	blur := func(x, y float32) float32 {
		return blurredInterval(x, 0, w, sigma) * blurredInterval(y, 0, h, sigma)
	}
	if !k.rounding.zero() {
		blur = func(x, y float32) float32 {
			lo, hi := max(y-4*sigma, 0), min(y+4*sigma, h)
			if hi <= lo {
				return 0
			}
			n := int(math.Ceil(float64((hi - lo) / (sigma / 8))))
			dt := (hi - lo) / float32(n)
			var sum float64
			for i := range n {
				t := lo + (float32(i)+0.5)*dt
				x0, x1 := span(t, w, h, k.rounding)
				g := float64((t - y) / sigma)
				sum += math.Exp(-g*g/2) * float64(blurredInterval(x, x0, x1, sigma))
			}
			return float32(sum * float64(dt/sigma) / math.Sqrt(2*math.Pi))
		}
	}
	xs, ys := nodes(w, k.box.X, k.box.X+k.box.W), nodes(h, k.box.Y, k.box.Y+k.box.H)
	return gridMesh(xs, ys, k.color, func(x, y float32) float32 {
		clip := min(max(roundedDistance(geom.V2(x, y), k.box, k.boxRounding)/clipEdge, 0), 1)
		if clip == 0 {
			return 0
		}
		return clip * blur(x, y)
	})
}

// How many steps a mesh takes through a corner at most, an inset shadow's and any other: a wider corner has
// a flatter arc, and wider steps through it.
const (
	maxInsetSteps  = 512
	maxCornerSteps = 1024
)

// stepsThrough are the places from first to before end, step apart, or wider where that would be more than
// most.
func stepsThrough(first, end, step float32, most int) iter.Seq[float32] {
	step = max(step, (end-first)/float32(most))

	return func(yield func(float32) bool) {
		for i := range most + 1 {
			at := first + float32(i)*step
			if !(at < end) || !yield(at) {
				return
			}
		}
	}
}

// minNodeGap is how close two mesh nodes along an axis may be, but for
// the border box's edges, kept exact: closer ones add vertices a linear
// blend doesn't need.
const minNodeGap = 0.75

// boxStep is the gap between nodes through a border box's rounded corner
// of radius r: a point and a half at most, about eight along the arc.
func boxStep(r float32) float32 { return min(max(r/8, 1), 1.5) }

// thin drops nodes closer than gap to the one kept before them, keeping
// the first and the last.
func thin(nodes []float32, gap float32) []float32 {
	if len(nodes) < 3 {
		return nodes
	}
	out := nodes[:1]
	for _, v := range nodes[1 : len(nodes)-1] {
		if v-out[len(out)-1] >= gap {
			out = append(out, v)
		}
	}
	return append(out, nodes[len(nodes)-1])
}

// clipEdge is how far past the border box an outer shadow's clip fades
// in: none to speak of, as Chrome's clip is hard on a box's pixel-aligned
// sides; along a rounded corner the nodes a point apart soften it.
const clipEdge = 1.0 / 1024

// span is where row y of a w×h box rounded by r lies across.
func span(y, w, h float32, r radii) (float32, float32) {
	inset := func(rad, d float32) float32 {
		rad = min(rad, w/2, h/2)
		if d >= rad {
			return 0
		}
		return rad - float32(math.Sqrt(float64(rad*rad-(rad-d)*(rad-d))))
	}
	x0 := max(inset(r[0], y), inset(r[3], h-y))
	x1 := w - max(inset(r[1], y), inset(r[2], h-y))
	return x0, x1
}

func buildInsetMesh(k shadowKey) *mesh {
	pad, rounding, sh, c := geom.Rect{W: k.size.X, H: k.size.Y}, k.rounding, k.shadow, k.color
	hole := grow(geom.Rect{
		X: pad.X + sh.X + sh.Spread, Y: pad.Y + sh.Y + sh.Spread,
		W: pad.W - 2*sh.Spread, H: pad.H - 2*sh.Spread,
	}, 0)
	holeRadii := rounding.grown(-sh.Spread)
	sigma := max(sh.Blur/2, 0.25)
	outer := max(rounding[0], rounding[1], rounding[2], rounding[3])
	inner := max(holeRadii[0], holeRadii[1], holeRadii[2], holeRadii[3]) + 2*sigma
	xs := cornerNodes(blurNodes(pad.X, pad.X+pad.W, hole.X, hole.X+hole.W, sigma),
		pad.X, pad.X+pad.W, outer, hole.X, hole.X+hole.W, inner)
	ys := cornerNodes(blurNodes(pad.Y, pad.Y+pad.H, hole.Y, hole.Y+hole.H, sigma),
		pad.Y, pad.Y+pad.H, outer, hole.Y, hole.Y+hole.H, inner)
	edge := roundedPolygon(pad, rounding)
	shade := func(q geom.Vec2) color.Color {
		k := c
		k.A = c.A * float32(0.5*math.Erfc(-float64(roundedDistance(q, hole, holeRadii)/sigma)/math.Sqrt2))
		return k
	}
	shows := func(y float32, into []bool) []bool {
		into = into[:0]
		for _, x := range xs {
			into = append(into, shade(geom.V2(x, y)).A > leastAlpha)
		}
		return into
	}
	m := &mesh{}
	above, below := shows(ys[0], nil), []bool(nil)
	for j := 0; j+1 < len(ys); j, above, below = j+1, below, above {
		below = shows(ys[j+1], below)
		for i := 0; i+1 < len(xs); i++ {
			if !above[i] && !above[i+1] && !below[i] && !below[i+1] {
				continue
			}
			cell := []geom.Vec2{{X: xs[i], Y: ys[j]}, {X: xs[i+1], Y: ys[j]}, {X: xs[i+1], Y: ys[j+1]}, {X: xs[i], Y: ys[j+1]}}
			if outsideAll(cell, pad, rounding) {
				continue
			}
			if !insideAll(cell, pad, rounding) {
				cell = clipConvex(cell, edge)
			}
			if len(cell) < 3 {
				continue
			}
			first := len(m.points)
			for _, q := range cell {
				m.points, m.colors = append(m.points, q), append(m.colors, shade(q))
			}
			for t := 1; t+1 < len(cell); t++ {
				m.indices = append(m.indices, first, first+t, first+t+1)
			}
		}
	}
	return m
}

// leastAlpha is the alpha under which a shadow shows nothing.
const leastAlpha = 1.0 / 1024

// inside are the radii of the box edges e inside a box rounded by r: each
// corner less the wider of the two edges it joins, never below 0.
func (r radii) inside(e box.Edges) radii {
	widths := [4]float32{max(e.Left, e.Top), max(e.Right, e.Top), max(e.Right, e.Bottom), max(e.Left, e.Bottom)}
	for i := range r {
		r[i] = max(r[i]-widths[i], 0)
	}
	return r
}

// cornerNodes adds to nodes a point every point of length through the
// corner zones, or every stepsThrough of a wide one: within outer of lo and
// hi, and within inner of the hole's a and b.
func cornerNodes(nodes []float32, lo, hi, outer, a, b, inner float32) []float32 {
	for _, zone := range [][2]float32{{lo, lo + outer}, {hi - outer, hi}, {a, a + inner}, {b - inner, b}} {
		from, to := zone[0], math.Nextafter32(min(zone[1], hi), hi+1)
		if from < lo {
			from += float32(math.Floor(float64(lo - from)))
		}
		for v := range stepsThrough(from, to, 1, maxInsetSteps) {
			if v > lo && v < hi {
				nodes = append(nodes, v)
			}
		}
	}
	slices.Sort(nodes)
	return slices.Compact(nodes)
}

// roundedDistance is how far q lies outside r rounded by its radii, less
// than 0 inside.
func roundedDistance(q geom.Vec2, r geom.Rect, rounding radii) float32 {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	k := 0
	switch {
	case q.X >= cx && q.Y < cy:
		k = 1
	case q.X >= cx && q.Y >= cy:
		k = 2
	case q.X < cx && q.Y >= cy:
		k = 3
	}
	rad := min(rounding[k], r.W/2, r.H/2)
	d := geom.V2(geom.Abs(q.X-cx)-(r.W/2-rad), geom.Abs(q.Y-cy)-(r.H/2-rad))
	return geom.V2(max(d.X, 0), max(d.Y, 0)).Len() + min(max(d.X, d.Y), 0) - rad
}

// insideAll reports whether every point of cell lies in r rounded by its
// radii.
func insideAll(cell []geom.Vec2, r geom.Rect, rounding radii) bool {
	for _, q := range cell {
		if roundedDistance(q, r, rounding) > 0 {
			return false
		}
	}
	return true
}

// outsideAll reports whether cell, a rectangle from its first corner to its third, is further from r
// rounded by its radii than it is across, and so has no part in it.
func outsideAll(cell []geom.Vec2, r geom.Rect, rounding radii) bool {
	return roundedDistance(cell[0], r, rounding) > cell[2].Sub(cell[0]).Len()
}

// roundedPolygon is r's outline rounded by its radii, clockwise on screen,
// each arc in segments of about a point and a half, or as many as
// maxCornerSteps.
func roundedPolygon(r geom.Rect, rounding radii) []geom.Vec2 {
	var out []geom.Vec2
	centres := [4]geom.Vec2{
		{X: r.X + rounding[0], Y: r.Y + rounding[0]},
		{X: r.X + r.W - rounding[1], Y: r.Y + rounding[1]},
		{X: r.X + r.W - rounding[2], Y: r.Y + r.H - rounding[2]},
		{X: r.X + rounding[3], Y: r.Y + r.H - rounding[3]},
	}
	for i, from := range [4]float64{math.Pi, 1.5 * math.Pi, 0, 0.5 * math.Pi} {
		rad := rounding[i]
		n := max(int(math.Ceil(min(float64(rad)/1.5, maxCornerSteps))), 1)
		if rad <= 0 {
			n = 0
		}
		for k := 0; k <= n; k++ {
			a := from + math.Pi/2*float64(k)/float64(max(n, 1))
			out = append(out, geom.V2(centres[i].X+rad*float32(math.Cos(a)), centres[i].Y+rad*float32(math.Sin(a))))
		}
	}
	return out
}

// clipConvex is poly clipped to the convex polygon edge, both clockwise on
// screen.
func clipConvex(poly, edge []geom.Vec2) []geom.Vec2 {
	in := func(p, a, b geom.Vec2) bool { return (b.X-a.X)*(p.Y-a.Y)-(b.Y-a.Y)*(p.X-a.X) >= 0 }
	cross := func(p, q, a, b geom.Vec2) geom.Vec2 {
		d1, d2 := q.Sub(p), b.Sub(a)
		den := d1.X*d2.Y - d1.Y*d2.X
		if den == 0 {
			return p
		}
		t := ((a.X-p.X)*d2.Y - (a.Y-p.Y)*d2.X) / den
		return p.Add(d1.Scale(t))
	}
	out := poly
	for i := range edge {
		a, b := edge[i], edge[(i+1)%len(edge)]
		if a == b || len(out) == 0 {
			continue
		}
		src := out
		out = nil
		for j := range src {
			p, q := src[j], src[(j+1)%len(src)]
			switch pin, qin := in(p, a, b), in(q, a, b); {
			case pin && qin:
				out = append(out, q)
			case pin:
				out = append(out, cross(p, q, a, b))
			case qin:
				out = append(out, cross(p, q, a, b), q)
			}
		}
	}
	return out
}

// grow is r grown by d each side, or shrunk when d is negative, never
// past its centre.
func grow(r geom.Rect, d float32) geom.Rect {
	g := geom.Rect{X: r.X - d, Y: r.Y - d, W: r.W + 2*d, H: r.H + 2*d}
	if g.W < 0 {
		g.X, g.W = r.X+r.W/2, 0
	}
	if g.H < 0 {
		g.Y, g.H = r.Y+r.H/2, 0
	}
	return g
}

// border paints the border: one stroke when the box is rounded and its
// sides solid or double alike, any other rounded border side by side as
// Chrome draws it, else each side square, solid or dashed or dotted, solid
// sides of more than one colour mitered into each other.
func (p *painter) border(r geom.Rect, w box.Edges, radius radii, st *computed.Computed, alpha float32) {
	side := func(width float32, s computed.BorderStyle, c color.Color) (float32, color.Color) {
		if s == computed.BorderNone || width <= 0 {
			return 0, color.Color{}
		}
		return width, fade(c, alpha)
	}
	tw, tc := side(w.Top, st.BorderStyle.Top, st.BorderColor.Top)
	rw, rc := side(w.Right, st.BorderStyle.Right, st.BorderColor.Right)
	bw, bc := side(w.Bottom, st.BorderStyle.Bottom, st.BorderColor.Bottom)
	lw, lc := side(w.Left, st.BorderStyle.Left, st.BorderColor.Left)
	styles := [4]computed.BorderStyle{st.BorderStyle.Top, st.BorderStyle.Right, st.BorderStyle.Bottom, st.BorderStyle.Left}
	if !radius.zero() && !oneRing([4]float32{tw, rw, bw, lw}, [4]color.Color{tc, rc, bc, lc}, styles) {
		p.roundedBorder(r, [4]float32{tw, rw, bw, lw}, [4]color.Color{tc, rc, bc, lc}, styles, radius)
		return
	}
	if p.doubleBorder(r, [4]float32{tw, rw, bw, lw}, [4]color.Color{tc, rc, bc, lc}, radius, st.BorderStyle) {
		return
	}
	if beveled(st.BorderStyle) {
		// A groove or a ridge is two bevels, each half the width: the outer one, then
		// the inner one the other way.
		outer, inner, split := halves(st.BorderStyle)
		if !split {
			p.bevel(r, [4]float32{tw, rw, bw, lw}, [4]color.Color{tc, rc, bc, lc}, st.BorderStyle)
			return
		}
		half, rest := [4]float32{tw, rw, bw, lw}, [4]float32{}
		for i, s := range styles {
			if s == computed.BorderGroove || s == computed.BorderRidge {
				half[i] /= 2
				rest[i] = half[i]
			}
		}
		p.bevel(r, half, [4]color.Color{tc, rc, bc, lc}, outer)
		in := geom.Rect{X: r.X + half[3], Y: r.Y + half[0], W: r.W - half[1] - half[3], H: r.H - half[0] - half[2]}
		p.bevel(in, rest, [4]color.Color{tc, rc, bc, lc}, inner)
		return
	}
	if !radius.zero() {
		if tw > 0 && tc.A > 0 {
			p.ring(r, radius, tw, tc)
		}
		return
	}
	if mitered([4]float32{tw, rw, bw, lw}, [4]color.Color{tc, rc, bc, lc}, st.BorderStyle) ||
		p.slant() > 0 && !dashed([4]float32{tw, rw, bw, lw}, st.BorderStyle) {
		p.bevel(r, [4]float32{tw, rw, bw, lw}, [4]color.Color{tc, rc, bc, lc}, st.BorderStyle)
		return
	}
	for _, s := range []struct {
		rect   geom.Rect
		c      color.Color
		style  computed.BorderStyle
		across bool
	}{
		{geom.Rect{X: r.X, Y: r.Y, W: r.W, H: tw}, tc, st.BorderStyle.Top, true},
		{geom.Rect{X: r.X + r.W - rw, Y: r.Y, W: rw, H: r.H}, rc, st.BorderStyle.Right, false},
		{geom.Rect{X: r.X, Y: r.Y + r.H - bw, W: r.W, H: bw}, bc, st.BorderStyle.Bottom, true},
		{geom.Rect{X: r.X, Y: r.Y, W: lw, H: r.H}, lc, st.BorderStyle.Left, false},
	} {
		if s.rect.W <= 0 || s.rect.H <= 0 || s.c.A <= 0 {
			continue
		}
		switch s.style {
		case computed.BorderDashed, computed.BorderDotted:
			p.dashes(s.rect, s.across, s.style == computed.BorderDotted, s.c)
		case computed.BorderNone, computed.BorderAuto, computed.BorderSolid, computed.BorderInset, computed.BorderOutset,
			computed.BorderGroove,
			computed.BorderRidge, computed.BorderDouble:
			p.s.Rect(s.rect, s.c)
		}
	}
}

// mitered reports solid sides that must not lie over each other's
// corners: of more than one colour, or seen through.
func mitered(w [4]float32, c [4]color.Color, s computed.Sides[computed.BorderStyle]) bool {
	var first color.Color
	differ, sides := false, 0
	for i, x := range [4]computed.BorderStyle{s.Top, s.Right, s.Bottom, s.Left} {
		if w[i] <= 0 {
			continue
		}
		if x == computed.BorderDashed || x == computed.BorderDotted {
			return false
		}
		if sides == 0 {
			first = c[i]
		}
		differ = differ || c[i] != first || c[i].A < 1
		sides++
	}
	return differ && sides > 1
}

// dashed reports whether a side of width w is dashed or dotted.
func dashed(w [4]float32, s computed.Sides[computed.BorderStyle]) bool {
	for i, x := range [4]computed.BorderStyle{s.Top, s.Right, s.Bottom, s.Left} {
		if w[i] > 0 && (x == computed.BorderDashed || x == computed.BorderDotted) {
			return true
		}
	}
	return false
}

// beveled reports whether a side is inset, outset, groove or ridge.
func beveled(s computed.Sides[computed.BorderStyle]) bool {
	for _, x := range [4]computed.BorderStyle{s.Top, s.Right, s.Bottom, s.Left} {
		if x == computed.BorderInset || x == computed.BorderOutset || x == computed.BorderGroove ||
			x == computed.BorderRidge {
			return true
		}
	}
	return false
}

// halves are the styles of a border's outer and inner halves, split when a side is a
// groove or a ridge: a groove is inset outside and outset inside, a ridge the other way.
func halves(s computed.Sides[computed.BorderStyle]) (computed.Sides[computed.BorderStyle],
	computed.Sides[computed.BorderStyle], bool) {
	var outer, inner computed.Sides[computed.BorderStyle]
	split := false
	half := func(x computed.BorderStyle) (computed.BorderStyle, computed.BorderStyle) {
		switch x {
		case computed.BorderGroove:
			split = true
			return computed.BorderInset, computed.BorderOutset
		case computed.BorderRidge:
			split = true
			return computed.BorderOutset, computed.BorderInset
		case computed.BorderNone, computed.BorderAuto, computed.BorderSolid, computed.BorderDashed, computed.BorderDotted,
			computed.BorderInset,
			computed.BorderOutset, computed.BorderDouble:
		}
		return x, x
	}
	outer.Top, inner.Top = half(s.Top)
	outer.Right, inner.Right = half(s.Right)
	outer.Bottom, inner.Bottom = half(s.Bottom)
	outer.Left, inner.Left = half(s.Left)
	return outer, inner, split
}

// bevel paints the sides as Chrome does when one is inset or outset: each
// side a trapezoid mitered into its neighbours, an inset's top and left
// and an outset's bottom and right in their colour's darker shade, its
// other sides in the lighter one; any other style is drawn solid for now.
func (p *painter) bevel(r geom.Rect, w [4]float32, c [4]color.Color, st computed.Sides[computed.BorderStyle]) {
	styles := [4]computed.BorderStyle{st.Top, st.Right, st.Bottom, st.Left}
	var whole [4][]stripe
	for i := range 4 {
		whole[i] = []stripe{{0, w[i]}}
		if styles[i] == computed.BorderInset || styles[i] == computed.BorderOutset {
			darker, lighter := shades(c[i])
			c[i] = lighter
			if (styles[i] == computed.BorderInset) == (i == 0 || i == 3) {
				c[i] = darker
			}
		}
	}
	p.mitres(r, w, c, whole)
}

// shades are the colours Chromium gives an inset or outset side of colour
// c, its Color::Dark and Color::Light worked in encoded sRGB: scaled by
// (v - 0.33) / v and by min(1, v + 0.33) / v, v its brightest channel;
// black's are #545454 and #a8a8a8. A colour nearer white than #ebebeb is
// its own light shade, as the #eeeeee of an iframe's default border.
func shades(c color.Color) (color.Color, color.Color) {
	s := c.SRGB()
	v := max(s[0], s[1], s[2])
	if v <= 0 {
		return color.FromSRGB([3]float32{84.0 / 255, 84.0 / 255, 84.0 / 255}).Alpha(c.A),
			color.FromSRGB([3]float32{168.0 / 255, 168.0 / 255, 168.0 / 255}).Alpha(c.A)
	}
	scaled := func(k float32) color.Color {
		return color.FromSRGB([3]float32{s[0] * k, s[1] * k, s[2] * k}).Alpha(c.A)
	}
	light := scaled(min(1, v+0.33) / v)
	const lightest = 3 * (1 - 235.0/255) * (1 - 235.0/255)
	if d := (1-s[0])*(1-s[0]) + (1-s[1])*(1-s[1]) + (1-s[2])*(1-s[2]); d <= lightest {
		light = c
	}
	return scaled(max(0, (v-0.33)/v)), light
}

// dashes draws a dashed or dotted side over r, along X when across, else
// along Y, as Chrome strokes it, in device pixels: dashes 2 widths long
// with gaps of a width (3 and 2 below 3 pixels wide), as many as leave a
// gap nearest that, one flush at each end, at fractions of a pixel and
// smoothed there; two shortened alike on a side too short for more, and a
// solid side when even those don't fit. Dots up to 3 pixels wide are
// squares, one at each end and those between a width apart, centred;
// wider ones round, spread as dashes are. Sides run corner to corner, so
// corners join.
func (p *painter) dashes(r geom.Rect, across, dotted bool, c color.Color) {
	length, w := r.H, r.W
	if across {
		length, w = r.W, r.H
	}
	k := p.maskScale()
	pieces, round, ok := dashPattern(float32(math.Round(float64(length*k))), float32(math.Round(float64(w*k))), dotted)
	if !ok {
		p.s.Rect(r, c)
		return
	}
	for _, d := range pieces {
		if !across && !round {
			// Skia smooths a fill's edges across the scanlines at four
			// samples a pixel: a dash down a side starts and ends at a
			// quarter of one.
			end := quarter(d[0] + d[1])
			d[0] = quarter(d[0])
			d[1] = end - d[0]
		}
		at, n := d[0]/k, d[1]/k
		if round {
			centre := geom.V2(r.X+w/2, r.Y+at)
			if across {
				centre = geom.V2(r.X+at, r.Y+w/2)
			}
			p.s.Circle(centre, w/2, c)
			continue
		}
		piece := geom.Rect{X: r.X, Y: r.Y + at, W: w, H: n}
		if across {
			piece = geom.Rect{X: r.X + at, Y: r.Y, W: n, H: w}
		}
		p.s.RoundRect(piece, 0, c)
	}
}

// maxDashes is how many dashes or dots a side is drawn in at most: one of more is drawn solid. At two pixels
// each, the least there is, they go along half a million pixels.
const maxDashes = 1 << 18

// dashPattern is the dashes Chrome strokes along a side length long and
// w wide, both in whole device pixels: each one's start and length, or
// for round dots their centres; false for a solid side.
func dashPattern(length, w float32, dotted bool) ([][2]float32, bool, bool) {
	var pieces [][2]float32
	if dotted && w > 3 && length <= 2*maxDashes*w {
		if length < 2*w {
			return [][2]float32{{w / 2, 0}}, true, true
		}
		const epsilon = 0.01
		step := bestDashGap(length, w, w) + w - epsilon
		for at := w / 2; at <= length-w/2+epsilon; at += step {
			pieces = append(pieces, [2]float32{at, 0})
		}
		return pieces, true, true
	}
	dash, gap := w, w
	if !dotted {
		dash, gap = 3*w, 2*w
		if w >= 3 {
			dash, gap = 2*w, w
		}
	}
	if length <= 2*dash || length > maxDashes*(dash+gap) {
		return nil, false, false
	}
	if dotted {
		// A square at each end, and between them a width apart as many as
		// leave a width at least beside the end ones, as Chrome lays them:
		// a whole pattern of dot and gap from where the remainder of the
		// room after the first square ends, half a width in when there is
		// none.
		inner := length - 2*w
		pieces = append(pieces, [2]float32{0, w})
		first := float32(math.Mod(float64(inner), float64(2*w)))
		if first == 0 {
			first = w / 2
		}
		for at := w + first; at+w <= length-w-w/2; at += 2 * w {
			pieces = append(pieces, [2]float32{at, w})
		}
		return append(pieces, [2]float32{length - w, w}), false, true
	}
	if two := 2*dash + gap; length <= two {
		d := dash * length / two
		return [][2]float32{{0, d}, {length - d, d}}, false, true
	}
	gap = bestDashGap(length, dash, gap)
	for at := float32(0); at < length; at += dash + gap {
		pieces = append(pieces, [2]float32{at, min(dash, length-at)})
	}
	return pieces, false, true
}

// quarter is the edge at v, in device pixels, as four samples a pixel
// at the centres of its quarters see it.
func quarter(v float32) float32 {
	// a hair under, so that a value on an edge in exact arithmetic lands
	// on the same quarter whatever the float noise it came through
	const hair = 1.0 / 2048

	return float32(math.Ceil(float64(4*v-0.5)-hair)) / 4
}

// bestDashGap is the gap between dashes of length dash along an open side
// length long, as Chrome picks it: of the whole numbers of dashes on
// either side of what gap would fit, the one whose gap comes nearer it.
func bestDashGap(length, dash, gap float32) float32 {
	fewer := float32(math.Floor(float64((length + gap) / (dash + gap))))
	more := fewer + 1
	few, many := (length-fewer*dash)/(fewer-1), (length-more*dash)/(more-1)
	if many <= 0 || abs(few-gap) < abs(many-gap) {
		return few
	}
	return many
}

// outline paints an element's outline outside its border box: a solid or
// double one as rings, any other as a border of its style all round would
// be drawn there.
func (p *painter) outline(e entry, alpha float32) {
	b, st := e.b, shown(e.b)
	ring := grow(inkOf(e, st), outlineReach(st))
	if !outlined(b) || p.missed(e, ring) {
		return
	}
	c := fade(st.OutlineColor, alpha)
	if c.A <= 0 {
		return
	}
	grow := st.OutlineOffset + st.OutlineWidth
	ps := p.pieces(b, e.at)
	radius := radiiOf(st, b.Size).grown(grow)
	switch {
	case len(ps) == 0:
		return
	case len(b.Fragments) > 1:
		radius = radii{}
	default:
		ps[0].rect = geom.Rect{X: e.at.X, Y: e.at.Y, W: b.Size.X, H: b.Size.Y}
	}
	w := st.OutlineWidth
	lined := computed.Blank()
	lined.BorderStyle, lined.BorderColor = computed.All(st.OutlineStyle), computed.All(c)
	for _, pc := range ps {
		r := p.snap(pc.rect)
		out := geom.Rect{X: r.X - grow, Y: r.Y - grow, W: r.W + 2*grow, H: r.H + 2*grow}
		switch st.OutlineStyle {
		case computed.BorderAuto:
			p.focusRing(r, radius.grown(-grow), w, st.OutlineOffset, c)
		case computed.BorderDouble:
			if outer, inner, ok := doubleCut(w, p.maskScale()); ok {
				p.ring(out, radius, outer, c)
				gap := box.Edges{Top: inner, Right: inner, Bottom: inner, Left: inner}
				p.ring(inside(out, gap), radius.inside(gap), w-inner, c)
				continue
			}
			p.ring(out, radius, w, c)
		case computed.BorderNone, computed.BorderSolid:
			p.ring(out, radius, w, c)
		case computed.BorderDashed, computed.BorderDotted, computed.BorderInset, computed.BorderOutset, computed.BorderGroove,
			computed.BorderRidge:
			p.border(out, box.Edges{Top: w, Right: w, Bottom: w, Left: w}, radius, lined, 1)
		}
	}
}

// outlined reports whether b draws an outline: a table's column or column group draws
// none, as Chrome's.
func outlined(b *box.Box) bool {
	st := shown(b)
	return b.Kind == box.Element && st.Visible && st.OutlineStyle != computed.BorderNone && st.OutlineWidth > 0 &&
		!isColumn(b)
}

// isColumn reports a table's column or column group: a box of that display in a table or
// a column group, where a replaced element of the display is laid out as an inline.
func isColumn(b *box.Box) bool {
	if part := partOf(b); part != computed.TableColumn && part != computed.TableColumnGroup {
		return false
	}
	p := b.Parent
	return p != nil && p.Style != nil && (p.Style.Table || partOf(p) == computed.TableColumnGroup)
}

// radii are a box's corner radii, top-left, top-right, bottom-right,
// bottom-left: each corner the smaller of its two radii, all scaled down
// together when two on one side would overlap, as CSS does.
type radii [4]float32

// framed is the size b's background and border frame: its box less a
// table's caption room, which its outline goes round as Chrome's does.
func framed(b *box.Box) geom.Vec2 { return geom.V2(b.Size.X, b.Size.Y-b.Wrap.Vertical()) }

func radiiOf(st *computed.Computed, size geom.Vec2) radii {
	corner := func(c computed.Size[computed.Length]) float32 {
		w, okW := c.Width.Resolve(size.X)
		h, okH := c.Height.Resolve(size.Y)
		if !okW || !okH {
			return 0
		}
		return max(min(w, h), 0)
	}
	rc := st.Radius
	r := radii{corner(rc.TopLeft), corner(rc.TopRight), corner(rc.BottomRight), corner(rc.BottomLeft)}
	f := float32(1)
	sides := [][3]float32{{size.X, r[0], r[1]}, {size.X, r[3], r[2]}, {size.Y, r[0], r[3]}, {size.Y, r[1], r[2]}}
	for _, side := range sides {
		if sum := side[1] + side[2]; sum > side[0] && sum > 0 {
			f = min(f, side[0]/sum)
		}
	}
	for i := range r {
		r[i] *= f
	}
	for i, square := range squareCorners(st) {
		if square {
			r[i] = 0
		}
	}
	return r
}

// shadowRadii are the corners of a shadow of spread round a box of size
// and radius: grown as CSS grows them where it spreads, shrunk by it
// otherwise.
func shadowRadii(st *computed.Computed, size geom.Vec2, radius radii, spread float32) radii {
	if radius.zero() || spread <= 0 {
		return radius.grown(spread)
	}
	return spreadRadii(st, size, spread)
}

// spreadRadii are the corners of a box of size's shadow grown by spread,
// as CSS grows them: each radius, across and down, by the spread where it
// is past it or the corners cover the box, by less the smaller it is
// otherwise, so a sharp corner stays nearly sharp. Each corner is then
// drawn round by the smaller of the two, as radii are.
func spreadRadii(st *computed.Computed, size geom.Vec2, spread float32) radii {
	var out radii
	for i, r := range ellipticRadii(st, size) {
		if r.X <= 0 || r.Y <= 0 {
			continue
		}
		coverage := min(2*r.X/size.X, 2*r.Y/size.Y)
		across := spreadRadius(r.X, spread, coverage)
		down := spreadRadius(r.Y, spread, coverage)
		out[i] = min(across, down)
	}
	return out
}

func spreadRadius(r, spread, coverage float32) float32 {
	if r > spread || coverage > 1 {
		return r + spread
	}
	near := 1 - r/spread
	cubed := float64(near) * float64(near) * float64(near)
	covered := 1 - float64(coverage)*float64(coverage)*float64(coverage)
	return r + spread*float32(1-cubed*covered)
}

// squareCorners reports which corners, top-left, top-right, bottom-right,
// bottom-left, corner-shape makes square: drawn unrounded whatever their
// radius, which still scales the others down.
func squareCorners(st *computed.Computed) [4]bool {
	shapes := st.CornerShapes
	exponents := [4]float32{shapes.TopLeft, shapes.TopRight, shapes.BottomRight, shapes.BottomLeft}
	var square [4]bool
	for i, k := range exponents {
		square[i] = math.IsInf(float64(k), 1)
	}
	return square
}

func (r radii) zero() bool    { return r == radii{} }
func (r radii) uniform() bool { return r[0] == r[1] && r[1] == r[2] && r[2] == r[3] }

// grown is r with every rounded corner grown by d, never below 0; square
// corners stay square.
func (r radii) grown(d float32) radii {
	for i := range r {
		if r[i] > 0 {
			r[i] = max(r[i]+d, 0)
		}
	}
	return r
}

// text paints a text run's fragments, each in its style (styleOf).
func (p *painter) text(e entry, alpha float32) {
	b, st := e.b, shown(e.b)
	if b.Kind != box.TextRun || len(b.Lines) == 0 || p.culled(e, textInk(e, st)) || p.probing {
		return
	}
	if st.Mode.Vertical() {
		if st.Font.Size <= 0 {
			return
		}
		p.verticalText(e, alpha)
		return
	}
	p.horizontalText(e, alpha)
}

// horizontalText is text for a run of horizontal lines.
func (p *painter) horizontalText(e entry, alpha float32) {
	b, st := e.b, shown(e.b)
	parts := p.selected(b)
	if p.lineSelecting {
		parts = p.lineParts
	}
	first, end := p.linesInView(e, st)
	apart := func(f box.Fragment) bool { return f.Style != nil || f.Ellipsis }
	if !slices.ContainsFunc(b.Lines[first:end], apart) {
		if end-first == len(b.Lines) {
			p.textLines(e, st, parts, alpha)
			return
		}
		p.linesIn(e, first, end, st, parts, alpha)
		return
	}

	for from := first; from < end; {
		own := styleOf(b, &b.Lines[from])
		to := from + 1
		for to < end && styleOf(b, &b.Lines[to]) == own {
			to++
		}
		p.linesIn(e, from, to, own, parts, alpha)
		from = to
	}
}

// styleOf is the style f, a fragment of the text run b, is drawn in: that of its first line
// where a ::first-line styles it, its block's for an ellipsis, whatever inline element the run
// is in, else the run's.
func styleOf(b *box.Box, f *box.Fragment) *computed.Computed {
	if f.Style != nil {
		return f.Style
	}
	if f.Ellipsis {
		for a := b.Parent; a != nil; a = a.Parent {
			if !inlineBox(a) {
				return shown(a)
			}
		}
	}

	return shown(b)
}

// linesIn paints the lines [from, to) of e's box, all of style st, parts of the box
// selected.
func (p *painter) linesIn(e entry, from, to int, st *computed.Computed, parts []Selected, alpha float32) {
	some := *e.b
	some.Lines = e.b.Lines[from:to]
	var in []Selected
	for _, s := range parts {
		if s.Line >= from && s.Line < to {
			s.Line -= from
			in = append(in, s)
		}
	}

	at := e
	at.b = &some
	p.textLines(at, st, in, alpha)
}

// textLines paints the fragments of e's box in st, parts of them selected.
func (p *painter) textLines(e entry, st *computed.Computed, parts []Selected, alpha float32) {
	b := e.b
	if !st.Visible || st.Font.Size <= 0 {
		return
	}
	if p.glyphsOnly {
		if !p.lineDecorated {
			white := color.White
			p.decorationsIn(e, st, computed.Underline|computed.Overline|computed.LineThrough, 1, geom.Vec2{}, &white)
		}
		// black, as in Chrome: only what the glyphs cover counts, and light ones are heavier in a web page
		opts := p.textOptions(p.faceOf(st.Font), st.Font.Size, st.LetterGap(), color.Black, smoothingOf(st))
		for _, f := range b.Lines {
			p.fragment(geom.V2(e.at.X+f.Rect.X, e.at.Y+f.Baseline), &f, st, opts)
		}
		return
	}
	c := fade(st.Fill(), alpha)
	if placeholder(b) {
		c = fade(c, placeholderAlpha)
		if st.HasPlaceholder {
			c = fade(st.PlaceholderColor, alpha)
		}
	}
	ink := c
	if len(parts) > 0 {
		ink = p.highlight(e, st, parts, c, alpha)
	} else if st.HasSelectionText {
		// a field's selection is drawn behind it, its text in the colour here
		if parts = p.fieldParts(e); len(parts) > 0 {
			ink = fade(st.SelectionText, alpha)
		}
	}
	p.ownDecorations(e, st, computed.Underline|computed.Overline, alpha)
	p.selectionDecorations(e, st, parts, computed.Underline|computed.Overline, alpha)
	stroked := st.TextStroke.Width > 0 || len(parts) > 0 && st.HasSelectionStroke
	if c.A <= 0 && ink == c && !stroked {
		p.ownDecorations(e, st, computed.LineThrough, alpha)
		p.selectionDecorations(e, st, parts, computed.LineThrough, alpha)
		return
	}
	face := p.faceOf(st.Font)
	if len(st.TextShadows) > 0 || len(parts) > 0 && len(st.SelectionShadows) > 0 {
		p.runShadows(e, st, face, parts, alpha)
	}
	opts := p.textOptions(face, st.Font.Size, st.LetterGap(), c, smoothingOf(st))
	if ink != c {
		p.recoloured(e, st, face, parts, c, ink)
	} else if c.A > 0 {
		for _, f := range b.Lines {
			p.fragment(geom.V2(e.at.X+f.Rect.X, e.at.Y+f.Baseline), &f, st, opts)
		}
	}
	if stroked {
		p.strokes(e, st, face, parts, alpha)
	}
	p.ownDecorations(e, st, computed.LineThrough, alpha)
	p.selectionDecorations(e, st, parts, computed.LineThrough, alpha)
}

// ownDecorations is decorations, but for a part of a vertical line, whose
// line draws them.
func (p *painter) ownDecorations(e entry, st *computed.Computed, lines computed.DecorationLine, alpha float32) {
	if !p.lineDecorated {
		p.decorations(e, st, lines, alpha)
	}
}

// runShadows draws the text shadows of e's run, the selected parts' the
// ::selection's where it sets them.
func (p *painter) runShadows(e entry, st *computed.Computed, face *twod.Face, parts []Selected, alpha float32) {
	for i, f := range e.b.Lines {
		k := -1
		if st.HasSelectionShadows {
			k = slices.IndexFunc(parts, func(s Selected) bool { return s.Line == i })
		}
		if k < 0 {
			p.shadows(e, st, face, f, st.TextShadows, st.Color, alpha)
			continue
		}
		for j, clip := range p.partClips(e, st, f, parts[k]) {
			shadows, current := st.TextShadows, st.Color
			if j == 1 {
				shadows, current = st.SelectionShadows, color.Color{}
			}
			if clip.W <= 0 || len(shadows) == 0 {
				continue
			}
			p.s.PushClip(clip)
			p.shadows(e, st, face, f, shadows, current, alpha)
			p.s.PopClip()
		}
	}
}

// strokes draws -webkit-text-stroke over the fill of e's run: the
// outline of each glyph, the selected parts' as the ::selection strokes
// them.
func (p *painter) strokes(e entry, st *computed.Computed, face *twod.Face, parts []Selected, alpha float32) {
	plain := st.TextStroke
	plain.Color = fade(plain.Color, alpha)
	selected := plain
	if len(parts) > 0 {
		selected = p.selectionStroke(st, alpha)
	}
	draw := func(at geom.Vec2, f box.Fragment, s computed.TextStroke) {
		if s.Width > 0 && s.Color.A > 0 {
			o := p.textOptions(face, st.Font.Size, st.LetterGap(), s.Color, smoothingOf(st))
			p.fragment(at, &f, st, append(slices.Clip(o), twod.TextStroke(s.Width)))
		}
	}
	for i, f := range e.b.Lines {
		at := geom.V2(e.at.X+f.Rect.X, e.at.Y+f.Baseline)
		k := slices.IndexFunc(parts, func(s Selected) bool { return s.Line == i })
		if k < 0 || plain == selected {
			draw(at, f, plain)
			continue
		}
		for j, clip := range p.partClips(e, st, f, parts[k]) {
			s := plain
			if j == 1 {
				s = selected
			}
			if clip.W > 0 {
				p.s.PushClip(clip)
				draw(at, f, s)
				p.s.PopClip()
			}
		}
	}
}

// selectionStroke is the stroke of the selected text: the ::selection's
// where it sets one, else the text's own, in the selection's colour
// where the stroke's is currentColor.
func (p *painter) selectionStroke(st *computed.Computed, alpha float32) computed.TextStroke {
	s := st.TextStroke
	switch {
	case st.HasSelectionStroke:
		s = st.SelectionStroke
	case st.HasSelectionText && st.CurrentColor&computed.StrokeCurrent != 0:
		s.Color = st.SelectionText
	}
	s.Color = fade(s.Color, alpha)
	return s
}

// shadows draws the text shadows of fragment f of e's run, the last
// first, those in currentColor in current, else in their own colour.
func (p *painter) shadows(e entry, st *computed.Computed, face *twod.Face, f box.Fragment, shadows []computed.Shadow,
	current color.Color, alpha float32) {
	for i := len(shadows) - 1; i >= 0; i-- {
		sh := shadows[i]
		sc := sh.Color
		if sh.CurrentColor && current.A > 0 {
			sc = current
		}
		for _, t := range taps(sh.Blur) {
			tc := fade(fade(sc, alpha), t.weight)
			if tc.A <= 0 {
				continue
			}
			o := p.textOptions(face, st.Font.Size, st.LetterGap(), tc, smoothingOf(st))
			p.fragment(geom.V2(e.at.X+f.Rect.X+sh.X+t.at.X, e.at.Y+f.Baseline+sh.Y+t.at.Y), &f, st, o)
		}
	}
}

// selectionDecorations draws the ::selection's text-decoration lines
// among lines on the selected parts of e's run, skipping ink and casting
// the selection's shadows as the text's own lines do.
func (p *painter) selectionDecorations(e entry, st *computed.Computed, parts []Selected, lines computed.DecorationLine,
	alpha float32) {
	if len(parts) == 0 || !st.HasSelectionDecoration || st.SelectionDecoration.Line&lines == 0 {
		return
	}
	sel := st.Clone()
	sel.Decorations = []computed.Decoration{{TextDecoration: st.SelectionDecoration, Font: st.Font}}
	if st.HasSelectionShadows {
		sel.TextShadows = st.SelectionShadows
	}
	for _, part := range parts {
		if part.Line < 0 {
			continue
		}
		f := e.b.Lines[part.Line]
		run := *e.b
		run.Lines = e.b.Lines[part.Line : part.Line+1]
		one := e
		one.b = &run
		p.s.PushClip(p.partClips(e, st, f, part)[1])
		p.decorations(one, sel, lines, alpha)
		p.s.PopClip()
	}
}

// words draws text from at as opts draw it, each word separator widened
// by st's word-spacing: whole without one, else word by word, each where
// layout measured it.
func (p *painter) words(at geom.Vec2, text string, st *computed.Computed, opts []twod.TextOption) {
	f := st.Font
	if c, ok := p.fonts.(capsFonts); ok {
		f = c.Caps(f, text)
	}
	runs := f.SmallCaps(text)
	if runs == nil {
		p.wordsIn(at, text, st, f, withFeatures(opts, f))
		return
	}
	p.around, p.amid = [2]string{}, [2]string{}
	// Text placed by its top (alt text, a select's list) sets its small
	// capitals on the baseline of the rest.
	top := p.fonts != nil && !twod.NewText("", opts...).Baseline()
	for _, r := range runs {
		o, y := opts, at.Y
		if r.Font.Size != st.Font.Size {
			o = append(slices.Clip(opts), twod.FontSize(r.Font.Size))
			if top {
				y += p.fonts.Metrics(st.Font).Ascent - p.fonts.Metrics(r.Font).Ascent
			}
		}
		at.X = p.wordsIn(geom.V2(at.X, y), r.Text, st, r.Font, withFeatures(o, r.Font))
	}
}

// fragment draws fragment f of a line at at with words: text shown
// right to left in the order it is read, shaped so and laid out from the
// right, each piece small capitals or a word gap cut placed from where
// the fragment ends.
func (p *painter) fragment(at geom.Vec2, f *box.Fragment, st *computed.Computed, opts []twod.TextOption) {
	shown := f.Text + f.Hyphen
	at.Y = p.snapY(at.Y)
	p.around, p.amid = [2]string{f.Before, f.After}, [2]string{f.Lead, f.Trail}
	defer func() { p.around, p.amid = [2]string{}, [2]string{} }()
	if !f.RTL {
		if f.Unspaced {
			// The space starting its block's text takes no word-spacing.
			at.X -= st.WordGap()
		}
		p.spaced(at, shown, f.Spacing, st, opts)
		return
	}
	opts = append(slices.Clip(opts), twod.RightToLeft())
	font := st.Font
	if c, ok := p.fonts.(capsFonts); ok {
		font = c.Caps(font, shown)
	}
	font.Backwards = true
	runs := font.SmallCaps(shown)
	if runs == nil {
		runs = []computed.CapsRun{{Text: shown, Font: font}}
	} else {
		p.around, p.amid = [2]string{}, [2]string{}
	}
	type piece struct {
		text   string
		opts   []twod.TextOption
		w, gap float32
	}
	var pieces []piece
	var width float32
	gap := st.WordGap()
	for _, r := range runs {
		o := opts
		if r.Font.Size != st.Font.Size {
			o = append(slices.Clip(opts), twod.FontSize(r.Font.Size))
		}
		o = withFeatures(o, r.Font)
		for at := 0; at < len(r.Text); {
			text := r.Text[at:]
			i, after := len(text), float32(0)
			if k := strings.IndexFunc(text, computed.WordSeparator); gap != 0 && k >= 0 {
				_, n := utf8.DecodeRuneInString(text[k:])
				i, after = k+n, gap
			}
			if len(r.Text) > longText && chunkEnd(r.Text, at) < at+i {
				i, after = chunkEnd(r.Text, at)-at, 0
			}
			oi, ctx := p.betweenIn(o, r.Text, at, at+i)
			pc := piece{text[:i], oi, p.advance(st, r.Font, text[:i], oi, ctx) + after, after}
			pieces = append(pieces, pc)
			width += pc.w
			at += i
		}
	}
	long := len(shown) > longText
	left, right := p.across(st, st.Font)
	x := at.X + width
	for _, pc := range pieces {
		x -= pc.w
		if long && (x >= right || x+pc.w <= left) {
			continue
		}
		p.s.Text(geom.V2(x+pc.gap, at.Y), pc.text, pc.opts...)
	}
}

// spaced draws text from at with words, each character spacing gives
// room moved and the pen past it as text-spacing-trim and
// text-autospace have layout measure it. Its pieces are shaped alone:
// what Chrome trims and spaces joins nothing across them.
func (p *painter) spaced(at geom.Vec2, text string, spacing []box.Spacing, st *computed.Computed,
	opts []twod.TextOption) {
	if len(spacing) > 0 {
		p.around, p.amid = [2]string{}, [2]string{}
	}
	from := 0
	for _, s := range spacing {
		if s.At >= len(text) {
			break
		}
		_, n := utf8.DecodeRuneInString(text[s.At:])
		end := s.At + n
		if s.Shift == 0 {
			p.words(at, text[from:end], st, opts)
			at.X += p.textAdvance(st, text[from:end], opts) + s.Space
			from = end
			continue
		}
		p.words(at, text[from:s.At], st, opts)
		at.X += p.textAdvance(st, text[from:s.At], opts)
		p.words(geom.V2(at.X+s.Shift, at.Y), text[s.At:end], st, opts)
		at.X += p.textAdvance(st, text[s.At:end], opts) + s.Space
		from = end
	}
	if from < len(text) {
		p.words(at, text[from:], st, opts)
	}
}

// textAdvance is how far text takes the pen in st, as layout measures it.
func (p *painter) textAdvance(st *computed.Computed, text string, opts []twod.TextOption) float32 {
	if text == "" {
		return 0
	}
	if p.fonts == nil {
		return twod.Measure(text, opts...).X
	}
	return p.fonts.Advance(st.Font, text) + st.Spacing(text)
}

// capsFonts are fonts that know which capitals a face draws itself
// (fonts.Set.Caps).
type capsFonts interface {
	Caps(f computed.Font, text string) computed.Font
}

// withFeatures is opts drawing text shaped with f's OpenType features.
func withFeatures(opts []twod.TextOption, f computed.Font) []twod.TextOption {
	if f.Features == "" {
		return opts
	}
	return append(slices.Clip(opts), twod.Features(f.Features))
}

// wordsIn is words in font f, a part of st's text small capitals cut, and
// returns where the text after it starts.
func (p *painter) wordsIn(at geom.Vec2, text string, st *computed.Computed, f computed.Font,
	opts []twod.TextOption) float32 {
	if st.WordGap() == 0 {
		return at.X + p.stretch(at, text, 0, len(text), st, f, opts)
	}
	if len(text) > longText {
		return at.X + p.longWords(at, text, st, f, opts)
	}

	return at.X + p.spacedWords(at, text, 0, len(text), st, f, opts)
}

// spacedWords draws text[from:to] word by word, st's word gap after each
// separator, and returns how far it takes the text after it.
func (p *painter) spacedWords(
	at geom.Vec2,
	text string,
	from, to int,
	st *computed.Computed,
	f computed.Font,
	opts []twod.TextOption,
) float32 {
	start := at.X
	for from < to {
		rest := text[from:to]
		i := strings.IndexFunc(rest, computed.WordSeparator)
		if i < 0 {
			at.X += p.stretch(at, text, from, to, st, f, opts)
			break
		}
		if i > 0 {
			at.X += p.stretch(at, text, from, from+i, st, f, opts)
		}

		_, n := utf8.DecodeRuneInString(rest[i:])
		o, ctx := p.betweenIn(opts, text, from+i, from+i+n)
		at.X += p.advance(st, f, rest[i:i+n], o, ctx) + st.WordGap()
		from += i + n
	}

	return at.X - start
}

// betweenIn is between, but for a part of a long text: only the text near it
// is read (chunkShaping).
func (p *painter) betweenIn(opts []twod.TextOption, text string, a, b int) ([]twod.TextOption, shaping) {
	if len(text) <= longText {
		return p.between(opts, text, a, b)
	}

	sh := p.chunkShaping(text, a, b, 0, len(text))

	return sh.with(opts), sh
}

// stretch draws text[from:to], shaped with the text round it, and returns
// how far it takes the text after it.
func (p *painter) stretch(
	at geom.Vec2,
	text string,
	from, to int,
	st *computed.Computed,
	f computed.Font,
	opts []twod.TextOption,
) float32 {
	if len(text) > longText {
		return p.longStretch(at, text, from, to, st, f, opts)
	}

	o, ctx := p.between(opts, text, from, to)
	p.s.Text(at, text[from:to], o...)

	return p.advance(st, f, text[from:to], o, ctx)
}

// shaping is the text round a part of a fragment drawn: before and
// after, which it is shaped between, and lead and trail, which it is
// shaped as one with.
type shaping struct{ before, after, lead, trail string }

// between is opts shaping text[a:b] with the rest of text and the text
// round the fragment drawn, where the fragment has any, and that text.
// Where the fragment is shaped as one with the text beside it, so is
// text[a:b] with the rest of text; elsewhere it is shaped between it.
func (p *painter) between(opts []twod.TextOption, text string, a, b int) ([]twod.TextOption, shaping) {
	switch {
	case p.amid != [2]string{}:
		sh := shaping{p.around[0], p.around[1], p.amid[0] + text[:a], text[b:] + p.amid[1]}
		return append(slices.Clip(opts), twod.Between(sh.before, sh.after), twod.Amid(sh.lead, sh.trail)), sh
	case p.around != [2]string{}:
		sh := shaping{before: p.around[0] + text[:a], after: text[b:] + p.around[1]}
		return append(slices.Clip(opts), twod.Between(sh.before, sh.after)), sh
	}
	return opts, shaping{}
}

// advance is how far s in f, shaped with the text ctx holds, takes the
// text after it, its letters spaced: by layout's fonts, or without them
// by the face opts draw it in.
func (p *painter) advance(st *computed.Computed, f computed.Font, s string, opts []twod.TextOption,
	ctx shaping) float32 {
	if p.fonts == nil {
		return twod.Measure(s, opts...).X
	}
	w := p.fonts.Advance(f, s)
	wf, whole := p.fonts.(box.WholeFonts)
	cf, joins := p.fonts.(box.ContextFonts)
	switch {
	case whole && (ctx.lead != "" || ctx.trail != ""):
		w = wf.AdvanceAmid(f, s, ctx.lead, ctx.trail, ctx.before, ctx.after)
	case joins && ctx != shaping{}:
		w = cf.AdvanceIn(f, s, ctx.before, ctx.after)
	}
	gap := st.LetterGap()
	if gap == 0 {
		return w
	}

	return w + gap*float32(textshape.LetterSpaced(ctx.before+ctx.lead, s))
}

// selectionColors are the ::selection of the element st styles: its
// background-color and its color. A rule that sets either leaves the
// other as CSS has it, no background and the text's own colour; with no
// rule they are the system's, its background blended with white as Chrome
// on macOS blends it, else Chrome's there, greyed while the window is
// inactive, and the text keeps its colour where the system gives it none.
func (p *painter) selectionColors(st *computed.Computed, text color.Color, alpha float32) (color.Color, color.Color) {
	if !st.HasSelection && !st.HasSelectionText {
		back, sys := pageSelection, p.system.Background
		if p.inactive {
			back, sys = inactiveSelection, p.system.Inactive
		}
		if sys.A > 0 {
			back = blendWithWhite(sys)
		}
		if p.system.Text.A > 0 {
			text = fade(p.system.Text, alpha)
		}
		return fade(back, alpha), text
	}
	var back color.Color
	if st.HasSelection {
		back = fade(st.SelectionColor, alpha)
	}
	if st.HasSelectionText {
		text = fade(st.SelectionText, alpha)
	}
	return back, text
}

// blendWithWhite is c made as translucent as it can be, from 60% to 80%
// opaque, and still show as c over white, as Chrome draws a system's
// selection colour (Color::BlendWithWhite): a colour too dark for that
// keeps 80%, its channels clamped. A translucent colour stays as it is.
func blendWithWhite(c color.Color) color.Color {
	if c.A < 1 {
		return c
	}
	srgb := c.SRGB()
	var ch [3]int
	alpha := 153
	for ; alpha <= 204; alpha += 17 {
		a := float32(alpha) / 255
		negative := false
		for i, v := range srgb {
			ch[i] = int(float32(int(v*255+0.5)-(255-alpha)) / a)
			negative = negative || ch[i] < 0
		}
		if !negative {
			break
		}
	}
	alpha = min(alpha, 204)
	return color.RGB8(clamp8(ch[0]), clamp8(ch[1]), clamp8(ch[2])).Alpha(float32(alpha) / 255)
}

func clamp8(v int) uint8 { return uint8(max(0, min(255, v))) }

// highlight draws the selection behind a text run's selected parts and
// returns the colour their text takes.
func (p *painter) highlight(e entry, st *computed.Computed, parts []Selected, text color.Color,
	alpha float32) color.Color {
	back, ink := p.selectionColors(st, text, alpha)
	if back.A > 0 && !p.lineSelecting {
		for _, s := range parts {
			p.s.Rect(p.snap(geom.Rect{X: e.at.X + s.Rect.X, Y: e.at.Y + s.Rect.Y, W: s.Rect.W, H: s.Rect.H}), back)
		}
	}
	return ink
}

// recoloured draws a text run whose selected parts take the colour ink:
// each line's text in c outside its part and in ink inside it.
func (p *painter) recoloured(e entry, st *computed.Computed, face *twod.Face, parts []Selected, c, ink color.Color) {
	plain := p.textOptions(face, st.Font.Size, st.LetterGap(), c, smoothingOf(st))
	for i, f := range e.b.Lines {
		at := geom.V2(e.at.X+f.Rect.X, e.at.Y+f.Baseline)
		k := slices.IndexFunc(parts, func(s Selected) bool { return s.Line == i })
		if k < 0 {
			p.fragment(at, &f, st, plain)
			continue
		}
		for j, clip := range p.partClips(e, st, f, parts[k]) {
			drawn := c
			if j == 1 {
				drawn = ink
			}
			if clip.W <= 0 || drawn.A <= 0 {
				continue
			}
			p.s.PushClip(clip)
			p.fragment(at, &f, st, p.textOptions(face, st.Font.Size, st.LetterGap(), drawn, smoothingOf(st)))
			p.s.PopClip()
		}
	}
}

// partClips are the clips the selected part of fragment f of e's run
// cuts its line in: before the part, the part, and after it, each with
// room above and below for what glyphs draw outside the line, the part
// taking what its glyphs draw past the fragment's start or end where it
// reaches them.
func (p *painter) partClips(e entry, st *computed.Computed, f box.Fragment, part Selected) [3]geom.Rect {
	reach := st.Font.Size
	line := geom.Rect{X: e.at.X + f.Rect.X - reach, Y: e.at.Y + f.Rect.Y - reach, W: f.Rect.W + 2*reach,
		H: f.Rect.H + 2*reach}
	in := line
	const near = 0.01
	if left := e.at.X + part.Rect.X; left > e.at.X+f.Rect.X+near {
		in.W -= left - in.X
		in.X = left
	}
	if right := e.at.X + part.Rect.X + part.Rect.W; right < e.at.X+f.Rect.X+f.Rect.W-near {
		in.W = right - in.X
	}
	return [3]geom.Rect{
		{X: line.X, Y: line.Y, W: in.X - line.X, H: line.H},
		in,
		{X: in.X + in.W, Y: line.Y, W: line.X + line.W - in.X - in.W, H: line.H},
	}
}

// textKey is what a text run's drawing options depend on.
type textKey struct {
	face           *twod.Face
	size, tracking float32
	color          color.Color
	smoothing      smoothing
}

// smoothing is a text's -webkit-font-smoothing: its stems darkened as
// Chrome's by default, at their exact coverage, or unsmoothed.
type smoothing uint8

const (
	smoothDarkened smoothing = iota
	smoothExact
	smoothNone
)

func smoothingOf(st *computed.Computed) smoothing {
	switch {
	case st.PixelText:
		return smoothNone
	case st.ExactText:
		return smoothExact
	}
	return smoothDarkened
}

// textOpts are the options of the texts drawn without a face. A face's
// are kept with the face (draw.Kept), each made once so a frame boxes
// none, up to maxTextOpts a face, then starting over: a Document's faces
// and their atlases go when it does, where one cache for every face held
// them.
//
//nolint:gochecknoglobals // a cache every paint shares, under its mutex
var (
	textOpts   any
	textOptsMu sync.Mutex
)

const maxTextOpts = 4096

// textOptions are textOptions', the last ones kept on p, as runs in a
// row mostly share their look.
func (p *painter) textOptions(face *twod.Face, size, tracking float32, c color.Color, how smoothing) []twod.TextOption {
	k := textKey{face, size, tracking, c, how}
	if p.lastText.opts == nil || p.lastText.key != k {
		p.lastText.key, p.lastText.opts = k, textOptions(face, size, tracking, c, how)
	}
	return p.lastText.opts
}

// textOptions are the options that draw text in face at size, tracked,
// in c, from its baseline, smoothed as how says.
func textOptions(face *twod.Face, size, tracking float32, c color.Color, how smoothing) []twod.TextOption {
	k := textKey{face, size, tracking, c, how}
	textOptsMu.Lock()
	defer textOptsMu.Unlock()
	kept := &textOpts
	if of := draw.Kept(face); of != nil {
		kept = of
	}
	made, _ := (*kept).(map[textKey][]twod.TextOption)
	if o, ok := made[k]; ok {
		return o
	}
	if made == nil || len(made) >= maxTextOpts {
		made = map[textKey][]twod.TextOption{}
		*kept = made
	}
	o := smoothed([]twod.TextOption{
		twod.Typeface(face), twod.FontSize(size), twod.Tracking(tracking), twod.Baseline(), twod.Color(c),
	}, how)
	made[k] = o
	return o
}

// smoothed is o drawing its glyphs as how says.
func smoothed(o []twod.TextOption, how smoothing) []twod.TextOption {
	switch how {
	case smoothNone:
		return append(o, twod.Pixelated())
	case smoothExact:
		return append(o, twod.ExactCoverage())
	case smoothDarkened:
	}
	return o
}

type tap struct {
	at     geom.Vec2
	weight float32
}

// taps share a text shadow's ink out over copies of the text: one for a
// sharp shadow, else a grid over ±1.5 sigma (half the blur) weighted by
// the Gaussian, so a blur is drawn without blurring glyphs.
func taps(blur float32) []tap {
	if blur <= 0 {
		return sharpTap
	}
	tapsMu.Lock()
	defer tapsMu.Unlock()
	if t, ok := blurTaps[blur]; ok {
		return t
	}
	t := blurredTaps(blur)
	blurTaps[blur] = t
	return t
}

// sharpTap is a sharp shadow's one tap; blurTaps keeps a blurred one's, by
// its blur.
//
//nolint:gochecknoglobals // a cache every paint shares, under its mutex
var (
	sharpTap = []tap{{weight: 1}}
	blurTaps = map[float32][]tap{}
	tapsMu   sync.Mutex
)

func blurredTaps(blur float32) []tap {
	sigma := blur / 2
	k := int(min(max(float32(math.Ceil(float64(sigma))), 1), 3))
	step := 1.5 * sigma / float32(k)
	var out []tap
	var sum float32
	for y := -k; y <= k; y++ {
		for x := -k; x <= k; x++ {
			at := geom.V2(float32(x)*step, float32(y)*step)
			w := geom.Exp(-(at.X*at.X + at.Y*at.Y) / (2 * sigma * sigma))
			out = append(out, tap{at, w})
			sum += w
		}
	}
	for i := range out {
		out[i].weight /= sum
	}
	return out
}

// faceOf is the face that draws f: Faces', else Go.
func (p *painter) faceOf(f computed.Font) *twod.Face {
	if p.face != nil {
		if face := p.face(f); face != nil {
			return face
		}
	}
	return twod.Regular()
}

// placeholderAlpha is what a placeholder keeps of its colour when no
// ::placeholder rule gives it one.
const placeholderAlpha = 0.54

// placeholder reports whether run is the placeholder its element shows.
func placeholder(run *box.Box) bool {
	if run.Node == nil {
		return false
	}
	for a := run.Parent; a != nil; a = a.Parent {
		if a.Kind == box.Element && a.Node != nil {
			d := dom.Data(a.Node)
			return d.Placeholder() && d.Shadow() == run.Node
		}
	}
	return false
}
