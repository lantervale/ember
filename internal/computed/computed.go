package computed

import (
	"math"
	"strings"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/shape"
)

// Computed is one node's computed style: five groups of properties behind
// pointers, which styles share (decision 0285), and the fields of its
// own. A Computed is held behind a pointer, made by Blank, Initial or
// Clone, never copied as a value: a copy would share the groups, and a
// write through it reach every style sharing them. The zero value of a
// group is CSS's initial value for every property except where noted;
// css starts from Initial().
type Computed struct {
	*Box
	*Flex
	*Grid
	*Text
	*Look
	// ColorInherited is set when color comes from the parent (inherit,
	// unset, currentcolor or no declaration), so a parent's colour
	// transition carries on to it.
	ColorInherited bool
	// SetsCustoms is set when the element's rules or its animations set a custom property, be it
	// to the value its parent has: Customs may then be the very ones its parent has.
	SetsCustoms bool
	// PaintInherited are the longhands that only paint and that come from the parent by
	// inherit, a bit each as the cascade numbers them: what moves there carries on to them.
	PaintInherited uint16
	// MixesCurrent are the longhands that read the element's colour in an expression, as a
	// color-mix() or a gradient of currentcolor, a bit each as the cascade numbers them.
	MixesCurrent uint32
	// CurrentColor marks the colours that are currentColor, so they follow
	// color, its transitions included.
	CurrentColor CurrentColorFields
	// Customs are the custom properties (--name), their text and taint, set
	// and inherited by css; shared by the elements alike.
	Customs Customs
	// Reads are the names of the custom properties its values read
	// (var()), sorted, nil for none: what a change of the inherited ones
	// it must be worked out again for.
	Reads []string
	// own is the allocation the style was made in, whose slots its
	// groups fill when they are its own.
	own *groups
	// rare is the rare look the style made for itself (OwnRare), nil
	// while its look's is another style's.
	rare *Rare
	// text is the text group the style made for itself (OwnText), nil
	// while it shares its parent's; kept when the style is started again.
	// flex and grid are the same for the flex and grid groups, shared
	// with the initial style's until a rule writes one (OwnFlex, OwnGrid).
	text *Text
	flex *Flex
	grid *Grid
}

// groups is a style and the groups every style owns in one allocation:
// the box and the look. The text group, which most styles share with
// their parent's, the flex and grid groups, initial on most, and the
// rare look are allocated apart when written (OwnText, OwnFlex, OwnGrid,
// OwnRare).
type groups struct {
	style Computed
	box   Box
	look  Look
}

// zeroRare is the rare look of zero values every Blank style points at
// until it writes one; never written itself.
//
//nolint:gochecknoglobals // shared read-only
var zeroRare Rare

// zeroText, zeroFlex and zeroGrid are the groups of zero values a Bare
// style points at until it is started or writes one; never written
// themselves.
//
//nolint:gochecknoglobals // shared read-only
var (
	zeroText Text
	zeroFlex Flex
	zeroGrid Grid
)

// owning is a style whose box and look are g's, its other groups the
// shared zero ones.
func (g *groups) owning() *Computed {
	g.style.own = g
	g.look.Rare = &zeroRare
	g.style.Box = &g.box
	g.style.Flex = &zeroFlex
	g.style.Grid = &zeroGrid
	g.style.Text = &zeroText
	g.style.Look = &g.look

	return &g.style
}

// Bare is a style of zero values with no text, flex or grid group of its
// own: the one the restyler starts from a parent (Start), which then
// shares its parent's text and the initial flex and grid. Those groups
// are written only through OwnText, OwnFlex and OwnGrid.
func Bare() *Computed {
	g := new(groups)

	return g.owning()
}

// Blank is a style of zero values, every group its own.
func Blank() *Computed {
	c := Bare()
	c.OwnText()
	c.OwnFlex()
	c.OwnGrid()

	return c
}

// Clone is a copy of s, its groups copies of s's.
func (s *Computed) Clone() *Computed {
	c := Blank()
	c.Assign(s)

	return c
}

// WithCustoms is s with the custom properties customs and all else the
// same, sharing s's groups, which neither writes again: the style of an
// element whose parent passed down other custom properties, none of
// which its values read.
func (s *Computed) WithCustoms(customs Customs) *Computed {
	c := new(Computed)
	*c = *s
	c.Customs = customs
	c.own, c.rare, c.text, c.flex, c.grid = nil, nil, nil, nil, nil

	return c
}

// Assign gives s the values of o, group by group, into groups of its
// own: a group s shared is left as it was, and s's and o's groups stay
// apart.
func (s *Computed) Assign(o *Computed) {
	if s.own == nil {
		*s = *Blank()
	}
	g := s.own
	g.box = *o.Box
	g.look = *o.Look
	s.Box, s.Look = &g.box, &g.look
	s.Text, s.Flex, s.Grid = o.Text, o.Flex, o.Grid
	s.OwnText()
	s.OwnFlex()
	s.OwnGrid()
	s.rare = nil
	if o.rare != nil {
		// o may write its rare look again: s takes a copy, not o's.
		s.OwnRare()
	}
	s.ColorInherited = o.ColorInherited
	s.SetsCustoms = o.SetsCustoms
	s.PaintInherited = o.PaintInherited
	s.MixesCurrent = o.MixesCurrent
	s.CurrentColor = o.CurrentColor
	s.Customs = o.Customs
	s.Reads = o.Reads
}

// OwnRare gives s a rare look of its own, a copy of the one it shared,
// and is it; the one it has when it owns it already. Every write to a
// Rare field goes through it.
func (s *Computed) OwnRare() *Rare {
	if s.rare == nil || s.Rare != s.rare {
		r := new(Rare)
		*r = *s.Rare
		s.rare, s.Rare = r, r
	}
	return s.rare
}

// OwnsRare reports whether s's rare look is its own.
func (s *Computed) OwnsRare() bool {
	return s.rare != nil && s.Rare == s.rare
}

// SharedGroupsUntouched reports whether the rare look the Blank styles
// share and the text group the Bare ones do still hold zero values: a
// write to one, in place of OwnRare or OwnText, is a bug the tests of
// every package writing styles check for at their end.
func SharedGroupsUntouched() bool {
	return zeroRare.equal(&Rare{}) && zeroText.Equal(&Text{}) && zeroFlex == Flex{} && zeroGrid.equal(&Grid{})
}

// Start gives s the values of initial but for its text group, which it
// shares with parent: the inherited properties as the parent holds
// them, until OwnText (decision 0285). A write to a shared group would
// reach the parent, so css owns the group before one.
func (s *Computed) Start(initial, parent *Computed) {
	if s.own == nil {
		*s = *Blank()
	}
	g := s.own
	g.box = *initial.Box
	g.look = *initial.Look
	s.Box, s.Look = &g.box, &g.look
	s.Flex, s.Grid = initial.Flex, initial.Grid
	s.rare = nil
	s.Text = parent.Text
	s.ColorInherited = initial.ColorInherited
	s.SetsCustoms = initial.SetsCustoms
	s.PaintInherited = 0
	s.MixesCurrent = 0
	s.CurrentColor = initial.CurrentColor
	s.Customs = initial.Customs
	s.Reads = nil
}

// Starting is a style of initial's values whose text group is parent's
// (Start).
func Starting(initial, parent *Computed) *Computed {
	c := Blank()
	c.Start(initial, parent)

	return c
}

// ShareText has s read its text group from o's in place of its own: the
// inherited properties as o holds them, until OwnText.
func (s *Computed) ShareText(o *Computed) {
	s.Text = o.Text
}

// OwnText gives s a text group of its own, a copy of the one it shared,
// in its own slot; nothing when it owns it already.
func (s *Computed) OwnText() {
	if !s.SharesText() {
		return
	}
	if s.text == nil {
		s.text = new(Text)
	}
	*s.text = *s.Text
	s.Text = s.text
}

// SharesText reports whether s's text group is another style's.
func (s *Computed) SharesText() bool {
	return s.text == nil || s.Text != s.text
}

// OwnFlex gives s a flex group of its own, a copy of the one it shared,
// and is it; the one it has when it owns it already.
func (s *Computed) OwnFlex() *Flex {
	if s.flex == nil || s.Flex != s.flex {
		if s.flex == nil {
			s.flex = new(Flex)
		}
		*s.flex = *s.Flex
		s.Flex = s.flex
	}
	return s.flex
}

// OwnGrid gives s a grid group of its own, as OwnFlex does a flex one.
func (s *Computed) OwnGrid() *Grid {
	if s.grid == nil || s.Grid != s.grid {
		if s.grid == nil {
			s.grid = new(Grid)
		}
		*s.grid = *s.Grid
		s.Grid = s.grid
	}
	return s.grid
}

// OwnsFlex and OwnsGrid report whether s's flex and grid groups are its
// own.
func (s *Computed) OwnsFlex() bool { return s.flex != nil && s.Flex == s.flex }
func (s *Computed) OwnsGrid() bool { return s.grid != nil && s.Grid == s.grid }

// Owned reports whether s was made in an allocation of its own with
// slots for its groups (Blank, Initial, Clone, Start), rather than as a
// header over another style's groups.
func (s *Computed) Owned() bool {
	return s.own != nil
}

// Zero gives s zero values, into the groups it owns.
func (s *Computed) Zero() {
	s.Assign(zero)
}

// Set gives *dst the values of src, a Blank first when it is nil: a
// style kept and written over.
func Set(dst **Computed, src *Computed) {
	*dst = Ensure(*dst)
	(*dst).Assign(src)
}

// Reset gives *dst zero values, a Blank first when it is nil.
func Reset(dst **Computed) {
	Set(dst, zero)
}

// Ensure is c, or a Blank when c is nil.
func Ensure(c *Computed) *Computed {
	if c == nil {
		return Blank()
	}

	return c
}

//nolint:gochecknoglobals // the one zero style Zero copies
var zero = Blank()

func unlimitedHyphenation() Hyphenation {
	auto := HyphenLimit{Auto: true}

	return Hyphenation{
		Chars: HyphenChars{Limits: [3]HyphenLimit{auto, auto, auto}, Count: 1},
		Lines: HyphenLines{NoLimit: true},
	}
}

// Initial is CSS's initial values, with ui's box-sizing: border-box.
func Initial() *Computed {
	c := Blank()
	c.Assign(&Computed{
		Box: &Box{
			Display:    Inline,
			BoxSizing:  BorderBox,
			MaxSize:    Size[Length]{Length{Kind: None}, Length{Kind: None}},
			Margin:     All(Px(0)),
			Anchoring:  Anchoring{Visibility: AnchorsVisible},
			Padding:    All(Px(0)),
			ZAuto:      true,
			BoxOrdinal: 1,
		},
		Flex: &Flex{
			Shrink: 1, AlignItems: AlignNormal, AlignContent: AlignNormal, JustifyContent: AlignNormal,
			AlignSelf: AlignAuto, JustifyItems: AlignNormal, JustifySelf: AlignAuto, LineCount: 1,
		},
		Grid: &Grid{},
		Text: &Text{
			Font:       Font{Family: []string{"sans-serif"}, Size: 16, Keyword: 4, Weight: 400, Stretch: 100},
			LineHeight: LineHeight{Normal: true},
			TextIndent: Px(0),
			Color:      color.Color{A: 1},
			TextAlign:  Start,
			Orphans:    2, Widows: 2,
			TabSize:     TabSize{Spaces: 8},
			Visible:     true,
			Hyphenation: unlimitedHyphenation(),
		},
		Look: &Look{
			Opacity: 1, TransformOrigin: Size[Length]{Percent(50), Percent(50)},
			PerspectiveOrigin: Size[Length]{Percent(50), Percent(50)},
			Rare: &Rare{
				OffsetDistance: Px(0),
				OffsetRotate:   OffsetRotation{Auto: true},
				BorderImage:    Image{Slice: WholeSlice()},
				BorderImageWidth: Sides[ImageWidth]{
					Top: ImageWidth{Kind: WidthTimes, V: 1}, Right: ImageWidth{Kind: WidthTimes, V: 1},
					Bottom: ImageWidth{Kind: WidthTimes, V: 1}, Left: ImageWidth{Kind: WidthTimes, V: 1},
				},
				MaskBoxImage: MaskBoxImage{
					Image: Image{Fill: true},
					Width: Sides[ImageWidth]{
						Top: ImageWidth{Kind: WidthAuto}, Right: ImageWidth{Kind: WidthAuto},
						Bottom: ImageWidth{Kind: WidthAuto}, Left: ImageWidth{Kind: WidthAuto},
					},
				},
				MaskBorder: MaskBoxImage{
					Width: Sides[ImageWidth]{
						Top: ImageWidth{Kind: WidthAuto}, Right: ImageWidth{Kind: WidthAuto},
						Bottom: ImageWidth{Kind: WidthAuto}, Left: ImageWidth{Kind: WidthAuto},
					},
				},
			},
		},
	})
	c.OwnRare()

	return c
}

// Display is the outer and inner display type, as one keyword.
type Display uint8

const (
	Inline Display = iota
	Block
	InlineBlock
	FlexDisplay
	InlineFlex
	GridDisplay
	InlineGrid
	DisplayNone
	Contents
)

// UserSelect is whether a selection takes an element's text.
type UserSelect uint8

