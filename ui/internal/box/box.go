// Package box is the box tree: what layout produces from the styled node
// tree and paint, hit testing and Document.BorderBox read.
package box

import (
	"iter"
	"math"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// Kind is what generated a box.
type Kind uint8

const (
	// Element is an element's principal box.
	Element Kind = iota
	// AnonymousBlock wraps inline content beside blocks.
	AnonymousBlock
	// TextRun is a text node's box; its Lines hold the text.
	TextRun
	// Marker is a summary's disclosure triangle, an inline box at the start
	// of its first line as wide as Chrome's ::marker; Node is the summary.
	Marker
	// Viewport is the viewport of a Document whose viewport scrolls, above
	// the root element's box: a scroll container as big as the viewport,
	// its Style the root's Viewport. Node is the root element, which
	// keeps its scroll offset.
	Viewport
	// ControlPart is the inner element of a progress or a meter, or the
	// slider container of a range, among the control's ::before and
	// ::after: the box its parts are drawn in. Node is nil.
	ControlPart
)

// Edges is a resolved margin, border or padding, in points.
type Edges struct{ Top, Right, Bottom, Left float32 }

func (e Edges) Horizontal() float32 { return e.Left + e.Right }
func (e Edges) Vertical() float32   { return e.Top + e.Bottom }

// Fragment is a piece of one line of text, in the box's space.
type Fragment struct {
	Text string
	// Rect is the line box's part the text covers; Baseline is its
	// baseline's y.
	Rect     geom.Rect
	Baseline float32
	// Start is where Text starts in its node's text as laid out, in
	// characters: the text translated and cased, its white space not yet
	// collapsed, so a selection finds a fragment's characters in the node.
	Start int32
	// Ellipsis is set on the "…" of a line cut there, a fragment of its own that shows
	// no character of the node: Start is where the text is cut.
	Ellipsis bool
	// Hyphen is shown after Text where its line breaks at a soft hyphen:
	// hyphenate-character's string, its room in Rect.
	Hyphen string
	// RTL is set when Text is shown right to left: Shown has it from the left.
	RTL bool
	// Unspaced is set when Text starts with a space that starts its block's
	// text: word-spacing does not widen that one, as in Chrome.
	Unspaced bool
	// Style is the text's style on a first line a ::first-line styles; nil
	// where the run's own draws it, or for an ellipsis its block's.
	Style *computed.Computed
	// Before and After are the text of the paragraph round Text, which it
	// is shaped between, where a letter of Text may join theirs; empty
	// elsewhere. Where Lead or Trail is set, they are the text round them.
	Before, After string
	// Spacing is the room text-spacing-trim and text-autospace give
	// characters of Text, in Rect, by their byte, in order; nil for none.
	Spacing []Spacing
	// Lead and Trail are the text beside Text on its line that Chrome
	// shapes as one with it, the runs on either side sharing its font and
	// spacing across edges that take no room: Text draws the glyphs whose
	// clusters start in it, a ligature or a kerned pair across an element's
	// edge the first element's.
	Lead, Trail string
}

// Shown is f's text as it is drawn from the left: right to left text reversed, by
// grapheme, its brackets mirrored.
func (f *Fragment) Shown() string {
	if !f.RTL {
		return f.Text
	}
	return shownRTL(f.Text)
}

// Box is one box. Positions are relative to the parent box's border box,
// before scrolling, as Taffy's are.
type Box struct {
	Kind Kind
	// Node is the element or text node, nil for anonymous boxes.
	Node *dom.Node
	// Style is Node's computed style. An anonymous box's is Initial()
	// with its parent's Text, so nothing paints the parent's background
	// or border twice.
	Style    *computed.Computed
	Parent   *Box
	Children []*Box
	// Pos is the border box's top-left in the parent's border box; Size
	// is the border box's size.
	Pos     geom.Vec2
	Size    geom.Vec2
	Margin  Edges
	Border  Edges
	Padding Edges
	// Content is the size of the scrollable overflow, and Scroll the
	// node's dom Scroll offset clamped to it by layout, from ScrollStart
	// to ScrollStart plus what Content leaves past the scrollport. A box
	// that scrolls from its end (direction rtl, a reversed flex box) has a
	// ScrollStart below zero by what overflows its start, and scrolls from
	// zero towards it, as Chrome's scrollLeft.
	Content     geom.Vec2
	Scroll      geom.Vec2
	ScrollStart geom.Vec2
	// Scrollbar is the room the box's scrollbars take along its right and bottom
	// padding edges: overflow: scroll's, and auto's once the content overflows.
	Scrollbar geom.Vec2
	// Sticky is how far position: sticky moved the box from its place in the
	// flow, or how far a fixed or absolutely positioned box moved to stay put
	// in a scrolled Viewport and in the scrolled elements between it and its
	// containing block; Pos includes it.
	Sticky geom.Vec2
	// Escapes is set on an absolutely or fixed positioned box and on each
	// box above it up to its containing block: what it draws lies where
	// that containing block placed it, outside these boxes' own overflow.
	Escapes bool
	// Ink bounds what the box and the boxes under it draw and can be hit
	// at, in the box's space: their border boxes, shadows, outlines and
	// text. Loose is set when no rectangle bounds them where paint tests
	// it: the box, or one under it, is placed from elsewhere, moves
	// without a layout, is transformed, or is one paint looks for wherever
	// it lies. Paint works both out (Tree.Inked) and skips a box that is
	// not Loose where its Ink is out of view or misses the pointer.
	Ink   geom.Rect
	Loose bool
	// Settled is set while Ink and what paint sets with it stand for the
	// box as laid out. A box that is not has none above it that is
	// (Unsettle).
	Settled bool
	// Loading is set on an element whose picture was on its way when it was laid out: nothing
	// stands for it.
	Loading bool
	// Group is set with Ink on an element paint draws, with all it holds,
	// as one picture its descendants read: one an element under it mixes
	// with (mix-blend-mode), or the backdrop root an element under it
	// filters what lies behind it up to (backdrop-filter).
	Group bool
	// Canvas is set with Ink on an element that is or holds a canvas or
	// an iframe, which draw in their own colours: opacity fades it as one
	// picture.
	Canvas bool
	// Blends and Backdrops are set with Ink where the box, or one under
	// it, mixes or filters its backdrop in a group above the box.
	Blends, Backdrops bool
	// TopReads is set with Ink where a box of the top layer under it mixes with or filters
	// the page. That one is drawn over the page, free of all that holds it, so no element
	// between them is its group.
	TopReads bool
	// Rise and HeldRise are set with Ink. Rise is how high the box, or one
	// under it, may stack in the stacking context round it: one more than
	// the highest z-index, zero where all of it paints with the flow or
	// under it. HeldRise is that of the boxes under it alone. Paint finds
	// by them where a scroller's bars go without a walk of what it scrolls.
	Rise, HeldRise uint32
	// Lines is a TextRun's text, laid out.
	Lines []Fragment
	// Picture is the address of the picture a Marker shows, its item's
	// list-style-image, "" for its text or its bullet; Gradient the
	// gradient it shows in its place.
	Picture  string
	Gradient *computed.Gradient
	// Area is what a Marker of a bullet or a picture takes the pointer
	// over, in its box's space, as Chrome's: its inline box on the line,
	// wider than the bullet; zero where that is its box.
	Area geom.Rect
	// Fragments is an inline element's border box on each line it spans,
	// in the box's space: the first holds its left edge and the last its
	// right, as Chrome's getClientRects. With Broken they are a block's
	// parts in the columns that cut it, the first holding its top edge and
	// the last its bottom; Pos and Size are then their union's, as Chrome's
	// getBoundingClientRect.
	Fragments []geom.Rect
	Broken    bool
	// Ends, where set, is which of an inline element's left and right
	// edges each of its Fragments holds, in place of the first and the
	// last: one bidi reorders is in parts on a line, each of a line's
	// parts left to right, its start edge on the part holding its first
	// content and its end edge on the one holding its last; one right to
	// left holds its right edge on its first line (CSS 2.1 §8.6).
	Ends []Ends
	// Hidden is how many of an inline element's last Fragments lie on lines
	// past the last a line-clamp shows: laid out, never drawn nor hit.
	Hidden int
	// Columns is a multi-column container's columns, nil for any other box.
	Columns *Columns
	// Grid is a grid container's tracks, nil for any other box.
	Grid *GridTracks
	// Baseline is the first baseline's y, for alignment.
	Baseline float32
	// Wrap is the room a table's captions take inside its box, above and below
	// its grid: its background, border and shadows frame the box less it, as
	// Chrome's table wrapper leaves the captions out.
	Wrap Edges
	// Cut marks a table cell a collapsed row or column narrowed: what it
	// holds is clipped to its padding box, as Chrome clips it.
	Cut bool
	// Discarded marks a box after the last line a line-clamp shows: laid
	// out, never drawn.
	Discarded bool
	// CutsFloats marks a box whose line-clamp has hidden lines: the floats of its
	// flow are drawn down to the end of its content box, as Chrome cuts them. One
	// that clamps by -webkit-line-clamp cuts none.
	CutsFloats bool
	// Option is the position option an element placed by its anchors took, nil for others.
	Option *PositionOption
	// Held marks a box an inline element holds and does not draw: a block that cuts the
	// element, an absolute box, a float. It is drawn in the box round the element, and
	// fades with the element all the same (HeldIn).
	Held bool
	// Stacked marks a block a positioned inline element cut round it holds: it stacks
	// with that element, at its z-index StackZ (0 for auto), as Chrome paints it.
	Stacked bool
	StackZ  int
	// Shuffled marks a box whose children may stand in another order than the document has
	// them: floats ahead of the lines round them; the texts and inline elements of its lines,
	// then what is out of the flow among them, then the inline-blocks. Those that share a
	// layer are drawn in the order of the document. It marks a flex or grid container whose
	// items have an order too, which are drawn by it first.
	Shuffled bool
	// Parts are those of an inline element blocks cut, this box only saying where the
	// element is: nil for any other.
	Parts *Parts
	// Collapsed is the borders of a table that collapses them, which it
	// draws over its cells: nil for any other box.
	Collapsed []Edge
}

// GridTracks are a grid container's columns and rows as laid out.
type GridTracks struct {
	Columns, Rows GridAxis
}

// GridAxis is one axis of a grid's tracks: each track's size from the first, Implicit of
// them before the explicit grid, and the names its track list gives each line of the
// explicit grid from its first.
type GridAxis struct {
	Sizes    []float32
	Implicit int
	Names    [][]string
}

// Columns are a multi-column container's columns, side by side from its
// content box's start (its right under direction rtl), each Width wide and Gap apart, in rows the blocks
// spanning them cut.
type Columns struct {
	Width, Gap float32
	Rows       []ColumnRow
}

// ColumnRow is a row of columns: Count of them hold content, each
// Height high, Top down from the content box's top.
type ColumnRow struct {
	Count       int
	Top, Height float32
}

// Parts are the boxes that draw an inline element blocks cut in parts, behind one pointer
// as few boxes have any.
type Parts struct {
	Boxes []*Box
}

// HeldIn are the inline elements that hold b: those between it and the box it is drawn in,
// the innermost first. None for a box that is not Held.
func (b *Box) HeldIn() iter.Seq[*dom.Node] {
	return func(yield func(*dom.Node) bool) {
		if !b.Held {
			return
		}

		drawnIn := b.Parent
		for drawnIn != nil && drawnIn.Node == nil {
			drawnIn = drawnIn.Parent
		}
		for n := dom.DrawnIn(b.Node); n != nil && (drawnIn == nil || n != drawnIn.Node); n = dom.DrawnIn(n) {
			st := dom.Data(n).Shown
			if st != nil && st.Display == computed.Inline && !yield(n) {
				return
			}
		}
	}
}

// Overflows reports whether content of a length is more than a scrollport of
// length port shows, for it to scroll and have a bar: longer once both are
// rounded to whole pixels, halves up, as measured in Chrome 158.
func Overflows(content, port float32) bool {
	return wholePixels(content) > wholePixels(port)
}

func wholePixels(length float32) float64 { return math.Floor(float64(length) + 0.5) }

// ClampScroll is off kept within what a scrollport of size port scrolls
// over content of size content starting at start, a box's ScrollStart: not
// at all along an axis its content does not overflow.
func ClampScroll(off, start, content, port geom.Vec2) geom.Vec2 {
	room := geom.Vec2{}
	if Overflows(content.X, port.X) {
		room.X = max(content.X-port.X, 0)
	}
	if Overflows(content.Y, port.Y) {
		room.Y = max(content.Y-port.Y, 0)
	}

	return geom.Vec2{
		X: min(max(off.X, start.X), start.X+room.X),
		Y: min(max(off.Y, start.Y), start.Y+room.Y),
	}
}

// Unsettle has paint work the ink of b out again, and that of the boxes
// above it, which hold it.
func (b *Box) Unsettle() {
	b.Settled = false
	for a := b.Parent; a != nil && a.Settled; a = a.Parent {
		a.Settled = false
	}
}

// DropInk has paint work the ink of every box of t out again.
func (t *Tree) DropInk() { t.Inked, t.InkKept = false, false }

// Append adds children to b.
func (b *Box) Append(children ...*Box) {
	for _, c := range children {
		c.Parent = b
	}
	b.Children = append(b.Children, children...)
}

// Transformable reports whether a transform turns b, as CSS Transforms
// says: an element's box, but not an inline element's, which lies on
// its lines in Fragments, nor a ruby's or one of its parts', as Chrome
// draws them.
func (b *Box) Transformable() bool {
	if b.Kind != Element {
		return false
	}
	if b.Style != nil {
		part := b.Style.Ruby
		if part != computed.NoRubyPart {
			return false
		}
	}
	inline := len(b.Fragments) > 0 && !b.Broken

	return !inline
}

// Rect is the border box in the root's space, scrolling applied.
func (b *Box) Rect() geom.Rect {
	p := b.Pos
	for a := b.Parent; a != nil; a = a.Parent {
		p = p.Add(a.Pos).Sub(a.Scroll)
	}
	return geom.Rect{X: p.X, Y: p.Y, W: b.Size.X, H: b.Size.Y}
}

// ContentRect is the content box, relative to the border box.
func (b *Box) ContentRect() geom.Rect {
	return geom.Rect{
		X: b.Border.Left + b.Padding.Left,
		Y: b.Border.Top + b.Padding.Top,
		W: b.Size.X - b.Border.Horizontal() - b.Padding.Horizontal(),
		H: b.Size.Y - b.Border.Vertical() - b.Padding.Vertical(),
	}
}

// Tree is a laid-out tree and each element's principal box. Root is the
// root element's box, or the Viewport box holding it.
type Tree struct {
	// Within is where the point of the last hit test falls in the border box it found, from its
	// corner, as that box is before any transform.
	Within geom.Vec2
	// Anchored are the elements anchors place, whose places a scroll
	// moving their anchors changes: only a layout brings them up to date.
	Anchored []*dom.Node
	Root     *Box
	// Of is each node's box. A retained layout updates one map in place, so it holds the
	// latest layout's alone: Written are the nodes that layout gave a box, or whose kept
	// box isn't where their Placed points, and Dropped those it took out of it.
	Of      map[*dom.Node]*Box
	Written []*dom.Node
	Dropped []*dom.Node
	// Live are the scroll containers, the sticky boxes and the fixed ones a
	// Viewport holds, parents first: what can change
	// without a layout; Applied is each one's scroll and sticky offsets as the last layout
	// or refresh left them.
	Live    []*Box
	Applied [][2]geom.Vec2
	// ViewportScrolled is set by Refresh when the viewport's own scroll
	// changed, Shifted when any other live box moved, those boxes in Moved,
	// until the Document settles them at its next frame (decision 0286).
	ViewportScrolled, Shifted bool
	Moved                     []*Box
	// ScrollerMoved is set by Refresh when a scroller other than the
	// viewport scrolled: its content moved inside its box, which no
	// placement of the box draws.
	ScrollerMoved bool
	// Remembering are the element boxes of contain-intrinsic-size: auto
	// on an axis, whose content boxes a rendering keeps as their last
	// remembered sizes.
	Remembering []*Box
	// Inked is set once paint has worked out every box's Ink and Loose
	// for the tree as it stands. A layout's tree starts without; whatever
	// else changes a box's size, its place or the style it is shown with,
	// but a scroll, clears it (DropInk).
	Inked bool
	// InkKept is set while the ink of the tree's Settled boxes is right:
	// with Inked, and on the tree of a retained layout that followed one,
	// whose other boxes alone paint then works out.
	InkKept bool
	// NoTopLayer is set by the Document while nothing is in the top layer:
	// paint then never walks the tree looking for its boxes.
	NoTopLayer bool
	// Grouped is set with Inked when the page itself is such a group: an
	// element mixes with, or filters, what the page drew under it.
	Grouped bool
	// Kept tells what the layout that made the tree keeps for the next one, nil for one that
	// keeps nothing.
	Kept Kept
}

// Kept is what a layout keeps for the next one, beside the boxes.
type Kept interface {
	Held() Held
}

// Held is how much of it there is: the elements it is of, and its bytes.
type Held struct {
	Elements, Bytes int
}

// Metrics are a font's vertical metrics at a size, in points: CSS's
// normal line height is Ascent+Descent+LineGap, and XHeight and CapHeight
// are how tall a lowercase x and a capital stand, unrounded. Underline is
// how far below the baseline the face's own underline begins and
// UnderlineThickness how thick it is, set when Underlined; EmAscent is
// the share of the em box above the baseline, 0 when unknown.
type Metrics struct {
	Ascent, Descent, LineGap, XHeight, CapHeight float32
	Underline, UnderlineThickness                float32
	Underlined                                   bool
	EmAscent                                     float32
}

// Fonts measures text for layout, which knows no faces: the root package
// implements it over twod's.
type Fonts interface {
	Metrics(f computed.Font) Metrics
	// Advance is the width of text on one line, letter spacing apart.
	Advance(f computed.Font, text string) float32
}

// ContextFonts is Fonts that shapes text with the text round it, as
// HarfBuzz's buffer context: AdvanceIn is Advance for text between
// before and after, whose letters it may join (an Arabic word cut by an
// element).
type ContextFonts interface {
	AdvanceIn(f computed.Font, text, before, after string) float32
}

// WholeFonts is Fonts that shapes text as one with the text beside it:
// AdvanceAmid is the advance of text's own glyphs, lead+text+trail
// shaped as one text between before and after, a glyph text's where its
// cluster starts in it.
type WholeFonts interface {
	AdvanceAmid(f computed.Font, text, lead, trail, before, after string) float32
}

// CaretFonts is Fonts that places carets: Carets is where one stands
// before each character of text and after its last, shaped as
// WholeFonts.AdvanceAmid shapes it, a ligature's advance shared evenly
// among the characters it draws; starts reports where a glyph's cluster
// starts, which a ligature's characters but its first don't.
type CaretFonts interface {
	Carets(f computed.Font, text, lead, trail, before, after string) (xs []float32, starts []bool)
}

// InkFonts is Fonts that knows where glyphs' ink is: Intercepts are the
// stretches of x where the glyphs of text, drawn from 0 on its baseline
// with letter points after each character and word after each word
// separator, cross the band from top to bottom below the baseline, one a
// glyph; none for the glyphs of characters whose ink Chrome leaves whole
// under text-decoration-skip-ink: all, or auto unless all (fonts.SkipsInk).
type InkFonts interface {
	Intercepts(f computed.Font, text string, letter, word, top, bottom float32, all bool) [][2]float32
}

// FallbackFonts is Fonts that draws some characters from other faces:
// FallbackMetrics are the largest metrics of the faces besides f's that
// draw text, false when f's own face draws it all. Chrome stretches a
// line to fit them, not the inline box holding them.
type FallbackFonts interface {
	FallbackMetrics(f computed.Font, text string) (Metrics, bool)
}

// HanFonts is Fonts that knows what text-spacing-trim reads of a
// full-width punctuation mark's glyph: HanGlyph is r's glyph in the face
// drawing it in f, standing upright in a vertical line when upright, its
// trim then the face's vhal.
type HanFonts interface {
	HanGlyph(f computed.Font, r rune, upright bool) HanGlyph
}

// ContextualHanFonts is HanFonts that knows a face's own contextual
// spacing (chws), which Chrome spaces full-width punctuation by in place
// of its rules: HanPair is what it does to a in fa and b in fb side by
// side, ok false unless one face with chws draws both at one size.
type ContextualHanFonts interface {
	HanPair(fa computed.Font, a rune, fb computed.Font, b rune) (HanAdjust, HanAdjust, bool)
}

// HanAdjust is how far a face's spacing moves a glyph and what it takes
// off its advance, in points.
type HanAdjust struct{ Shift, Narrow float32 }

// HanGlyph is what text-spacing-trim reads of a glyph, in points at its
// size.
type HanGlyph struct {
	// Halt is set when the face has the halt feature, which sets
	// full-width punctuation half its width: Shift is how far it moves
	// this glyph and Narrow how much it takes off its advance (both
	// negative, 0 for a glyph it leaves).
	Halt          bool
	Shift, Narrow float32
	// Ink is where the glyph's ink stands in its advance: InkLeft in its
	// left half, InkCentred in its middle half, else InkElsewhere; Full
	// is set when the advance is an em.
	Ink  Ink
	Full bool
}

// Ends is which of an inline element's left and right edges one of its
// Fragments holds.
type Ends uint8

const (
	LeftEnd Ends = 1 << iota
	RightEnd
)

// Ink is where a glyph's ink stands in its advance.
type Ink uint8

const (
	InkElsewhere Ink = iota
	InkLeft
	InkCentred
)

// Spacing is the room text-spacing-trim and text-autospace give a
// character of a Fragment's Text, the one starting at byte At: its glyph
// is drawn Shift from where the pen stands, and the pen moves Space
// further than its advance after it.
type Spacing struct {
	At           int
	Shift, Space float32
}

// VerticalFonts is Fonts that knows its faces' vertical metrics (vhea, vmtx, VORG):
// Upright is how one grapheme cluster standing in a vertical line is set in its glyphs
// for vertical lines (vert), how far it takes down the line and how far below the top of
// that room its baseline stands; ok false when its face has none.
type VerticalFonts interface {
	Upright(f computed.Font, cluster string) (advance, baseline float32, ok bool)
}

// Upright is how cluster, standing in a vertical line in f, is set: by its face's
// vertical metrics, or else, as Chrome's, in a room of its ascent and descent with its
// baseline the ascent below its top.
func Upright(fonts Fonts, f computed.Font, cluster string) (float32, float32) {
	if v, ok := fonts.(VerticalFonts); ok {
		if a, b, has := v.Upright(f, cluster); has {
			return a, b
		}
	}
	m := fonts.Metrics(f)
	return m.Ascent + m.Descent, m.Ascent
}

// Images gives layout the natural size of a replaced element's picture,
// such as an img's src, in points; ok false when there is none.
type Images interface {
	ImageSize(url string) (size geom.Vec2, ok bool)
}

// Intrinsic is what a picture asks to be sized by. One of pixels asks
// for its size; one drawn from shapes may ask for a width, a height and
// proportions, any of them or none, and takes the rest from where it is
// shown.
type Intrinsic struct {
	// Width and Height are in points, 0 where the picture asks for none.
	Width, Height float32
	// Ratio is its width over its height, 0 when its sides don't hold
	// each other.
	Ratio float32
}

// Sized is the intrinsic size of a picture of size pixels.
func Sized(size geom.Vec2) Intrinsic {
	i := Intrinsic{Width: size.X, Height: size.Y}
	if size.X > 0 && size.Y > 0 {
		i.Ratio = size.X / size.Y
	}
	return i
}

// Proportions are the picture's as a width and a height, its own where
// it asks for both, zero when it has none.
func (i Intrinsic) Proportions() geom.Vec2 {
	switch {
	case i.Ratio <= 0:
		return geom.Vec2{}
	case i.Width > 0 && i.Height > 0:
		return geom.V2(i.Width, i.Height)
	}
	return geom.V2(i.Ratio, 1)
}

// Natural is the size the picture takes where nothing else sizes it but
// an area it is shown in, CSS's default sizing: its own, a side it
// doesn't ask for from the other through its proportions, else the
// area's; with proportions alone, the largest size of them the area
// holds.
func (i Intrinsic) Natural(area geom.Vec2) geom.Vec2 {
	switch {
	case i.Width > 0 && i.Height > 0:
		return geom.V2(i.Width, i.Height)
	case i.Width > 0 && i.Ratio > 0:
		return geom.V2(i.Width, i.Width/i.Ratio)
	case i.Height > 0 && i.Ratio > 0:
		return geom.V2(i.Height*i.Ratio, i.Height)
	case i.Width > 0:
		return geom.V2(i.Width, area.Y)
	case i.Height > 0:
		return geom.V2(area.X, i.Height)
	case i.Ratio > 0:
		if area.X <= area.Y*i.Ratio {
			return geom.V2(area.X, area.X/i.Ratio)
		}
		return geom.V2(area.Y*i.Ratio, area.Y)
	}
	return area
}

// LoadingImages is Images some of whose pictures are on their way.
type LoadingImages interface {
	Images
	// ImageLoading reports a picture asked for that neither landed nor failed yet.
	ImageLoading(url string) bool
}

// OrientedImages is Images that know the EXIF orientation each picture
// of pixels was turned upright by, 1 for none: a picture shown with
// image-orientation: none is laid out as its pixels are stored.
type OrientedImages interface {
	ImageOrientation(url string) int
}

// IntrinsicImages is Images some of whose pictures don't ask for a size
// of pixels: ok is false for a picture that does, sized by ImageSize.
type IntrinsicImages interface {
	ImageIntrinsic(url string) (in Intrinsic, ok bool)
}

// Edge is one border of a table's grid where its borders collapse: Rect
// is what it covers in the table's box, Across whether it runs along a
// row.
type Edge struct {
	Rect   geom.Rect
	Style  computed.BorderStyle
	Color  color.Color
	Across bool
}
