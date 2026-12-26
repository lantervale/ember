package style

import (
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
)

// DisplayKind is what Display takes: how an element is laid out, and how its
// children are.
type DisplayKind = values.Display

// The kinds of display.
//
//nolint:gochecknoglobals // constants of a struct type
var (
	DisplayInline      = displayOf(computed.Inline)
	DisplayBlock       = displayOf(computed.Block)
	DisplayInlineBlock = displayOf(computed.InlineBlock)
	DisplayFlex        = displayOf(computed.FlexDisplay)
	DisplayInlineFlex  = displayOf(computed.InlineFlex)
	DisplayGrid        = displayOf(computed.GridDisplay)
	DisplayInlineGrid  = displayOf(computed.InlineGrid)
	// DisplayContents lays the children out in the element's place, which has
	// no box of its own.
	DisplayContents = displayOf(computed.Contents)
	// DisplayNone leaves the element and what it holds out of the page.
	DisplayNone = displayOf(computed.DisplayNone)
	// DisplayListItem is a block with a marker beside it.
	DisplayListItem = values.NewDisplay(values.DisplayParts{
		Type:     computed.Block,
		ListItem: true,
	})
	// DisplayFlowRoot is a block that keeps its floats and margins inside.
	DisplayFlowRoot = values.NewDisplay(values.DisplayParts{
		Type:     computed.Block,
		FlowRoot: true,
	})
	// DisplayTable lays the parts of a table inside it out in rows and columns.
	DisplayTable = values.NewDisplay(values.DisplayParts{
		Type:  computed.Block,
		Table: true,
	})
	// DisplayTableRow is a row of a table, its cells side by side.
	DisplayTableRow = tablePart(computed.TableRow)
	// DisplayTableCell is a cell of a row, as wide as its column and as tall as
	// its row.
	DisplayTableCell = tablePart(computed.TableCell)
	// DisplayTableRowGroup is rows of a table's body.
	DisplayTableRowGroup = tablePart(computed.TableRowGroup)
	// DisplayTableHeaderGroup is the rows above the others, wherever it stands.
	DisplayTableHeaderGroup = tablePart(computed.TableHeaderGroup)
	// DisplayTableFooterGroup is the rows below the others, wherever it stands.
	DisplayTableFooterGroup = tablePart(computed.TableFooterGroup)
	// DisplayTableCaption is a box as wide as its table, above it unless its
	// CaptionSide says below.
	DisplayTableCaption = tablePart(computed.TableCaption)
)

func tablePart(part computed.TablePart) DisplayKind {
	return values.NewDisplay(values.DisplayParts{
		Type:      computed.Block,
		TablePart: part,
	})
}

func displayOf(kind computed.Display) DisplayKind {
	return values.NewDisplay(values.DisplayParts{Type: kind})
}

// DisplayValue is what Display is given: a DisplayKind, a keyword of the
// cascade, or a late value.
type DisplayValue interface {
	DisplayKind | Keyword | *Late[DisplayKind]
}

// Display is how an element is laid out.
func Display[V DisplayValue](value V) Declaration {
	return declare[DisplayKind]("display", value)
}

// CursorShape is what Cursor takes: the pointer's shape over an element.
type CursorShape = computed.Cursor

// The shapes of the pointer.
const (
	// CursorAuto leaves the shape to what is under the pointer.
	CursorAuto         CursorShape = ""
	CursorDefault      CursorShape = "default"
	CursorNone         CursorShape = "none"
	CursorContextMenu  CursorShape = "context-menu"
	CursorHelp         CursorShape = "help"
	CursorPointer      CursorShape = "pointer"
	CursorProgress     CursorShape = "progress"
	CursorWait         CursorShape = "wait"
	CursorCell         CursorShape = "cell"
	CursorCrosshair    CursorShape = "crosshair"
	CursorText         CursorShape = "text"
	CursorVerticalText CursorShape = "vertical-text"
	CursorAlias        CursorShape = "alias"
	CursorCopy         CursorShape = "copy"
	CursorMove         CursorShape = "move"
	CursorNoDrop       CursorShape = "no-drop"
	CursorNotAllowed   CursorShape = "not-allowed"
	CursorGrab         CursorShape = "grab"
	CursorGrabbing     CursorShape = "grabbing"
	CursorEResize      CursorShape = "e-resize"
	CursorNResize      CursorShape = "n-resize"
	CursorNEResize     CursorShape = "ne-resize"
	CursorNWResize     CursorShape = "nw-resize"
	CursorSResize      CursorShape = "s-resize"
	CursorSEResize     CursorShape = "se-resize"
	CursorSWResize     CursorShape = "sw-resize"
	CursorWResize      CursorShape = "w-resize"
	CursorEWResize     CursorShape = "ew-resize"
	CursorNSResize     CursorShape = "ns-resize"
	CursorNESWResize   CursorShape = "nesw-resize"
	CursorNWSEResize   CursorShape = "nwse-resize"
	CursorColResize    CursorShape = "col-resize"
	CursorRowResize    CursorShape = "row-resize"
	CursorAllScroll    CursorShape = "all-scroll"
	CursorZoomIn       CursorShape = "zoom-in"
	CursorZoomOut      CursorShape = "zoom-out"
)