const (
	SelectText UserSelect = iota
	SelectNone
	// SelectAll is taken whole or not at all.
	SelectAll
)

// AppRegion is app-region: what a press there does to the system's window.
type AppRegion uint8

const (
	// AppRegionNone is none set on the box or above it: the page's own.
	AppRegionNone AppRegion = iota
	// AppRegionDrag moves the window.
	AppRegionDrag
	// AppRegionNoDrag takes the box out of a drag region, as Chrome computes
	// none once set too.
	AppRegionNoDrag
)

type BoxSizing uint8

const (
	BorderBox BoxSizing = iota
	ContentBox
)

type Position uint8

const (
	Static Position = iota
	Relative
	Absolute
	FixedPosition
	Sticky
)

// Float is float: the side of its containing block a box is taken out of
// the flow to, the content after it wrapping round it.
type Float uint8

const (
	FloatNone Float = iota
	FloatLeft
	FloatRight
)

// Clear is clear: the sides whose earlier floats a box goes below.
type Clear uint8

const (
	ClearNone Clear = iota
	ClearLeft
	ClearRight
	ClearBoth
)

type Overflow uint8

const (
	Visible Overflow = iota
	Hidden
	Clip
	Scroll
	OverflowAuto
)

// Box holds what places and sizes the node's box, none of it inherited.
type Box struct {
	Display Display
	// ListItem is display: list-item, laid out as Block, with a marker
	// where the element has one (a summary's).
	ListItem bool
	// FlowRoot is display: flow-root, laid out as Block, holding its floats
	// and standing beside those around it.
	FlowRoot bool
	// Table is display: table or inline-table: the element is laid out as
	// a table, its children its rows, row groups, columns and captions, or
	// wrapped in anonymous ones. TablePart is one of those displays, on an
	// element that is none once it floats or leaves the flow.
	Table     bool
	TablePart TablePart
	// Ruby is display: ruby or one of its parts. A ruby is laid out as
	// an inline box whose bases and annotations stand in columns, each
	// annotation over its base; Display is what the element is laid out
	// as besides.
	Ruby      RubyPart
	BoxSizing BoxSizing
	Position  Position
	// StaticInline is set on an absolutely or fixed positioned box that was
	// inline-level before it left the flow: its static position is where
	// it would stand on its line, not below it.
	StaticInline bool
	// HoldsItems is set on a display: contents box whose children are flex or grid items, as
	// those of the box it stands in, and HoldsRuby on one, or an inline box, in a ruby.
	HoldsItems, HoldsRuby bool
	// Float and Clear are float and clear; a float applies to a box in the
	// flow of a block container, not to a flex or grid item or a box
	// position takes out of the flow.
	Float Float
	// InitialLetter is initial-letter on a ::first-letter: how many lines
	// tall its capitals stand (0 for normal), and how many it sinks.
	InitialLetter InitialLetter
	Clear         Clear
	// WhiteSpaceTrim is white-space-trim, its discard keywords in order,
	// "" for none; nothing trims by it yet.
	WhiteSpaceTrim string
	// VerticalAlign is vertical-align: where an inline-level box stands on its line, or
	// a table cell's content in the cell. VerticalShift is how far up an AlignLength
	// raises it, its percentage of the box's own line height.
	VerticalAlign VerticalAlign
	VerticalShift Length
	// Baseline is alignment-baseline, baseline-source and baseline-shift;
	// nothing lays them out yet beside vertical-align.
	Baseline Baseline
	// Inset is top, right, bottom, left; Auto where unset.
	Inset Sides[Length]
	// Anchoring is the anchor positioning properties.
	Anchoring Anchoring
	Size      Size[Length]
	MinSize   Size[Length]
	MaxSize   Size[Length]
	// AspectRatio is aspect-ratio.
	AspectRatio Ratio
	// ContainIntrinsic is contain-intrinsic-width and -height.
	ContainIntrinsic Size[IntrinsicSize]
	Margin           Sides[Length]
	Padding          Sides[Length]
	// Border is the used border widths: 0 where border-style is none.
	Border   Sides[float32]
	Overflow Size[Overflow]
	// ScrollbarWidth is the gutter, in points, that overflow: scroll reserves
	// across the scrolling axis (scrollbar-width: none is 0).
	ScrollbarWidth float32
	// ScrollbarHeight is the gutter overflow-x: scroll reserves along the
	// bottom: ScrollbarWidth but where ::-webkit-scrollbar's height differs.
	ScrollbarHeight float32
	// GutterStable is scrollbar-gutter: stable: the vertical bar's room is
	// kept whenever the box clips, whether its content overflows or not.
	GutterStable bool
	// GutterBothEdges is stable's both-edges: the same room kept at the
	// inline start too, never drawn in.
	GutterBothEdges bool
	// ScrollbarNone is scrollbar-width: none: no gutter and no bars, the
	// box still scrolling by the wheel.
	ScrollbarNone bool
	// ScrollbarThin is scrollbar-width: thin, which asks for the system's
	// bars as scrollbar-color does: overlay bars (decision 0198).
	ScrollbarThin bool
	// ScrollbarOverlay is a Document's overlay scrollbars on a box that
	// shows bars: they take no gutter and draw over its content.
	ScrollbarOverlay bool
	// OverlayBars is whether the Document draws every bar over its content,
	// as its option says, whatever this box asks of its own.
	OverlayBars bool
	// Root is set on the root element's box, where some properties act otherwise.
	Root bool
	// ViewportBars are the viewport's bars as the rules of this element,
	// the root or body, style them; nil where none styles its
	// ::-webkit-scrollbar.
	ViewportBars *StyledBars
	// Viewport is the style of the viewport, in a Document whose viewport
	// scrolls: on the root always, and on body when the viewport takes
	// body's overflow. OverflowPropagated is set on the one of them whose
	// overflow the viewport took: its own Overflow is visible.
	Viewport           *Computed
	OverflowPropagated bool
	// ZIndex applies when ZAuto is false.
	ZIndex int
	ZAuto  bool
	// ColumnCount is column-count, 0 for auto, and ColumnWidth column-width,
	// auto or points: either makes the box a multi-column container, whose
	// column-gap is Gap.Width.
	ColumnCount int
	ColumnWidth Length
	// ColumnHeight is column-height: auto, or how tall each row of
	// columns is; ColumnWrap is column-wrap: whether the columns that
	// don't fit go on to a new row of them.
	ColumnHeight Length
	ColumnWrap   ColumnWrap
	// ColumnFillAuto is column-fill: auto: columns fill in turn, not
	// balanced.
	ColumnFillAuto bool
	// ColumnRuleInsets and RowRuleInsets are how far the column and the
	// row rules' ends are pulled in (CSS Gaps).
	ColumnRuleInsets RuleInsets
	RowRuleInsets    RuleInsets
	// ColumnSpanAll is column-span: all: a block of a multi-column
	// container shown across all its columns, cutting them in rows.
	ColumnSpanAll bool
	// BreakInsideAvoid is break-inside: avoid; BreakBefore and BreakAfter
	// are break-before and break-after between columns.
	BreakInsideAvoid        bool
	BreakBefore, BreakAfter Break
	// ContainerType is container-type, and ContainerNames container-name,
	// nil for none: the names an @container rule picks the element by.
	// ContainerScrollState is container-type's scroll-state: the element
	// answers scroll-state() queries.
	ContainerType        ContainerType
	ContainerNames       []string
	ContainerScrollState bool
	// WillChange is will-change.
	WillChange WillChange
	// Contain is contain: the containments the element takes.
	Contain Containment
	// ClipMargin is overflow-clip-margin: how far past its box an
	// overflow clip cuts.
	ClipMargin ClipMargin
	// ContentVisibility is content-visibility: whether the element's
	// contents are laid out and drawn.
	ContentVisibility ContentVisibility
	// Snap is the scroll-snap properties, scroll-padding, scroll-margin,
	// scroll-behavior and overscroll-behavior.
	Snap Snap
	// LineClamp is line-clamp: the lines a block container shows, 0 for
	// none, an ellipsis ending the last when more follows, the content
	// after it not drawn; NoEllipsis is its no-ellipsis, which leaves the
	// ellipsis out. ClampAuto is line-clamp: auto (or no-ellipsis alone),
	// which clamps at the last line the box's height holds; ClampLegacy
	// its -webkit-legacy, which clamps as -webkit-line-clamp does.
	LineClamp   int
	NoEllipsis  bool
	ClampAuto   bool
	ClampLegacy bool
	// WebkitBox is display: -webkit-box or -webkit-inline-box, laid out
	// as flex, or as flow-root clamped to WebkitLineClamp lines when
	// BoxVertical (-webkit-box-orient: vertical) and that is set: Chrome's
	// line clamp, which draws the content after the clamp.
	WebkitBox       bool
	BoxVertical     bool
	WebkitLineClamp int
	// BoxPack, BoxAlign and BoxReverse are -webkit-box-pack, -webkit-box-align and
	// -webkit-box-direction: reverse, which a -webkit-box laid out as flex takes in place
	// of justify-content, align-items and a reversed flex-direction; BoxFlex and
	// BoxOrdinal are -webkit-box-flex and -webkit-box-ordinal-group, its items' flex-grow
	// and flex-shrink both, and their order.
	BoxPack, BoxAlign Align
	BoxReverse        bool
	BoxFlex           float32
	BoxOrdinal        int
	// Overlay is overlay, its computed keyword, "" for none: the
	// browser's sheet holds it none but in the top layer.
	Overlay string
	// Bidi is unicode-bidi, how the element takes part in the bidi
	// algorithm of the text round it.
	Bidi UnicodeBidi
	// Content is the content property: what a ::before, ::after or
	// ::marker box holds.
	Content Content
	// CounterReset, CounterIncrement and CounterSet are the counter
	// properties, in the order written.
	CounterReset, CounterIncrement, CounterSet []Counter
	// TableLayout is table-layout.
	TableLayout TableLayout
	// Ellipsis is text-overflow: ellipsis.
	Ellipsis bool
	// EllipsisStart cuts the start of the text rather than its end, as a
	// path keeps its last folders: class truncate-start, an ember
	// extension.
	EllipsisStart bool
	// TextBoxTrim is text-box-trim.
	TextBoxTrim TextBoxTrim
	// MarginTrim is margin-trim.
	MarginTrim MarginTrim
}

// ClampByHeight is the line count Clamp gives a box that shows as many lines
// as its height holds.
const ClampByHeight = -1

// Clamp is how many lines the box shows, 0 for all or ClampByHeight, and
// whether the content after them is still drawn.
func (b *Box) Clamp() (int, bool) {
	lines := b.LineClamp
	if b.ClampAuto {
		lines = ClampByHeight
	}
	switch {
	case b.ClampLegacy:
		if b.WebkitBox && b.BoxVertical {
			return lines, true
		}
	case lines != 0:
		return lines, false
	case b.WebkitBox && b.BoxVertical && b.WebkitLineClamp > 0:
		return b.WebkitLineClamp, true
	}
	return 0, false
}

// KeepsFloats reports a box that holds the floats in it to itself, by its style alone: it
// starts a block formatting context, in CSS's words.
func (s *Computed) KeepsFloats() bool {
	held := func(o Overflow) bool {
		return o == Hidden || o == Scroll || o == OverflowAuto
	}
	scrolls := held(s.Overflow.Width) || held(s.Overflow.Height)

	return scrolls || s.AlignContent != AlignNormal || s.FlowRoot || s.Table || s.Multicol() ||
		s.ContainerType != ContainerNormal || s.LineClamp > 0 || s.ClampAuto
}

// ContainerType is container-type: whether an element is a query
// container for its size, and on which axes. A size container's size
// doesn't depend on its content on those axes.
type ContainerType uint8

const (
	ContainerNormal ContainerType = iota
	ContainerInlineSize
	ContainerSize
)

// ClipMargin is overflow-clip-margin: the box an overflow clip starts
// from, and how far out from it the clip cuts.
type ClipMargin struct {
	Box ClipBox
	Px  float32
}

// ClipBox is the box overflow-clip-margin counts from.
type ClipBox uint8

const (
	ClipFromPadding ClipBox = iota
	ClipFromContent
	ClipFromBorder
)

// Containment is contain's set: size or inline-size, layout, style and
// paint.
type Containment uint8

const (
	ContainSize Containment = 1 << iota
	ContainInlineSize
	ContainLayout
	ContainStyle
	ContainPaint
)

// ContentVisibility is content-visibility. Hidden skips the element's
// contents, the element then sized as with contain: size.
type ContentVisibility uint8

const (
	ContentVisible ContentVisibility = iota
	ContentAuto
	ContentHidden
)

// Multicol reports a multi-column container.
func (b *Box) Multicol() bool { return b.ColumnCount > 0 || b.ColumnWidth.Kind != Auto }

// Break is a break-before or break-after between columns.
type Break uint8

const (
	BreakAuto Break = iota
	// BreakAvoid keeps the boxes on either side in one column where it can.
	BreakAvoid
	// BreakColumn starts a new column.
	BreakColumn
)

type FlexDirection uint8

const (
	Row FlexDirection = iota
	RowReverse
	Column
	ColumnReverse
)

type FlexWrap uint8

// BalanceWrap and BalanceWrapReverse are flex-wrap: balance, alone or
// with wrap-reverse: lines as long as one another.
const (
	NoWrap FlexWrap = iota
	Wrap
	WrapReverse
	BalanceWrap
	BalanceWrapReverse
)

// Reverse reports whether w stacks its lines in reverse.
func (w FlexWrap) Reverse() bool { return w == WrapReverse || w == BalanceWrapReverse }

// Balance reports whether w balances its items across its lines.
func (w FlexWrap) Balance() bool { return w == BalanceWrap || w == BalanceWrapReverse }

// Align is a value of align-*, justify-* and place-*.
type Align uint8

const (
	AlignNormal Align = iota
	AlignAuto
	AlignStretch
	AlignStart
	AlignEnd
	AlignFlexStart
	AlignFlexEnd
	AlignCenter
	AlignBaseline
	AlignSpaceBetween
	AlignSpaceAround
	AlignSpaceEvenly
	// AlignAnchorCenter centres an absolutely positioned box on its
	// default anchor.
	AlignAnchorCenter
	// AlignLastBaseline is last baseline: the last line's baseline shared, the box
	// otherwise at the end.
	AlignLastBaseline
)

// The overflow position an alignment may carry, or-ed into its keyword: safe puts a box
// bigger than its space at the start, unsafe lets it overflow both ways. Neither is the
// property's own default.
const (
	AlignSafe   = 1 << 6
	AlignUnsafe = 1 << 7
)

// The side a self-alignment's start or end is taken on, or-ed into AlignStart or AlignEnd:
// the item's own (self-start, self-end), or the line's left (left, right). Layout turns
// them into the container's start or end; Position drops them.
const (
	AlignOwnSide  = 1 << 4
	AlignLineSide = 1 << 5
)

// Position is a without its overflow position and its side.
func (a Align) Position() Align { return a &^ (AlignSafe | AlignUnsafe | AlignOwnSide | AlignLineSide) }

// OwnSide reports whether a is self-start or self-end.
func (a Align) OwnSide() bool { return a&AlignOwnSide != 0 }

// LineSide reports whether a is left or right.
func (a Align) LineSide() bool { return a&AlignLineSide != 0 }

// Safe reports whether a is safe.
func (a Align) Safe() bool { return a&AlignSafe != 0 }

// Unsafe reports whether a is unsafe.
func (a Align) Unsafe() bool { return a&AlignUnsafe != 0 }

// Baseline reports whether a is first or last baseline.
func (a Align) Baseline() bool { return a == AlignBaseline || a == AlignLastBaseline }

// Flex holds the flex and box-alignment properties.
type Flex struct {
	Direction FlexDirection
	Wrap      FlexWrap
	Grow      float32
	Shrink    float32
	Basis     Length
	// Gap is column-gap (Width) and row-gap (Height).
	Gap            Size[Length]
	AlignItems     Align
	AlignSelf      Align
	AlignContent   Align
	JustifyContent Align
	JustifyItems   Align
	JustifySelf    Align
	// Order is the flex and grid order.
	Order int
	// LineCount is flex-line-count: the fewest lines a balanced flex
	// container makes, and how many share its cross size as the room
	// its items have.
	LineCount int
}

// Track is one grid track size: minmax(Min, Max), or a single size in
// both.
type Track struct{ Min, Max Length }

// Repeat counts of a TrackList entry.
const (
	AutoFill = -1
	AutoFit  = -2
)

// TrackList entry: Tracks repeated Count times (1 for no repeat()), or
// AutoFill/AutoFit. Before names the line before the entry and After the
// line after it (the list's last entry's only); Names, when a repeat()
// names any, are the names of the lines round its Tracks, one more than
// them, its last and first meeting on one line between two repetitions.
type TrackRepeat struct {
	Count int
	// Repeated is an entry written as a repeat(), one of a count of 1 too.
	Repeated      bool
	Tracks        []Track
	Names         [][]string
	Before, After []string
}

// GridLine is one end of a placement: auto, a line number (negative from
// the end), a span, the Line-th line (from the end when negative) or a
// span to the Span-th line of a Name, or a Name alone: the line Name-start
// or Name-end on that side, else the first line of that name.
type GridLine struct {
	Line int
	Span int
	Name string
}

// IsAuto reports a line that is neither a number, a span nor a name.
func (g GridLine) IsAuto() bool { return g.Line == 0 && g.Span == 0 && g.Name == "" }

// GridArea is a named area of grid-template-areas: the lines round it,
// from 1.
type GridArea struct {
	Name        string
	Row, Column [2]int
}

// LanesDirection is grid-lanes-direction: normal, or the axis a
// grid-lanes container's lanes run along, with its tracks and its fill
// each reversed or not.
type LanesDirection struct {
	Normal       bool
	Row          bool
	TrackReverse bool
	FillReverse  bool
}

// FitTolerance is fit-tolerance: normal, infinite, or a length.
type FitTolerance struct {
	Normal   bool
	Infinite bool
	Length   Length
}

type GridFlow uint8

const (
	FlowRow GridFlow = iota
	FlowColumn
	FlowRowDense
	FlowColumnDense
)

type Grid struct {
	Columns []TrackRepeat
	Rows    []TrackRepeat
	// Areas are grid-template-areas' named areas.
	Areas       []GridArea
	AutoColumns []Track
	AutoRows    []Track
	Flow        GridFlow
	// Lanes is grid-lanes-direction, LanesDense grid-lanes-pack: dense,
	// and FitTolerance fit-tolerance, for a grid-lanes container.
	Lanes        LanesDirection
	LanesDense   bool
	FitTolerance FitTolerance
	// Subgrid is grid-template-columns (Width) and grid-template-rows
	// (Height) being subgrid: that axis's entries are then the names of its
	// lines, each a bracket or a repeat() of them (Count, AutoFill), Names
	// its brackets and no Tracks.
	Subgrid Size[bool]
	// Column and Row are grid-column and grid-row, Start/End.
	Column [2]GridLine
	Row    [2]GridLine
}

// Font is what picks and sizes a face; the root package maps it to a
// twod.Face.
type Font struct {
	// Family is font-family's list, generic names last.
	Family []string
	Size   float32
	// Keyword is the font-size keyword Size comes from, 1 for xx-small
	// to 8 for xxx-large, 0 for none; Absolute is set where it comes
	// from no keyword, percentage or font-relative length on the way
	// down. They are what Chrome's default monospace size reads
	// (decision 0259).
	Keyword  int8
	Absolute bool
	Weight   float32
	Italic   bool
	// Slant is font-style's oblique, Italic set with it so a slanted face
	// is matched; nothing draws the angle yet.
	Slant FontSlant
	// Stretch is font-stretch as a percentage of the normal width, 0
	// standing for 100.
	Stretch float32
	// Synthesis is what font-synthesis forbids making up.
	Synthesis FontSynthesis
	// Caps is font-variant-caps, which measuring and drawing take from
	// the face's features where it has them, else synthesise
	// (SmallCaps).
	Caps FontCaps
	// Emoji is font-variant-emoji, which signs of the text are drawn as emoji.
	Emoji FontEmoji
	// Features are the OpenType features the text turns on or off,
	// HarfBuzz's way, comma separated ("-liga,tnum,salt=2"): those of
	// font-variant's longhands but its capitals, font-kerning,
	// letter-spacing and font-feature-settings, in that order.
	Features string
	// Variations are font-variation-settings' axes, in order, a later
	// one of a tag winning; none for normal.
	Variations []FontVariation
	// Palette is font-palette's: "" for normal, "light", "dark" or an
	// @font-palette-values' --name.
	Palette string
	// Lang is the language of the element's text, as Chrome's font
	// description holds it: the lang attribute of the element or of the
	// nearest above it that has one, else the Document's; "" for none.
	Lang string
	// Backwards is set by layout and painting where they measure text shown
	// right to left, whose pairs an old kern table kerns as they are seen.
	Backwards bool
}

// FontSlant is font-style's oblique: Oblique set for one, Angle its
// degrees, 14 unless the sheet gave them, which Given says.
type FontSlant struct {
	Oblique bool
	Angle   float32
	Given   bool
}

// FontVariation is a place on one axis of a variable font: a tag, such
// as "wght", and a value in the axis's units.
type FontVariation struct {
	Tag   string
	Value float32
}

// FontSynthesis is the faces font-synthesis forbids making up from
// another of the family, none forbidden at zero.
type FontSynthesis uint8

const (
	// NoSyntheticBold leaves a bold the family lacks drawn in its
	// lighter face.
	NoSyntheticBold FontSynthesis = 1 << iota
	// NoSyntheticItalic leaves an italic the family lacks upright.
	NoSyntheticItalic
	// NoSyntheticSmallCaps leaves the small capitals font-variant-caps
	// asks for drawn as the letters are.
	NoSyntheticSmallCaps
	// NoSyntheticPosition leaves the subscripts and superscripts
	// font-variant-position asks for as the letters are.
	NoSyntheticPosition
	// ObliqueOnly makes up an oblique the family lacks, never an italic
	// (font-synthesis-style: oblique-only).
	ObliqueOnly
)

// LineHeight is normal, a factor of the font size, or points.
type LineHeight struct {
	Normal bool
	Factor float32
	Px     float32
}

// TablePart is the part of a table an element's display makes it.
type TablePart uint8

const (
	NoTablePart TablePart = iota
	TableRow
	TableCell
	TableRowGroup
	TableHeaderGroup
	TableFooterGroup
	TableColumn
	TableColumnGroup
	TableCaption
)

// RubyPosition is ruby-position: which side of its bases a ruby's
// annotations stand on.
type RubyPosition uint8

const (
	RubyOver RubyPosition = iota
	RubyUnder
)

// RubyAlign is ruby-align: how the text of a ruby's base or annotation stands
// in a column wider than it.
type RubyAlign uint8

const (
	RubySpaceAround RubyAlign = iota
	RubySpaceBetween
	RubyCenter
	RubyStart
)

// RubyPart is the part of a ruby an element's display makes it.
type RubyPart uint8

const (
	NoRubyPart RubyPart = iota
	// RubyRoot is display: ruby, the ruby itself.
	RubyRoot
	// RubyText is display: ruby-text, an annotation over its base.
	RubyText
)

// CaptionSide is caption-side: a table's caption above it or below.
type CaptionSide uint8

const (
	CaptionTop CaptionSide = iota
	CaptionBottom
)

// TableLayout is table-layout: columns from every cell's content, or from
// the first row's and the table's width alone.
type TableLayout uint8

const (
	TableAuto TableLayout = iota
	TableFixed
)

// TextTransform is text-transform: how text shows cased, its source kept.
type TextTransform struct {
	Case TextCase
	// FullWidth is full-width: narrow characters drawn as their wide
	// forms; FullSizeKana is full-size-kana: small kana drawn full size.
	FullWidth    bool
	FullSizeKana bool
}

// TextCase is the case text-transform gives letters.
type TextCase uint8

const (
	NoTransform TextCase = iota
	Uppercase
	Lowercase
	Capitalize
	// MathAuto is math-auto: a letter alone in its text drawn as its
	// mathematical italic.
	MathAuto
)

// String is the text-transform as CSS writes it: the case, then
// full-width, then full-size-kana; none for nothing.
func (t TextTransform) String() string {
	var words []string
	switch t.Case {
	case Uppercase:
		words = append(words, "uppercase")
	case Lowercase:
		words = append(words, "lowercase")
	case Capitalize:
		words = append(words, "capitalize")
	case MathAuto:
		words = append(words, "math-auto")
	case NoTransform:
	}
	if t.FullWidth {
		words = append(words, "full-width")
	}
	if t.FullSizeKana {
		words = append(words, "full-size-kana")
	}
	if len(words) == 0 {
		return "none"
	}

	return strings.Join(words, " ")
}

// TextAlign is a text-align. The Block ones are Chrome's -webkit-left,
// -webkit-right and -webkit-center, which HTML's align attribute and
// center element stand for: lines as the plain word, and the blocks
// narrower than their container placed the same way.
type TextAlign uint8

const (
	Start TextAlign = iota
	End
	Left
	Right
	Center
	Justify
	BlockLeft
	BlockRight
	BlockCenter
)

// Cursor is the keyword of cursor, "" for auto.
type Cursor string

// Direction is direction.
type Direction uint8

const (
	LTR Direction = iota
	RTL
)

// UnicodeBidi is unicode-bidi.
type UnicodeBidi uint8

const (
	BidiNormal UnicodeBidi = iota
	BidiEmbed
	BidiIsolate
	BidiOverride
	BidiIsolateOverride
	BidiPlaintext
)

// Isolates reports whether u isolates its content from the text round it.
func (u UnicodeBidi) Isolates() bool {
	return u == BidiIsolate || u == BidiIsolateOverride || u == BidiPlaintext
}

// Overrides reports whether u orders its content by its direction alone.
func (u UnicodeBidi) Overrides() bool { return u == BidiOverride || u == BidiIsolateOverride }

// Resolve is a, start and end on the sides d puts them, left or right;
// the others as they are.
func (a TextAlign) Resolve(d Direction) TextAlign {
	switch {
	case a == Start && d == RTL, a == End && d == LTR:
		return Right
	case a == Start, a == End:
		return Left
	}
	return a
}

// WhiteSpace is white-space: its two longhands, white-space-collapse
// and text-wrap-mode, as one value.
type WhiteSpace uint8