// CursorValue is what Cursor is given: a CursorShape, a keyword of the cascade,
// or a late value.
type CursorValue interface {
	CursorShape | Keyword | *Late[CursorShape]
}

// Cursor is the pointer's shape over an element.
func Cursor[V CursorValue](value V) Declaration {
	return declare[CursorShape]("cursor", value)
}

// PositionKind is what Position takes: what an element is placed from.
type PositionKind = computed.Position

// The kinds of position.
const (
	PositionStatic = computed.Static
	// PositionRelative moves the element from its place, which it keeps.
	PositionRelative = computed.Relative
	// PositionAbsolute places it in its nearest positioned ancestor.
	PositionAbsolute = computed.Absolute
	// PositionFixed places it in the window.
	PositionFixed = computed.FixedPosition
	// PositionSticky keeps it in view while its container scrolls.
	PositionSticky = computed.Sticky
)

// PositionValue is what Position is given: a PositionKind, a keyword of the
// cascade, or a late value.
type PositionValue interface {
	PositionKind | Keyword | *Late[PositionKind]
}

// Position is what an element is placed from.
func Position[V PositionValue](value V) Declaration {
	return declare[PositionKind]("position", value)
}

// TextAlignment is what TextAlign takes: the side the lines of a block keep to.
type TextAlignment = computed.TextAlign

// The alignments of text. Start and End follow the direction of the text.
const (
	TextAlignStart   = computed.Start
	TextAlignEnd     = computed.End
	TextAlignLeft    = computed.Left
	TextAlignRight   = computed.Right
	TextAlignCenter  = computed.Center
	TextAlignJustify = computed.Justify
)

// TextAlignValue is what TextAlign is given: a TextAlignment, a keyword of the
// cascade, or a late value.
type TextAlignValue interface {
	TextAlignment | Keyword | *Late[TextAlignment]
}

// TextAlign is the side the lines of a block keep to.
func TextAlign[V TextAlignValue](value V) Declaration {
	return declare[TextAlignment]("text-align", value)
}

// Alignment is what AlignItems, JustifyItems, JustifyContent, AlignContent, AlignSelf and
// JustifySelf take:
// where items stand in the room there is. A sheet drops one its property does not take, with a warning.
type Alignment = computed.Align

// The alignments.
const (
	// AlignAuto is AlignSelf's and JustifySelf's alone: what the container says of
	// its items.
	AlignAuto = computed.AlignAuto
	// AlignNormal leaves the alignment to the layout.
	AlignNormal    = computed.AlignNormal
	AlignStretch   = computed.AlignStretch
	AlignStart     = computed.AlignStart
	AlignEnd       = computed.AlignEnd
	AlignFlexStart = computed.AlignFlexStart
	AlignFlexEnd   = computed.AlignFlexEnd
	AlignCenter    = computed.AlignCenter
	// AlignBaseline has the items' first lines share theirs. JustifyContent does
	// not take it.
	AlignBaseline = computed.AlignBaseline
	// AlignSpaceBetween, AlignSpaceAround and AlignSpaceEvenly are
	// JustifyContent's and AlignContent's alone: the room left is shared between
	// the items, or the lines.
	AlignSpaceBetween = computed.AlignSpaceBetween
	AlignSpaceAround  = computed.AlignSpaceAround
	AlignSpaceEvenly  = computed.AlignSpaceEvenly
)