const (
	Normal WhiteSpace = iota
	NoWrapSpace
	Pre
	PreWrap
	PreLine
	// PreLineNoWrap keeps newlines and collapses spaces, on lines that
	// don't wrap: white-space: preserve-breaks nowrap.
	PreLineNoWrap
	// BreakSpaces keeps spaces and newlines, each space taking room at a
	// line's end and a line breaking after any of them.
	BreakSpaces
	// BreakSpacesNoWrap is white-space: break-spaces nowrap, laid out as pre.
	BreakSpacesNoWrap
)

// Collapse is white-space-collapse.
type Collapse uint8

const (
	CollapseSpaces Collapse = iota
	Preserve
	PreserveBreaks
	CollapseBreakSpaces
)

// Collapse is w's white-space-collapse.
func (w WhiteSpace) Collapse() Collapse {
	switch w {
	case Pre, PreWrap:
		return Preserve
	case PreLine, PreLineNoWrap:
		return PreserveBreaks
	case BreakSpaces, BreakSpacesNoWrap:
		return CollapseBreakSpaces
	case Normal, NoWrapSpace:
	}
	return CollapseSpaces
}

// Wraps is w's text-wrap-mode: whether its lines wrap.
func (w WhiteSpace) Wraps() bool {
	return w != NoWrapSpace && w != Pre && w != PreLineNoWrap && w != BreakSpacesNoWrap
}

// KeepsSpaces reports whether w keeps the spaces and tabs of its text.
func (w WhiteSpace) KeepsSpaces() bool {
	c := w.Collapse()
	return c == Preserve || c == CollapseBreakSpaces
}

// KeepsBreaks reports whether w keeps the newlines of its text.
func (w WhiteSpace) KeepsBreaks() bool { return w.Collapse() != CollapseSpaces }

// WhiteSpaceOf is the white-space of a white-space-collapse and a
// text-wrap-mode.
func WhiteSpaceOf(c Collapse, wraps bool) WhiteSpace {
	switch {
	case c == Preserve && wraps:
		return PreWrap
	case c == Preserve:
		return Pre
	case c == PreserveBreaks && wraps:
		return PreLine
	case c == PreserveBreaks:
		return PreLineNoWrap
	case c == CollapseBreakSpaces && wraps:
		return BreakSpaces
	case c == CollapseBreakSpaces:
		return BreakSpacesNoWrap
	case wraps:
		return Normal
	}
	return NoWrapSpace
}

// WrapStyle is text-wrap-style: how a block chooses where its lines
// break.
type WrapStyle uint8

const (
	WrapAuto WrapStyle = iota
	// WrapBalance makes the lines of a short block about as long as each
	// other.
	WrapBalance
	// WrapPretty avoids a short last line.
	WrapPretty
	// WrapStable breaks as WrapAuto, its lines kept as text is edited.
	WrapStable
)

// Hyphens is hyphens: where a word may break at a hyphen of its own.
type Hyphens uint8

const (
	// HyphensManual breaks at the soft hyphens of the text.
	HyphensManual Hyphens = iota
	HyphensNone
	// HyphensAuto breaks where a dictionary would too.
	HyphensAuto
)

// SkipInk is text-decoration-skip-ink: where underlines and overlines
// leave a gap round the glyphs' ink they cross.
type SkipInk uint8

const (
	// SkipInkAuto skips the ink of every glyph but those of CJK and Hangul
	// characters, slashes and the low line, as Chrome.
	SkipInkAuto SkipInk = iota
	// SkipInkNone goes through the ink.
	SkipInkNone
	// SkipInkAll skips the ink of every glyph.
	SkipInkAll
)

// TextBoxTrim is text-box-trim: which ends of a block's text lose the
// room above their glyphs' edge (TextBoxEdge).
type TextBoxTrim uint8

const (
	TrimNone TextBoxTrim = iota
	TrimStart
	TrimEnd
	TrimBoth
)

// MarginTrim is margin-trim: which edges of a block take the margins of its children
// that meet them.
type MarginTrim uint8

const (
	TrimMarginStart MarginTrim = 1 << iota
	TrimMarginEnd

	TrimMarginBlock = TrimMarginStart | TrimMarginEnd
)

// Has reports whether t trims at edge.
func (t MarginTrim) Has(edge MarginTrim) bool { return t&edge != 0 }

// TextEdge is an edge text-box-edge names.
type TextEdge uint8

const (
	// EdgeText is the font's ascent above, its descent below.
	EdgeText TextEdge = iota
	EdgeCap
	EdgeEx
	EdgeAlphabetic
)

// TextBoxEdge is text-box-edge: the edges above and below the glyphs
// that text-box-trim trims to, Named when they are; auto otherwise,
// which trims to the text's.
type TextBoxEdge struct {
	Over, Under TextEdge
	Named       bool
}

// Spacing is letter-spacing or word-spacing: Px points after each
// character or word separator, and Percent of the font size, which a child
// inherits as a percentage of its own.
type Spacing struct{ Px, Percent float32 }

// HyphenLimit is one of hyphenate-limit-chars' numbers: auto, or a
// count of characters.
type HyphenLimit struct {
	Auto bool
	N    int
}

// HyphenChars is hyphenate-limit-chars: the word, before and after
// limits, of which Count are said, the others following from them.
type HyphenChars struct {
	Limits [3]HyphenLimit
	Count  int
}

// HyphenLines is hyphenate-limit-lines: N lines in a row at most end
// with a hyphen, none at all for NoLimit.
type HyphenLines struct {
	N       int
	NoLimit bool
}

// Hyphenation is the limits of hyphenate-limit-chars and
// hyphenate-limit-lines. Nothing hyphenates yet.
type Hyphenation struct {
	Chars HyphenChars
	Lines HyphenLines
}

// FontMetric is the measure of a font font-size-adjust keeps in
// proportion to its size.
type FontMetric uint8

const (
	ExHeight FontMetric = iota
	CapHeight
	ChWidth
	IcWidth
	IcHeight
)

// FontSizeAdjust is font-size-adjust: none while !Set, else Value is the
// ratio of Metric to the font size, a from-font worked out of the
// element's font.
type FontSizeAdjust struct {
	Set    bool
	Metric FontMetric
	Value  float32
}

// WordSeparator reports whether word-spacing follows r: a space or a
// no-break space, the two Chrome widens.
func WordSeparator(r rune) bool { return r == ' ' || r == '\u00a0' }

// Fill is the colour glyphs are filled with: -webkit-text-fill-color's,
// else color.
func (t *Text) Fill() color.Color {
	if t.TextFilled {
		return t.TextFill
	}
	return t.Color
}

// WordGap is the room word-spacing adds after each word separator in t's
// font.
func (t *Text) WordGap() float32 { return t.WordSpacing.Px + t.WordSpacing.Percent*t.Font.Size/100 }

// LetterGap is the room letter-spacing adds after each character in t's
// font.
func (t *Text) LetterGap() float32 {
	return t.LetterSpacing.Px + t.LetterSpacing.Percent*t.Font.Size/100
}

// Spacing is the room letter-spacing and word-spacing add to s: the one
// after each grapheme cluster but a cursive script's letters
// (shape.LetterSpaced), the other after each word separator.
func (t *Text) Spacing(s string) float32 { return t.SpacingAfter("", s) }

// SpacingAfter is Spacing for s after the text before, whose script the
// digits and punctuation at s's start take.
func (t *Text) SpacingAfter(before, s string) float32 {
	letters := 0
	if t.LetterGap() != 0 {
		letters = shape.LetterSpaced(before, s)
	}
	return t.spacing(s, letters)
}

// SpacingOf is Spacing for s, a grapheme cluster, that letter-spacing
// follows or not.
func (t *Text) SpacingOf(s string, spaced bool) float32 {
	letters := 0
	if spaced {
		letters = 1
	}
	return t.spacing(s, letters)
}

// spacing is the room letter-spacing adds after letters clusters of s and
// word-spacing after its word separators.
func (t *Text) spacing(s string, letters int) float32 {
	out := t.LetterGap() * float32(letters)
	if word := t.WordGap(); word != 0 {
		seps := 0
		for _, r := range s {
			if WordSeparator(r) {
				seps++
			}
		}
		out += word * float32(seps)
	}
	return out
}

// FontEmoji is font-variant-emoji: how a sign that may be an emoji is drawn where no selector
// behind it says so.
type FontEmoji uint8

const (
	// NormalEmoji leaves it to the fonts.
	NormalEmoji FontEmoji = iota
	// TextEmoji draws it as text.
	TextEmoji
	// PictureEmoji draws it as an emoji.
	PictureEmoji
	// UnicodeEmoji draws it as Unicode says of the sign.
	UnicodeEmoji
)

// FontCaps is font-variant-caps.
type FontCaps uint8

const (
	NormalCaps FontCaps = iota
	SmallCaps
	AllSmallCaps
	PetiteCaps
	AllPetiteCaps
	Unicase
	TitlingCaps
	// UnicaseFeatures is a unicase whose face draws small capitals but
	// has no unic: what is not lowercase is drawn by its smcp and c2sc,
	// as Chrome draws it; no style computes it.
	UnicaseFeatures
)

// FontVariant is font-variant's longhands but its capitals (Font.Caps),
// kept as written, their keywords in the order CSS lists them, "" for
// normal; Font.Features holds the OpenType features they turn on.
type FontVariant struct {
	Ligatures, Numeric, EastAsian, Alternates, Position string
}

// FontKerning is font-kerning.
type FontKerning uint8

const (
	KerningAuto FontKerning = iota
	KerningNormal
	KerningNone
)

// Text holds the inherited properties: what an element takes from its
// parent unless a rule of its own sets one, and what follows from them
// alone (the font's features, the strictness, the scheme, the text's
// decorations). It is the group a style shares with its parent's
// (decision 0285); a test keeps every inherited longhand in it and every
// other one out.
type Text struct {
	Font        Font
	FontVariant FontVariant
	// FeatureSettings is font-feature-settings as Chrome writes it back,
	// "" for normal.
	FeatureSettings string
	Kerning         FontKerning
	LineHeight      LineHeight
	LetterSpacing   Spacing
	WordSpacing     Spacing
	Hyphenation     Hyphenation
	SizeAdjust      FontSizeAdjust
	Color           color.Color
	TextAlign       TextAlign
	AlignLast       LastLine
	// Justify is text-justify, its computed keyword; inter-character is laid out as auto.
	Justify string
	// Interactivity is interactivity, its computed keyword, "" for auto;
	// nothing makes an inert subtree of it yet.
	Interactivity string
	// DominantBaseline is dominant-baseline, its computed keyword; nothing
	// lays it out yet.
	DominantBaseline string
	// NoOpticalSizing is font-optical-sizing: none; nothing draws by it
	// yet.
	NoOpticalSizing bool
	WhiteSpace      WhiteSpace
	// Dir is direction: the order of the inline flow, and the side
	// each start and end stands on.
	Dir Direction
	// Mode is writing-mode, Orientation text-orientation, and Combine set
	// for text-combine-upright: all, the element's text set across one
	// character's room of a vertical line.
	Mode        WritingMode
	Orientation TextOrientation
	Combine     bool
	// EmphasisStyle and EmphasisPosition are text-emphasis-style and
	// text-emphasis-position as computed, and EmphasisColor
	// text-emphasis-color; nothing draws emphasis marks yet.
	EmphasisStyle    string
	EmphasisPosition string
	EmphasisColor    color.Color
	// TextIndent is text-indent: how far the first line of a block's text
	// starts in from its edge, out when negative; a percentage is of the
	// block's width.
	TextIndent Length
	// IndentHanging and IndentEachLine are text-indent's hanging and
	// each-line; nothing lays them out yet.
	IndentHanging, IndentEachLine bool
	// TextStroke is -webkit-text-stroke: each glyph's outline drawn over
	// its fill.
	TextStroke TextStroke
	// Svg is what an svg element hands to the shapes of its picture, nil for a style that none
	// of it was given. It is never written: SetInk gives another.
	Svg *SvgInk
	// TextShadows is text-shadow: Spread and Inset are unused.
	TextShadows []Shadow
	// Decorations are the decorations drawn on the element's text, the
	// outermost box's first: its ancestors' (Look.TextDecoration), unless
	// it is a float, out of flow or an atomic inline, then its own.
	Decorations []Decoration
	// AccentColor and CaretColor are accent-color and caret-color,
	// resolved: their element's color when AccentAuto or CaretAuto (auto
	// or currentColor, kept as such when inherited).
	AccentColor, CaretColor color.Color
	AccentAuto, CaretAuto   bool
	// TextFill is -webkit-text-fill-color, the colour glyphs are filled
	// with when TextFilled; else they take color, as for currentColor.
	TextFill   color.Color
	TextFilled bool
	// ColorScheme is color-scheme, and Dark the scheme the element is
	// drawn in: its system colours and light-dark() resolved, and the
	// canvas behind a dark root.
	ColorScheme ColorScheme
	Dark        bool
	// Quotes are the quotes property's marks, an opening and a closing one
	// per depth; none when QuotesNone, the language's own when empty.
	Quotes     []string
	QuotesNone bool
	// ListStyle is list-style-type: a bullet, a summary's disclosure
	// triangle, none, or the counter style or the string ListName names.
	ListStyle ListStyle
	ListName  string
	// ListImage is list-style-image: the address of the picture a list
	// item's marker shows in place of its list-style-type, "" for none;
	// ListGradient the gradient it shows in its place. ListDensity is how many
	// of the picture's pixels make one point, 0 for 1.
	ListImage    string
	ListDensity  float32
	ListGradient *Gradient
	// ListInside is list-style-position: inside, the marker the first
	// inline box of the item's first line.
	ListInside bool
	// BorderSpacing is a table's border-spacing, across and down, in points.
	BorderSpacing [2]float32
	// BorderCollapse is border-collapse: collapse: a table's cells share
	// their borders, the widest winning each edge.
	BorderCollapse bool
	// EmptyCellsHide is empty-cells: hide: a cell with nothing in it draws
	// no border and no background, borders kept apart.
	EmptyCellsHide bool
	CaptionSide    CaptionSide
	TextTransform  TextTransform
	// PixelText draws the text's glyphs unsmoothed, as
	// -webkit-font-smoothing: none does in Chrome: for pixel fonts.
	PixelText bool
	// ExactText draws them at their exact coverage, without stem
	// darkening, as -webkit-font-smoothing: antialiased does in Chrome.
	ExactText bool
	// SubpixelText is -webkit-font-smoothing: subpixel-antialiased, drawn
	// as auto: Chrome shapes it apart from text of another smoothing.
	SubpixelText bool
	// TextRendering is text-rendering, which draws nothing differently.
	TextRendering TextRendering
	// Orphans and Widows are the fewest lines of a block left at the end
	// of a column and taken to the start of the next.
	Orphans, Widows int
	// BreakWord is overflow-wrap: anywhere or break-word.
	BreakWord bool
	// BreakAnywhere is overflow-wrap: anywhere, whose breaks also count
	// in min-content widths.
	BreakAnywhere bool
	WordBreak     WordBreak
	LineBreak     LineBreak
	// Strictness is the rules line-break and the element's language
	// break its lines by.
	Strictness Strictness
	TabSize    TabSize
	SkipInk    SkipInk
	// UnderlineOffset is text-underline-offset, Auto for auto, its
	// percentage kept: it is of the font size of the box decorating.
	UnderlineOffset   Length
	UnderlinePosition UnderlinePosition
	WrapStyle         WrapStyle
	Hyphens           Hyphens
	// RubyPosition is ruby-position: a ruby's annotations over its bases
	// or under them.
	RubyPosition RubyPosition
	// RubyAlign is ruby-align.
	RubyAlign RubyAlign
	// HyphenChar is hyphenate-character's string when HyphenChosen,
	// else it is auto.
	HyphenChar   string
	HyphenChosen bool
	TextBoxEdge  TextBoxEdge
	// SpacingTrim is text-spacing-trim, and Autospace text-autospace:
	// normal.
	SpacingTrim SpacingTrim
	Autospace   bool
	// KeywordSizes is interpolate-size: allow-keywords.
	KeywordSizes bool
	// Visible is visibility: visible, and Collapse visibility: collapse,
	// which takes a table's row or column out with its room.
	Visible  bool
	Collapse bool
	// PointerNone is pointer-events: none: hit testing passes through the
	// box to what is under it.
	PointerNone bool
	// AppRegion is app-region, inherited: drag, its own or the one of the
	// box it is in, has a press there move the system's window.
	AppRegion AppRegion
	Cursor    Cursor
	// UserSelect is user-select as used: auto is its parent's, text on the
	// root.
	UserSelect UserSelect
	// ImageRendering is image-rendering: how pictures scale.
	ImageRendering ImageRendering
	// ImageOrientation is image-orientation: whether a picture is turned
	// upright by its EXIF orientation.
	ImageOrientation ImageOrientation
	// ScrollbarThumb and ScrollbarTrack are scrollbar-color's, set where
	// ScrollbarColored.
	ScrollbarThumb, ScrollbarTrack color.Color
	ScrollbarColored               bool
}

// SpacingTrim is text-spacing-trim.
type SpacingTrim uint8

const (
	SpacingTrimNormal SpacingTrim = iota
	SpaceAll
	SpaceFirst
	TrimStartSpacing
)

// WordBreak is word-break: where lines may break inside words.
type WordBreak uint8

const (
	WordBreakNormal WordBreak = iota
	// BreakAll breaks between any two letters, as between ideographs.
	BreakAll
	// KeepAll breaks no word of letters, ideographs neither.
	KeepAll
	// WordBreakBreakWord is break-word, the old name of overflow-wrap:
	// anywhere.
	WordBreakBreakWord
)

// LineBreak is line-break. Its values but anywhere differ on the small
// kana and the punctuation of Chinese and Japanese, which Strictness
// says by the element's language.
type LineBreak uint8

const (
	LineBreakAuto LineBreak = iota
	LineBreakLoose
	LineBreakNormal
	LineBreakStrict
	// LineBreakAnywhere breaks between any two characters.
	LineBreakAnywhere
)

// Strictness is the rules of Chrome's line breaker, which line-break
// picks by the element's language.
type Strictness uint8

const (
	// StrictnessNormal breaks before small kana and prolonged sound marks.
	StrictnessNormal Strictness = iota
	// StrictnessStrict breaks before none of them.
	StrictnessStrict
	// StrictnessNormalCJK also breaks before 〜 and ゠, in Chinese,
	// Japanese and Korean.
	StrictnessNormalCJK
	// StrictnessLoose also breaks before iteration marks and between
	// inseparable characters.
	StrictnessLoose
	// StrictnessLooseCJK also breaks before CJK hyphens, centred
	// punctuation and postfixes and after prefixes, in Chinese, Japanese
	// and Korean.
	StrictnessLooseCJK
)

// TabSize is tab-size: Spaces spaces of the text's font, or Px points
// when Length.
type TabSize struct {
	Spaces, Px float32
	Length     bool
}

// TabStop is the distance between t's tab stops, space the advance of a
// space in its font.
func (t *Text) TabStop(space float32) float32 {
	if t.TabSize.Length {
		return t.TabSize.Px
	}
	return t.TabSize.Spaces * space
}

// WrapsAnywhere reports whether a word too wide for its line breaks
// where it must: overflow-wrap or word-break: break-word.
func (t *Text) WrapsAnywhere() bool { return t.BreakWord || t.WordBreak == WordBreakBreakWord }

// MinAnywhere reports whether those breaks also count in min-content
// widths: overflow-wrap: anywhere, word-break: break-word.
func (t *Text) MinAnywhere() bool { return t.BreakAnywhere || t.WordBreak == WordBreakBreakWord }

// JustifyNone is the text-justify under which no space of the text grows.
const JustifyNone = "none"

// JustifyInterWord is the text-justify under which its spaces alone grow.
const JustifyInterWord = "inter-word"

// RuleBreak is where a gap rule is cut (CSS Gaps): normal, none or
// intersection.
type RuleBreak uint8

const (
	RuleBreakNormal RuleBreak = iota
	RuleBreakNone
	RuleBreakIntersection
)

// RuleItems is beside which items a gap rule shows (CSS Gaps): normal,
// all, around or between.
type RuleItems uint8

const (
	RuleItemsNormal RuleItems = iota
	RuleItemsAll
	RuleItemsAround
	RuleItemsBetween
)

// RuleInset is how far one end of a gap rule is pulled in (CSS Gaps): a
// length, or a percentage of the crossing gap, or overlap-join.
type RuleInset struct {
	Length      Length
	OverlapJoin bool
}

// RuleInsets are the insets of a gap rule's ends: at the container's
// edges (its caps) and where it meets a crossing gap (its junctions), at
// its start and at its end.
type RuleInsets struct {
	CapStart, CapEnd, JunctionStart, JunctionEnd RuleInset
}

// RuleList is a gap rule list's values (CSS Gaps): those before its
// repeat(auto, …), the auto repeat's own, and those after it, each
// repeat() of a number of times written out. A list without an auto
// repeat has all its values in Leading.
type RuleList[T comparable] struct {
	Leading, Auto, Trailing []T
}

// Empty reports whether l holds no value.
func (l RuleList[T]) Empty() bool {
	return len(l.Leading) == 0 && len(l.Auto) == 0 && len(l.Trailing) == 0
}

// First is the value the first rule is drawn with.
func (l RuleList[T]) First() T {
	if len(l.Leading) > 0 {
		return l.Leading[0]
	}
	return l.Auto[0]
}

// Or is l, or the list of first alone where l is empty.
func (l RuleList[T]) Or(first T) RuleList[T] {
	if l.Empty() {
		return RuleList[T]{Leading: []T{first}}
	}

	return l
}

func (l RuleList[T]) Equal(o RuleList[T]) bool {
	return sameSlice(l.Leading, o.Leading) &&
		sameSlice(l.Auto, o.Auto) &&
		sameSlice(l.Trailing, o.Trailing)
}

// ColumnWrap is column-wrap: auto, nowrap, or wrap.
type ColumnWrap uint8

const (
	ColumnWrapAuto ColumnWrap = iota
	ColumnWrapNowrap
	ColumnWrapWrap
)

type BorderStyle uint8

const (
	BorderNone BorderStyle = iota
	BorderSolid
	BorderDashed
	BorderDotted
	// BorderInset and BorderOutset draw a side in its colour or a darker
	// shade of it, as Chrome does: inset darker on top and left, outset
	// on bottom and right.
	BorderInset
	BorderOutset
	// BorderGroove and BorderRidge draw a side in two halves: groove's
	// outer one as inset and inner one as outset, ridge's the other way.
	BorderGroove
	BorderRidge
	// BorderDouble draws a side as two solid lines, each about a third of
	// its width, and solid where it is too thin to show the gap.
	BorderDouble
	// BorderAuto is outline-style: auto, the focus ring; a border never
	// takes it.
	BorderAuto
)

// Shadow is one box-shadow.
type Shadow struct {
	X, Y, Blur, Spread float32
	Color              color.Color
	Inset              bool
	// CurrentColor is set when Color is currentColor: the colour of the
	// element it is on, inherited as such.
	CurrentColor bool
}

// ImageSlice is one side of a border image's slice: a number of the
// picture's pixels, or, Pct, a percentage of its size.
type ImageSlice struct {
	V   float32
	Pct bool
}

// WholeSlice is a slice of 100% all round: the whole picture, as
// border-image-slice is at first.
func WholeSlice() Sides[ImageSlice] {
	whole := ImageSlice{V: 100, Pct: true}
	return All(whole)
}

// Image is a background-image or border-image source by name, with
// border-image's slice for nine-patches, or a background's
// linear-gradient().
type Image struct {
	Source string
	Slice  Sides[ImageSlice]
	// Fill is border-image-slice's fill: the middle drawn too.
	Fill     bool
	Gradient *Gradient
	// Fades are a cross-fade()'s pictures, in order, none for any other
	// image.
	Fades []Fade
	// Filters are the filters of a filter() the picture is shown through,
	// none for any other image.
	Filters []Filter
	// Fallback is the colour an image() shows while its picture is not
	// there, as a gradient of that one colour; nil for none.
	Fallback *Gradient
	// Density is how many pixels of the picture make one point, an
	// image-set()'s resolution; 0 stands for 1.
	Density float32
	// Text is the source as getComputedStyle writes it, "" where no
	// cascade wrote it.
	Text string
}

// Scale is how many pixels of the picture make one point (Density).
func (i *Image) Scale() float32 { return densityOr1(i.Density) }

// ListScale is how many pixels of list-style-image's picture make one point.
func (t *Text) ListScale() float32 { return densityOr1(t.ListDensity) }

func densityOr1(density float32) float32 {
	if density <= 0 {
		return 1
	}

	return density
}

// Solid is a picture of one colour: a linear gradient from c to c, drawn
// and tiled as any gradient, with no size of its own.
func Solid(c color.Color) *Gradient {
	return &Gradient{
		Kind:  LinearGradient,
		Angle: 180,
		Stops: []Stop{{Color: c}, {Color: c}},
	}
}

// Gradient is a linear-gradient(), a conic-gradient() or a
// radial-gradient(): its kind, its geometry and its colour stops.
type Gradient struct {
	Kind GradientKind
	// Repeating says the stops repeat along the line past the last and
	// before the first, a repeating-*-gradient().
	Repeating bool
	// Angle is a linear gradient's line, in degrees, 0 up and 90 to the
	// right, while Corner is zero; a conic gradient's from angle.
	Angle float32
	// Corner is a linear gradient's "to" corner, -1 or 1 across and down,
	// whose angle follows the box's shape.
	Corner [2]int8
	// At is a conic or radial gradient's centre, 50% 50% by default.
	At BackgroundPosition
	// Circle and Size are a radial gradient's shape (an ellipse unless
	// Circle) and its extent; Radii are its radii across and down where an
	// explicit size was written (Sized), in place of the extent.
	Circle bool
	Size   RadialSize
	Sized  bool
	Radii  [2]Length
	// Stops are the colour stops; a conic gradient's positions are
	// percentages of a turn, its degrees made so.
	Stops []Stop
}

// GradientKind is which of the gradient functions a Gradient is.
type GradientKind uint8

const (
	LinearGradient GradientKind = iota
	ConicGradient
	RadialGradient
)

// RadialSize is a radial gradient's extent keyword.
type RadialSize uint8

const (
	FarthestCorner RadialSize = iota
	ClosestSide
	ClosestCorner
	FarthestSide
)