// AlignmentValue is what an alignment property is given: an Alignment, a keyword
// of the cascade, or a late value.
type AlignmentValue interface {
	Alignment | Keyword | *Late[Alignment]
}

// AlignItems is where the items of a flex or grid container stand across its
// lines.
func AlignItems[V AlignmentValue](value V) Declaration {
	return declare[Alignment]("align-items", value)
}

// JustifyItems is where the items of a grid container stand across their columns.
func JustifyItems[V AlignmentValue](value V) Declaration {
	return declare[Alignment]("justify-items", value)
}

// JustifyContent is where the items of a flex or grid container stand along its
// lines.
func JustifyContent[V AlignmentValue](value V) Declaration {
	return declare[Alignment]("justify-content", value)
}

// AlignSelf is AlignItems for one item, over what its container says.
func AlignSelf[V AlignmentValue](value V) Declaration {
	return declare[Alignment]("align-self", value)
}

// JustifySelf is where one item of a grid stands across its column.
func JustifySelf[V AlignmentValue](value V) Declaration {
	return declare[Alignment]("justify-self", value)
}

// AlignContent is where the lines of a flex container that wraps, or the rows of a
// grid, stand across it, and how they share the room left. It does not take
// AlignAuto.
func AlignContent[V AlignmentValue](value V) Declaration {
	return declare[Alignment]("align-content", value)
}

// FlexDirectionKind is what FlexDirection takes: the way the items of a flex
// container follow one another.
type FlexDirectionKind = computed.FlexDirection

// The directions of a flex container.
const (
	FlexRow           = computed.Row
	FlexRowReverse    = computed.RowReverse
	FlexColumn        = computed.Column
	FlexColumnReverse = computed.ColumnReverse
)

// FlexDirectionValue is what FlexDirection is given: a FlexDirectionKind, a keyword
// of the cascade, or a late value.
type FlexDirectionValue interface {
	FlexDirectionKind | Keyword | *Late[FlexDirectionKind]
}

// FlexDirection is the way the items of a flex container follow one another.
func FlexDirection[V FlexDirectionValue](value V) Declaration {
	return declare[FlexDirectionKind]("flex-direction", value)
}

// FlexWrapKind is what FlexWrap takes: whether the items of a flex container go
// on more lines when one is too short.
type FlexWrapKind = computed.FlexWrap

// The ways a flex container wraps.
const (
	// FlexNoWrap keeps its items on one line.
	FlexNoWrap = computed.NoWrap
	// FlexWraps starts a new line after the first, as text does.
	FlexWraps = computed.Wrap
	// FlexWrapsReverse is FlexWraps with the lines in the other order.
	FlexWrapsReverse = computed.WrapReverse
	// FlexBalance wraps into lines as long as one another.
	FlexBalance = computed.BalanceWrap
	// FlexBalanceReverse is FlexBalance with the lines in the other order.
	FlexBalanceReverse = computed.BalanceWrapReverse
)

// FlexWrapValue is what FlexWrap is given: a FlexWrapKind, a keyword of the
// cascade, or a late value.
type FlexWrapValue interface {
	FlexWrapKind | Keyword | *Late[FlexWrapKind]
}

// FlexWrap is whether the items of a flex container go on more lines when one is
// too short, and in which order.
func FlexWrap[V FlexWrapValue](value V) Declaration {
	return declare[FlexWrapKind]("flex-wrap", value)
}

// Fit is what ObjectFit takes: how a picture fills its box.
type Fit = computed.ObjectFit

// The ways a picture fills its box.
const (
	// FitFill stretches the picture to the box.
	FitFill = computed.FitFill
	// FitContain scales it to fit inside, its proportions kept.
	FitContain = computed.FitContain
	// FitCover scales it to cover the box, its proportions kept, and cuts it there.
	FitCover = computed.FitCover
	// FitNone keeps its size.
	FitNone = computed.FitNone
	// FitScaleDown is the smaller of FitNone and FitContain.
	FitScaleDown = computed.FitScaleDown
)

// ObjectFitValue is what ObjectFit is given: a Fit, a keyword of the cascade, or a
// late value.
type ObjectFitValue interface {
	Fit | Keyword | *Late[Fit]
}

// ObjectFit is how a picture fills its box.
func ObjectFit[V ObjectFitValue](value V) Declaration {
	return declare[Fit]("object-fit", value)
}