// Stop is a colour stop: its colour and, when Placed, where it stands on
// the gradient line.
type Stop struct {
	Color  color.Color
	At     Length
	Placed bool
	// Hint marks a transition hint: no colour of its own, a place between
	// the two stops round it where their blend is halfway.
	Hint bool
}

// Transition is one transition: a property or "all", in seconds.
type Transition struct {
	Property        string
	Duration, Delay float32
	Easing          Easing
	// Discrete is transition-behavior: allow-discrete: the property
	// transitions between values that don't interpolate, flipping.
	Discrete bool
}

// Animation is one entry of the animation list: the @keyframes it runs,
// in seconds, Iterations +Inf for infinite.
type Animation struct {
	Name            string
	Duration, Delay float32
	Easing          Easing
	Iterations      float32
	Direction       AnimationDirection
	Fill            AnimationFill
	Paused          bool
	Composite       Composite
}

// Composite is animation-composition: how an animation's values combine
// with what is under them.
type Composite uint8

const (
	ComposeReplace Composite = iota
	ComposeAdd
	ComposeAccumulate
)

type AnimationDirection uint8

const (
	AnimateNormal AnimationDirection = iota
	AnimateReverse
	AnimateAlternate
	AnimateAlternateReverse
)

// AnimationFill is animation-fill-mode.
type AnimationFill uint8

const (
	FillNone AnimationFill = iota
	FillForwards
	FillBackwards
	FillBoth
)

// Look holds what paint reads of the node and layout doesn't, none of
// it inherited.
type Look struct {
	// Appearance is appearance: whether a control keeps ui's own look.
	Appearance Appearance
	// Reframed is a control whose border or background the page sets: it draws no frame
	// of its own.
	Reframed bool
	// Parts are a range's, a progress's or a meter's parts, nil where no
	// sheet styles any.
	Parts *ControlParts
	// Scrollbar is the parts of a scroll container's bars its sheets style,
	// nil where they keep ui's own look.
	Scrollbar *ScrollbarParts
	// Resize is the axes resize lets the user drag on a box that clips,
	// none on one that doesn't: Chrome keeps its bars' corner for the
	// resizer, which Resizer, its ::-webkit-resizer, draws where a rule
	// styles it, its own grip otherwise.
	Resize  Resize
	Resizer *Computed
	// Background is background-color, painted under the last layer in
	// the box its clip names.
	Background color.Color
	// BackgroundImages are background-image's layers, the first on top,
	// and the other lists their longhands' as written: layer i takes item
	// i of each, a list shorter than the pictures starting again and a
	// longer one cut; nil is the initial value alone (BackgroundLayer).
	BackgroundImages  []Image
	BackgroundSizes   []BackgroundSize
	BackgroundRepeats []BackgroundRepeat
	// BackgroundPositionsX and BackgroundPositionsY are
	// background-position's longhands: their layers' X and FromRight, Y
	// and FromBottom.
	BackgroundPositionsX  []BackgroundPosition
	BackgroundPositionsY  []BackgroundPosition
	BackgroundAttachments []BackgroundAttachment
	// BackgroundOrigins are background-origin's boxes, the box a picture
	// is placed in (the padding box when InitialBox), and BackgroundClips
	// background-clip's, the box it shows in (the border box when
	// InitialBox).
	BackgroundOrigins, BackgroundClips []BackgroundBox
	// BackgroundBlends are background-blend-mode's: how each layer mixes
	// with the layers and the colour under it.
	BackgroundBlends []BlendMode
	// Rare is the rarely set look longhands, shared with the initial style
	// until one is written (OwnRare).
	*Rare
	// ObjectFit and ObjectPosition place a replaced element's picture
	// (an img's) in its content box.
	ObjectFit      ObjectFit
	ObjectPosition BackgroundPosition
	BorderColor    Sides[color.Color]
	BorderStyle    Sides[BorderStyle]
	// BorderHidden marks the sides whose border-style is hidden: none, and
	// in a table of collapsed borders no border at all on that edge.
	BorderHidden Sides[bool]
	// BorderWidth is the computed border widths, which border-style none
	// leaves as they are: what border-width: inherit takes.
	BorderWidth Sides[float32]
	// Radius is each corner's horizontal and vertical radius.
	Radius Corners[Size[Length]]
	// CornerShapes are corner-shape: each corner's superellipse exponent,
	// 1 a round corner, infinite a square one.
	CornerShapes  Corners[float32]
	Shadows       []Shadow
	OutlineWidth  float32
	OutlineStyle  BorderStyle
	OutlineColor  color.Color
	OutlineOffset float32
	// ColumnRule* are column-rule: the line drawn between the columns of a
	// multi-column container.
	ColumnRuleWidth float32
	ColumnRuleStyle BorderStyle
	ColumnRuleColor color.Color
	// RowRule* are row-rule: the line drawn between the rows of a
	// container. Each is the first value of its list, as ColumnRule*.
	RowRuleWidth float32
	RowRuleStyle BorderStyle
	RowRuleColor color.Color
	// ColumnRuleWidths, RowRuleWidths, ColumnRuleColors and
	// RowRuleColors are the whole lists of the gap rules' widths and
	// colours, as transitions and animations move them; empty where a
	// list is its first value alone.
	ColumnRuleWidths RuleList[float32]
	RowRuleWidths    RuleList[float32]
	ColumnRuleColors RuleList[color.Color]
	RowRuleColors    RuleList[color.Color]
	// ColumnRuleBreak and RowRuleBreak are column-rule-break and
	// row-rule-break: where a gap rule is cut.
	ColumnRuleBreak RuleBreak
	RowRuleBreak    RuleBreak
	// ColumnRuleItems and RowRuleItems are column-rule-visibility-items and
	// row-rule-visibility-items: beside which items a gap rule shows.
	ColumnRuleItems RuleItems
	RowRuleItems    RuleItems
	// ColumnOverRow is rule-overlap: column-over-row, the column rules
	// drawn over the row rules where they cross.
	ColumnOverRow bool
	Opacity       float32
	// Transform is transform's functions in order, about
	// TransformOrigin (percentages of the border box).
	Transform       []TransformOp
	TransformOrigin Size[Length]
	// TransformOriginZ is transform-origin's z in pixels, Perspective
	// perspective (none when auto) and PerspectiveOrigin
	// perspective-origin: computed and animated, drawing nothing, as ui
	// draws no depth (decision 0267).
	TransformOriginZ  float32
	Perspective       Length
	PerspectiveOrigin Size[Length]
	// Translate, Rotate and Scale are the individual transform
	// properties, applied in that order before Transform.
	Translate Translation
	Rotate    Rotation
	Scale     Scaling
	// Filters is filter's functions in order, none when empty, and
	// BackdropFilters backdrop-filter's.
	Filters         []Filter
	BackdropFilters []Filter
	// BlendMode is mix-blend-mode: how the element and its content, as one
	// picture, mix with what is under them in the group they stack in, and
	// Isolate is isolation: isolate, the element such a group.
	BlendMode BlendMode
	Isolate   bool
	// Stacks has the element paint as a stacking context while an animation of what would
	// make it one runs or waits to, whatever its value, as Chrome does (WillPaintApart).
	Stacks bool
	// BackfaceHidden is backface-visibility: hidden, computed and never
	// drawn: ember draws 3D transforms flattened.
	BackfaceHidden bool
	// ClonesDecoration is box-decoration-break: clone: each line's part of an inline element has
	// edges, corners and shadows of its own. A box cut by columns is still sliced.
	ClonesDecoration bool
	Transitions      []Transition
	Animations       []Animation
	// TransitionLists and AnimationLists are the longhands' lists the element
	// gives, which Transitions and Animations are put together from; nil where
	// it gives none. A child given inherit on one longhand takes its list.
	TransitionLists *TransitionLists
	AnimationLists  *AnimationLists
	// TextDecoration is the element's own text-decoration; Text.Decorations
	// are those drawn on its text.
	TextDecoration TextDecoration
	// PlaceholderColor is the color of the element's ::placeholder, set
	// when HasPlaceholder is (a ::placeholder rule matched).
	PlaceholderColor color.Color
	HasPlaceholder   bool
	// SelectionColor is the ::selection background-color, set when
	// HasSelection is (a ::selection rule of the element or of an
	// ancestor set it), and SelectionText its color, set when
	// HasSelectionText is. With either set the other is CSS's own:
	// no background, the text's colour.
	SelectionColor   color.Color
	HasSelection     bool
	SelectionText    color.Color
	HasSelectionText bool
	// SelectionShadows is the ::selection's text-shadow, set when
	// HasSelectionShadows is: the selected text's shadows in place of its
	// own. SelectionDecoration is its text-decoration, set when
	// HasSelectionDecoration is, drawn on the selected text over the
	// text's own.
	SelectionShadows       []Shadow
	HasSelectionShadows    bool
	SelectionDecoration    TextDecoration
	HasSelectionDecoration bool
	// SelectionStroke is the ::selection's -webkit-text-stroke, set when
	// HasSelectionStroke is, the colour or the width undeclared there the
	// selected text's own. Its -webkit-text-fill-color is read and, as in
	// Chrome, fills nothing: the selected glyphs take its color.
	SelectionStroke    TextStroke
	HasSelectionStroke bool
}

// Rare is the look longhands few rules set, 4.6 KB of a look's 6.6: the
// masks, the clip and shape paths, the border shape, the motion path,
// the border image and the object view box. A style points at the
// initial style's until a rule writes one of them (OwnRare), so the
// elements of a page keep one copy between them; its fields read as a
// Look's through the embedding.
type Rare struct {
	// MaskImages are mask-image's layers, the first on top, and the other
	// lists their longhands', read as the background's are (MaskLayer):
	// the pictures whose alpha, or luminance, the element and all it holds
	// show through (decision 0133).
	MaskImages  []Image
	MaskSizes   []BackgroundSize
	MaskRepeats []BackgroundRepeat
	// MaskPositionsX and MaskPositionsY are mask-position's longhands:
	// each layer's offset along one axis, the other zero.
	MaskPositionsX         []BackgroundPosition
	MaskPositionsY         []BackgroundPosition
	MaskOrigins, MaskClips []BackgroundBox
	MaskModes              []MaskMode
	MaskComposites         []MaskComposite
	// MaskBoxImage is -webkit-mask-box-image: a picture cut in nine as a
	// border image is, over the border box grown by its outset, whose
	// alpha the element shows through with its mask's layers.
	MaskBoxImage MaskBoxImage
	// MaskBorder is mask-border, the standard -webkit-mask-box-image, its
	// slice without fill by default, and MaskBorderLuminance its mode:
	// computed and animated, not yet drawn.
	MaskBorder          MaskBoxImage
	MaskBorderLuminance bool
	// ClipPath is clip-path: the shape the element and all it holds are
	// painted and hit in (decision 0119).
	ClipPath ClipPath
	// BorderShape is border-shape: the shapes a border runs between, not
	// drawn yet.
	BorderShape BorderShape
	// ShapeOutside is shape-outside: the shape a float's neighbours
	// wrap round, in its margin box when Box is unset; none for an
	// image. It is computed and animated, but lines still wrap round a
	// float's margin box. ShapeMargin and ShapeImageThreshold are
	// shape-margin and shape-image-threshold.
	ShapeOutside        ClipPath
	ShapeMargin         Length
	ShapeImageThreshold float32
	// OffsetPath, OffsetDistance, OffsetPosition, OffsetAnchor and
	// OffsetRotate are Motion Path's offset-*: computed and animated,
	// but the box is not yet moved along its path.
	OffsetPath     OffsetPath
	OffsetDistance Length
	OffsetPosition OffsetPlace
	OffsetAnchor   OffsetPlace
	OffsetRotate   OffsetRotation
	// Clip is clip, read on absolutely and fixed positioned boxes alone.
	Clip ClipRect
	// ObjectViewBox is object-view-box: the part of a replaced element's
	// picture shown as its picture.
	ObjectViewBox ObjectViewBox
	BorderImage   Image
	// BorderImageRepeat is border-image-repeat across and down.
	BorderImageRepeat [2]ImageRepeat
	// BorderImageWidth is border-image-width: how thick the border image's
	// edges are drawn, side by side.
	BorderImageWidth Sides[ImageWidth]
	// BorderImageOutset is border-image-outset: how far past the border box
	// the border image is drawn, side by side, lengths or times the border's
	// width.
	BorderImageOutset Sides[ImageWidth]
}

type TransformKind uint8

const (
	Translate TransformKind = iota
	ScaleOp
	Rotate
	Skew
	Matrix
	// Perspective is perspective(A[0] pixels), none at zero, and
	// Matrix3D matrix3d(M…).
	Perspective
	Matrix3D
)

// TransformOp is one transform function: translate(X, Y) with lengths of
// the border box, scale(A[0], A[1]), rotate(A[0] radians) about Axis,
// skew(A[0], A[1] radians), matrix(A…), perspective(A[0]) or
// matrix3d(M…). Depth is a translation's z in pixels, or a scale's z
// factor less one, so that the zero value moves and scales nothing along
// z; an Axis of zero is z. What moves the box out of the page is drawn
// flattened onto it, perspective left out (decision 0267).
type TransformOp struct {
	Kind  TransformKind
	X, Y  Length
	A     [6]float32
	Depth float32
	Axis  [3]float32
	M     [16]float32
}

// Translation is translate: X and Y, lengths of the border box, and Z
// in pixels, which moves the box towards the viewer and so draws
// nothing; none unless Set.
type Translation struct {
	X, Y Length
	Z    float32
	Set  bool
}

// Rotation is rotate by Deg degrees about Axis, as written: (0, 0, 1) for
// z, the one turn drawn as such; about another axis the box is drawn
// flattened onto the page, as seen without perspective. None unless Set.
type Rotation struct {
	Deg  float32
	Axis [3]float32
	Set  bool
}

// AboutZ is a rotation of deg degrees about the z axis.
func AboutZ(deg float32) Rotation {
	return Rotation{Deg: deg, Axis: [3]float32{0, 0, 1}, Set: true}
}

// Flat is r drawn on the page: its turn about its axis seen along z,
// what is left of the box in x and y.
func (r Rotation) Flat() geom.Transform2D {
	return flatRotation(r.Axis, r.Deg)
}

// Scaling is scale: X, Y and Z factors, Z drawing nothing; none unless
// Set.
type Scaling struct {
	X, Y, Z float32
	Set     bool
}

// Transformed reports whether transform, translate, rotate or scale is
// other than none: the box is then drawn through TransformAt, and stacks
// on its own.
func (s *Computed) Transformed() bool {
	return len(s.Transform) > 0 || s.Translate.Set || s.Rotate.Set || s.Scale.Set
}

// InTopLayer reports whether the element is in the top layer, as the
// browser's overlay: auto says: a modal dialog, an open popover, or the
// ::backdrop of one.
func (s *Computed) InTopLayer() bool { return s.Overlay == "auto" }

// HoldsFixed reports whether the element is the containing block of its fixed descendants,
// and of its absolute ones even unpositioned, as in Chrome: when it filters itself or its
// backdrop, but for the root; and, inline elements and a ruby's annotations aside, when it is
// transformed, gives its children perspective, or contains its layout or its paint, which a
// table's rows do not; or names one of these in will-change.
func (s *Computed) HoldsFixed() bool {
	will := s.WillChange.Does
	if (s.Filtered() || will&WillFilter != 0) && !s.Root {
		return true
	}
	if s.Display == Inline || s.Ruby == RubyText {
		return false
	}

	return s.Transformed() || s.GivesPerspective() || will&WillTransform != 0 || s.containsPlaced()
}

// HoldsAbsolute reports whether the element is the containing block of its absolute
// descendants: when it is positioned or says it will be, or holds the fixed ones too.
func (s *Computed) HoldsAbsolute() bool {
	return s.Position != Static || s.WillChange.Does&WillPosition != 0 || s.HoldsFixed()
}

// GivesPerspective reports a perspective other than none, which is Auto where nothing says
// it and None where a sheet does.
func (s *Computed) GivesPerspective() bool {
	return s.Perspective.Kind != Auto && s.Perspective.Kind != None
}

// containsPlaced reports whether the element, neither inline nor an annotation, contains its
// layout or its paint.
func (s *Computed) containsPlaced() bool {
	switch s.TablePart {
	case TableRow, TableRowGroup, TableHeaderGroup, TableFooterGroup, TableColumn, TableColumnGroup:
		return false
	case NoTablePart, TableCell, TableCaption:
	}

	contained := s.Contain&(ContainLayout|ContainPaint) != 0 || s.WillChange.Does&WillContain != 0

	return contained || s.ContentVisibility != ContentVisible
}

// TransformAt is the transform of a border box of size at at: translate,
// rotate, scale, then transform's functions, about the transform origin.
func (s *Computed) TransformAt(at, size geom.Vec2) geom.Transform2D {
	ox, _ := s.TransformOrigin.Width.Resolve(size.X)
	oy, _ := s.TransformOrigin.Height.Resolve(size.Y)
	o := at.Add(geom.V2(ox, oy))
	m := geom.Transform2D{X: geom.V2(1, 0), Y: geom.V2(0, 1), Origin: o}
	if t := s.Translate; t.Set {
		m = m.Mul(TransformOp{Kind: Translate, X: t.X, Y: t.Y}.At(size))
	}
	if r := s.Rotate; r.Set {
		m = m.Mul(r.Flat())
	}
	if k := s.Scale; k.Set {
		m = m.Mul(TransformOp{Kind: ScaleOp, A: [6]float32{k.X, k.Y}}.At(size))
	}
	for _, op := range s.Transform {
		m = m.Mul(op.At(size))
	}
	return m.Mul(geom.Transform2D{X: geom.V2(1, 0), Y: geom.V2(0, 1), Origin: o.Scale(-1)})
}

// At is op on a border box of size.
func (op TransformOp) At(size geom.Vec2) geom.Transform2D {
	a := op.A
	switch op.Kind {
	case Translate:
		x, _ := op.X.Resolve(size.X)
		y, _ := op.Y.Resolve(size.Y)
		return geom.Transform2D{X: geom.V2(1, 0), Y: geom.V2(0, 1), Origin: geom.V2(x, y)}
	case ScaleOp:
		return geom.Transform2D{X: geom.V2(a[0], 0), Y: geom.V2(0, a[1])}
	case Rotate:
		if op.Axis == ([3]float32{}) {
			return geom.Transform2DFrom(geom.Vec2{}, a[0], 0, geom.V2(1, 1))
		}
		return flatRotation(op.Axis, a[0]*180/math.Pi)
	case Skew:
		return geom.Transform2D{X: geom.V2(1, geom.Tan(a[1])), Y: geom.V2(geom.Tan(a[0]), 1)}
	case Matrix:
		return geom.Transform2D{X: geom.V2(a[0], a[1]), Y: geom.V2(a[2], a[3]), Origin: geom.V2(a[4], a[5])}
	case Matrix3D:
		m := op.M
		return geom.Transform2D{X: geom.V2(m[0], m[1]), Y: geom.V2(m[4], m[5]), Origin: geom.V2(m[12], m[13])}
	case Perspective:
	}
	return geom.Identity2D()
}

// BlendMode is how colours mix with those under them, as the
// Compositing and Blending spec names its modes.
type BlendMode uint8

const (
	BlendNormal BlendMode = iota
	BlendMultiply
	BlendScreen
	BlendOverlay
	BlendDarken
	BlendLighten
	BlendColorDodge
	BlendColorBurn
	BlendHardLight
	BlendSoftLight
	BlendDifference
	BlendExclusion
	BlendHue
	BlendSaturation
	BlendColor
	BlendLuminosity
	// BlendPlusLighter adds the colours and alphas, premultiplied, up to
	// white and opaque: mix-blend-mode only.
	BlendPlusLighter
)

// Filtered reports whether the element filters itself or its backdrop,
// which holds its absolute and fixed descendants.
func (l *Look) Filtered() bool { return len(l.Filters) > 0 || len(l.BackdropFilters) > 0 }

// BackgroundBlended reports whether a background layer mixes otherwise
// than normally.
func (l *Look) BackgroundBlended() bool {
	for _, b := range l.BackgroundBlends {
		if b != BlendNormal {
			return true
		}
	}
	return false
}

type FilterKind uint8

const (
	Blur FilterKind = iota
	Brightness
	Contrast
	Grayscale
	HueRotate
	Invert
	OpacityFilter
	Saturate
	Sepia
	DropShadow
	// FilterURL is url(#id): the filter element of that id in an svg
	// element of the Document, Ref its id.
	FilterURL
)

// Filter is one filter function: blur(Amount px), hue-rotate(Amount
// degrees), drop-shadow(Shadow, its Blur the radius and Spread unused),
// or the others' Amount, 1 for 100%.
type Filter struct {
	Kind   FilterKind
	Amount float32
	Shadow Shadow
	Ref    string
}

// CurrentColorFields is a set of colours given as currentColor.
type CurrentColorFields uint16

const (
	BorderTopCurrent CurrentColorFields = 1 << iota
	BorderRightCurrent
	BorderBottomCurrent
	BorderLeftCurrent
	OutlineCurrent
	DecorationCurrent
	ColumnRuleCurrent
	StrokeCurrent
	RowRuleCurrent
	EmphasisCurrent
	CaretCurrent
	AccentCurrent
	BackgroundCurrent
)

// FollowColor sets every colour marked currentColor to c, a decoration's
// to -webkit-text-fill-color's when one is set.
//
// A colour already c is left as it is: the text group may be a shared
// one, whose colours followed the same colour already.
func (s *Computed) FollowColor(c color.Color) {
	for _, f := range [...]struct {
		field CurrentColorFields
		p     *color.Color
	}{
		{BorderTopCurrent, &s.BorderColor.Top}, {BorderRightCurrent, &s.BorderColor.Right},
		{BorderBottomCurrent, &s.BorderColor.Bottom}, {BorderLeftCurrent, &s.BorderColor.Left},
		{OutlineCurrent, &s.OutlineColor}, {DecorationCurrent, &s.TextDecoration.Color},
		{ColumnRuleCurrent, &s.ColumnRuleColor}, {StrokeCurrent, &s.TextStroke.Color},
		{RowRuleCurrent, &s.RowRuleColor}, {EmphasisCurrent, &s.EmphasisColor},
		{CaretCurrent, &s.CaretColor}, {AccentCurrent, &s.AccentColor},
		{BackgroundCurrent, &s.Background},
	} {
		if s.CurrentColor&f.field != 0 && *f.p != c {
			*f.p = c
		}
	}
	if s.AccentAuto && s.AccentColor != c {
		s.AccentColor = c
	}
	if s.CaretAuto && s.CaretColor != c {
		s.CaretColor = c
	}
	if s.CurrentColor&DecorationCurrent != 0 && s.TextFilled {
		// Chrome draws a decoration of currentColor in the glyphs' fill.
		s.TextDecoration.Color = s.TextFill
	}
}

// VerticalAlign is a vertical-align: where an inline-level box stands on its line
// (CSS 2 section 10.8), from its parent's baseline, or from the line's top or bottom.
type VerticalAlign uint8

const (
	AlignBaselineText VerticalAlign = iota
	// AlignSub and AlignSuper shift as Chrome does: a fifth of the parent's font size
	// and a pixel down, a third of it and a pixel up.
	AlignSub
	AlignSuper
	AlignTextTop
	AlignTextBottom
	AlignMiddle
	AlignTop
	AlignBottom
	// AlignLength raises the box by the style's VerticalShift.
	AlignLength
	// AlignBaselineMiddle is -webkit-baseline-middle: the box's middle on its parent's
	// baseline.
	AlignBaselineMiddle
)

// ListStyle is a list-style-type: a list item's bullet or marker string,
// drawn outside its box, or a summary's disclosure triangle, first on its
// line. ListDisc is CSS's initial value.
type ListStyle uint8

const (
	ListDisc ListStyle = iota
	ListNone
	ListDisclosureClosed
	ListDisclosureOpen
	ListCircle
	ListSquare
	// ListCounter writes the list item's number in the counter style
	// ListName names, decimal among them.
	ListCounter
	// ListString is the string ListName.
	ListString
)

// BackgroundAttachment is background-attachment.
type BackgroundAttachment uint8

const (
	// AttachScroll places the image in its element's box, where it stays
	// as the element's content scrolls.
	AttachScroll BackgroundAttachment = iota
	// AttachFixed places it in the viewport, shown where the element is.
	AttachFixed
	// AttachLocal places it in the element's content, and it scrolls with
	// it.
	AttachLocal
)

// BackgroundBox is one of an element's boxes, for background-origin and
// background-clip: InitialBox is the property's own initial one.
type BackgroundBox uint8

const (
	InitialBox BackgroundBox = iota
	UnderBorder
	UnderPadding
	UnderContent
	// FillBox, StrokeBox and ViewBox are an SVG shape's boxes a mask may
	// name: an element's content box for the first, its border box for
	// the others.
	FillBox
	StrokeBox
	ViewBox
	// NoClip is mask-clip: no-clip, a mask shown wherever the element
	// draws.
	NoClip
	// UnderText is background-clip: text, a layer shown through the
	// glyphs of the element and of those it holds.
	UnderText
)

// MaskMode is mask-mode: what of a mask layer's picture the element
// shows through.
type MaskMode uint8

const (
	// MaskMatchSource is a picture's alpha, as no layer of ui is an SVG
	// mask element.
	MaskMatchSource MaskMode = iota
	MaskAlpha
	// MaskLuminance is its colours' luminance times their alpha.
	MaskLuminance
)

// MaskComposite is mask-composite: how a mask layer joins the layers
// under it.
type MaskComposite uint8

const (
	// CompositeAdd lays it over them.
	CompositeAdd MaskComposite = iota
	// CompositeSubtract keeps it where they are clear.
	CompositeSubtract
	// CompositeIntersect keeps it where they are opaque.
	CompositeIntersect
	// CompositeExclude keeps it and them where the other is clear.
	CompositeExclude
	// The compositing operators of -webkit-mask-composite, which Chrome
	// keeps as written: the first four join as add, intersect, subtract
	// and exclude.
	CompositeSourceOver
	CompositeSourceIn
	CompositeSourceOut
	CompositeXor
	// CompositeClear leaves nothing, CompositeCopy the layer alone.
	CompositeClear
	CompositeCopy
	// CompositeSourceAtop lays it over them where they are opaque.
	CompositeSourceAtop
	// The destination operators are the source ones, the layer and those
	// under it swapped.
	CompositeDestinationOver
	CompositeDestinationIn
	CompositeDestinationOut
	CompositeDestinationAtop
	// CompositePlusLighter adds it to them.
	CompositePlusLighter
)

// MaskCompositeWords are mask-composite's words, by MaskComposite.
//
//nolint:gochecknoglobals // a fixed list
var MaskCompositeWords = [...]string{"add", "subtract", "intersect", "exclude", "source-over", "source-in",
	"source-out", "xor", "clear", "copy", "source-atop", "destination-over", "destination-in", "destination-out",
	"destination-atop", "plus-lighter"}

// Plain is the composite of mask-composite's own four that c joins as,
// c itself for the others.
func (c MaskComposite) Plain() MaskComposite {
	switch c {
	case CompositeSourceOver:
		return CompositeAdd
	case CompositeSourceIn:
		return CompositeIntersect
	case CompositeSourceOut:
		return CompositeSubtract
	case CompositeXor:
		return CompositeExclude
	case CompositeAdd, CompositeSubtract, CompositeIntersect, CompositeExclude, CompositeClear, CompositeCopy,
		CompositeSourceAtop, CompositeDestinationOver, CompositeDestinationIn, CompositeDestinationOut,
		CompositeDestinationAtop, CompositePlusLighter:
	}
	return c
}

// BackgroundPosition is background-position: X from the left edge, or from
// the right one when FromRight, and Y from the top, or the bottom when
// FromBottom. A percentage places the image's point at the box's point
// (center is 50%), as CSS does.
type BackgroundPosition struct {
	X, Y                  Length
	FromRight, FromBottom bool
}

// BackgroundSize is background-size: cover or contain, else a width and a
// height, each a length, a percentage of the padding box, or auto: the
// image's own size, or what keeps its proportions beside the other.
type BackgroundSize struct {
	Scale         BackgroundScale
	Width, Height Length
}

// BackgroundScale is a background-size that scales the image whole.
type BackgroundScale uint8

const (
	// ScaleNone sizes the image by its Width and Height.
	ScaleNone BackgroundScale = iota
	// ScaleCover is the smallest size covering the padding box, the
	// image's proportions kept.
	ScaleCover
	// ScaleContain is the largest size fitting in it.
	ScaleContain
)

// ObjectFit is object-fit: how an img's picture fills its content box.
type ObjectFit uint8

const (
	// FitFill stretches the picture to the box.
	FitFill ObjectFit = iota
	// FitContain scales it to fit inside, keeping its aspect.
	FitContain
	// FitCover scales it to cover the box, keeping its aspect, cut to it.
	FitCover
	// FitNone keeps its size.
	FitNone
	// FitScaleDown is FitNone or FitContain, whichever is smaller.
	FitScaleDown
)

// BackgroundRepeat is background-repeat, or mask-repeat: how a picture
// fills its area across and down.
type BackgroundRepeat struct{ X, Y Tiling }

// NoRepeat is background-repeat: no-repeat.
//
//nolint:gochecknoglobals // a constant Go can't declare
var NoRepeat = BackgroundRepeat{X: TileNoRepeat, Y: TileNoRepeat}

// Tiling is how a background picture fills one axis of its area.
type Tiling uint8

const (
	// TileRepeat repeats it at its size from where it is placed.
	TileRepeat Tiling = iota
	// TileNoRepeat draws it once.
	TileNoRepeat
	// TileSpace repeats it as often as it fits whole, the first and the
	// last at the area's edges and the room left shared between them.
	TileSpace
	// TileRound repeats it a whole number of times, scaled to fill the
	// area.
	TileRound
)

// BackgroundLayer is one layer of a background: its picture, sized,
// tiled and placed in the box Origin names, shown in the one Clip names.
type BackgroundLayer struct {
	Image        Image
	Size         BackgroundSize
	Repeat       BackgroundRepeat
	Position     BackgroundPosition
	Attachment   BackgroundAttachment
	Origin, Clip BackgroundBox
	Blend        BlendMode
}

// BackgroundLayers is how many layers the background has: one a
// picture, and one for background-image: none.
func (l *Look) BackgroundLayers() int { return max(len(l.BackgroundImages), 1) }

// BackgroundLayer is the background's layer i, 0 on top.
func (l *Look) BackgroundLayer(i int) BackgroundLayer {
	return BackgroundLayer{
		Image:      layerItem(l.BackgroundImages, i, Image{}),
		Size:       layerItem(l.BackgroundSizes, i, BackgroundSize{}),
		Repeat:     layerItem(l.BackgroundRepeats, i, BackgroundRepeat{}),
		Position:   l.backgroundPosition(i),
		Attachment: layerItem(l.BackgroundAttachments, i, AttachScroll),
		Origin:     layerItem(l.BackgroundOrigins, i, InitialBox),
		Clip:       layerItem(l.BackgroundClips, i, InitialBox),
		Blend:      layerItem(l.BackgroundBlends, i, BlendNormal),
	}
}

// MaskLayer is one layer of a mask: its picture placed as a background
// layer's is, in the border box by default, what of it shows and how it
// joins the layers under it.
type MaskLayer struct {
	BackgroundLayer
	Mode      MaskMode
	Composite MaskComposite
}

// MaskLayers is how many layers the mask has, one for mask-image: none.
func (l *Look) MaskLayers() int { return max(len(l.MaskImages), 1) }

// MaskLayer is the mask's layer i, 0 on top.
func (l *Look) MaskLayer(i int) MaskLayer {
	return MaskLayer{
		BackgroundLayer: BackgroundLayer{
			Image:    layerItem(l.MaskImages, i, Image{}),
			Size:     layerItem(l.MaskSizes, i, BackgroundSize{}),
			Repeat:   layerItem(l.MaskRepeats, i, BackgroundRepeat{}),
			Position: l.maskPosition(i),
			Origin:   layerItem(l.MaskOrigins, i, InitialBox),
			Clip:     layerItem(l.MaskClips, i, InitialBox),
		},
		Mode:      layerItem(l.MaskModes, i, MaskMatchSource),
		Composite: layerItem(l.MaskComposites, i, CompositeAdd),
	}
}

// maskPosition is layer i's position: its X of one longhand's list, its
// Y of the other's.
func (l *Look) maskPosition(i int) BackgroundPosition {
	return joinAxes(l.MaskPositionsX, l.MaskPositionsY, i)
}

// backgroundPosition is the background's layer i's position, its axes
// from background-position-x and -y.
func (l *Look) backgroundPosition(i int) BackgroundPosition {
	return joinAxes(l.BackgroundPositionsX, l.BackgroundPositionsY, i)
}

// joinAxes is layer i's position, its X from xs and its Y from ys.
func joinAxes(xs, ys []BackgroundPosition, i int) BackgroundPosition {
	x, y := layerItem(xs, i, TopLeft), layerItem(ys, i, TopLeft)
	return BackgroundPosition{X: x.X, FromRight: x.FromRight, Y: y.Y, FromBottom: y.FromBottom}
}

// Masked reports whether the element is masked: a layer of its mask has
// a picture, there or not.
func (l *Look) Masked() bool {
	if l.MaskBoxImage.Image.Source != "" {
		return true
	}
	for i := range l.MaskImages {
		if img := &l.MaskImages[i]; img.Source != "" || img.Gradient != nil {
			return true
		}
	}
	return false
}

// HasBackgroundImage reports whether a layer has a picture.
func (l *Look) HasBackgroundImage() bool {
	for i := range l.BackgroundImages {
		if l.BackgroundImages[i].Drawn() {
			return true
		}
	}
	return false
}

// Drawn reports whether i is a picture to draw: a source, a gradient or a
// cross-fade.
func (i *Image) Drawn() bool {
	return i.Source != "" || i.Gradient != nil || len(i.Fades) > 0
}

func layerItem[T any](list []T, i int, initial T) T {
	if len(list) == 0 {
		return initial
	}
	return list[i%len(list)]
}

// TopLeft is background-position's initial value, 0% 0%.
//
//nolint:gochecknoglobals // a constant Go can't declare
var TopLeft = BackgroundPosition{X: Length{Kind: Fixed, IsPercent: true}, Y: Length{Kind: Fixed, IsPercent: true}}

// ImageRepeat is border-image-repeat along one axis: how a border image's
// edges and centre fill their length.
type ImageRepeat uint8

const (
	// RepeatStretch stretches the slice over the whole length.
	RepeatStretch ImageRepeat = iota
	// RepeatTile tiles it at its size, centred, cut at both ends.
	RepeatTile
	// RepeatRound tiles it a whole number of times, scaled to fit.
	RepeatRound
	// RepeatSpace tiles it a whole number of times at its size, the
	// leftover shared out as equal gaps.
	RepeatSpace
)

// ImageWidth is one side of border-image-width: V times the border's
// width, V points, V percent of the box's side, V points and Pct percent
// of it together, or the slice's own size.
type ImageWidth struct {
	Kind ImageWidthKind
	V    float32
	Pct  float32
}

// InitialLetter is a drop cap's size, in lines from the cap height of the
// first to the baseline of the last, and the line its baseline sits on.
type InitialLetter struct {
	Size float32
	Sink int
	// Raise is how far a letter raised over the first line pushes the
	// lines down, in points: those of the size it rises above the sink.
	Raise float32
}

// MaskBoxImage is a picture cut in nine (Image's Slice and Fill), its
// sides Width thick, laid over the border box grown by Outset (lengths or
// times the border's widths) and along its edges by Repeat.
type MaskBoxImage struct {
	Image         Image
	Width, Outset Sides[ImageWidth]
	Repeat        [2]ImageRepeat
}

// ImageWidthKind is what an ImageWidth's V measures.
type ImageWidthKind uint8

const (
	// WidthTimes is a number: V times the border's width.
	WidthTimes ImageWidthKind = iota
	// WidthLength is V points.
	WidthLength
	// WidthPercent is V percent of the box's width, or height for the top
	// and bottom.
	WidthPercent
	// WidthAuto is the slice's own size.
	WidthAuto
	// WidthMixed is V points and Pct percent of the box's side together,
	// as a calc() of both or an interpolation between a length and a
	// percentage leaves it.
	WidthMixed
)

// TextRendering is text-rendering.
type TextRendering uint8

const (
	TextRenderingAuto TextRendering = iota
	OptimizeSpeed
	OptimizeLegibility
	GeometricPrecision
)

// ImageRendering is image-rendering.
type ImageRendering uint8

// ImageOrientation is image-orientation.
type ImageOrientation uint8

const (
	// OrientFromImage turns a picture upright by its EXIF orientation.
	OrientFromImage ImageOrientation = iota
	// OrientNone shows a picture as its pixels are stored.
	OrientNone
)

const (
	// RenderAuto smooths a scaled picture.
	RenderAuto ImageRendering = iota
	// RenderPixelated scales it by its nearest pixels.
	RenderPixelated
)

// ColorScheme is a color-scheme value: the schemes an element can be
// drawn in, none for normal, and only, which keeps a browser from
// darkening it by force.
type ColorScheme uint8

const (
	SchemeLight ColorScheme = 1 << iota
	SchemeDark
	SchemeOnly
)

// Dark reports whether an element of scheme s is drawn dark: in the one
// the Document prefers where s has both, else in the one s has, light
// for normal.
func (s ColorScheme) Dark(prefersDark bool) bool {
	if s&SchemeLight != 0 && s&SchemeDark != 0 {
		return prefersDark
	}
	return s&SchemeDark != 0
}

// Resize is the axes along which the user may drag a box's size by its
// resizer: block and inline as written, until the writing mode turns them
// into the page's.
type Resize uint8

// The values of resize.
const (
	ResizeNone Resize = iota
	ResizeBoth
	ResizeHorizontal
	ResizeVertical
	ResizeBlock
	ResizeInline
)

// Resizable reports a resizer on the box: resize other than none on one
// that clips.
func (s *Computed) Resizable() bool { return s.Resize != ResizeNone }

// Physical is r along the page's axes in writing mode m.
func (r Resize) Physical(m WritingMode) Resize {
	switch {
	case r == ResizeBlock && m.Vertical() || r == ResizeInline && !m.Vertical():
		return ResizeHorizontal
	case r == ResizeBlock || r == ResizeInline:
		return ResizeVertical
	}
	return r
}

// Width and Height report whether r lets the user drag that size.
func (r Resize) Width() bool  { return r == ResizeBoth || r == ResizeHorizontal }
func (r Resize) Height() bool { return r == ResizeBoth || r == ResizeVertical }

// Baseline is how an inline-level box lines up on its parent's
// baselines: alignment-baseline and baseline-source, their computed
// keywords, and baseline-shift.
type Baseline struct {
	Alignment string
	Source    string
	Shift     BaselineShift
}

// BaselineShift is baseline-shift: a keyword, or "" and a length.
type BaselineShift struct {
	Word   string
	Length Length
}

// Points is the length part of w: its points, 0 for a percentage alone.
func (w ImageWidth) Points() float32 {
	if w.Kind == WidthPercent {
		return 0
	}
	return w.V
}

// Percent is the percentage part of w: its percent of the box's side, 0
// for a length alone.
func (w ImageWidth) Percent() float32 {
	if w.Kind == WidthPercent {
		return w.V
	}
	return w.Pct
}
