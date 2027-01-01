package cascade

import (
	"slices"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// rootBody reports whether n is the first body element of a root that is an html, whose
// overflow the viewport takes when the root's is visible.
func rootBody(n *dom.Node) bool {
	p := dom.ParentOf(n)
	if dom.TagOf(n) != dom.Body || p == nil || dom.TagOf(p) != dom.HTML || dom.ParentOf(p) != nil {
		return false
	}
	for c := range dom.ChildrenOf(p) {
		if !c.IsText() && dom.TagOf(c) == dom.Body {
			return c == n
		}
	}
	return false
}

// propagateOverflow hands the element's overflow to the viewport, as CSS
// does the root's, or body's while the root's is visible: the viewport's
// style is the element's Viewport, where visible is auto and clip hidden,
// and the element's own overflow is visible. A root with a visible
// overflow still holds the style of a viewport that scrolls when its
// content overflows; a body's is the root's then.
func (x *ctx) propagateOverflow(root bool) {
	c := x.c
	own := c.Overflow != computed.Size[computed.Overflow]{}
	if !root && (!own || x.parent.OverflowPropagated) {
		return
	}
	of := func(o computed.Overflow) computed.Overflow {
		switch o {
		case computed.Visible:
			return computed.OverflowAuto
		case computed.Clip:
			return computed.Hidden
		case computed.Hidden, computed.Scroll, computed.OverflowAuto:
		}
		return o
	}
	v := initial.Clone()
	v.Display, v.Font = computed.Block, c.Font
	v.Overflow = computed.Size[computed.Overflow]{Width: of(c.Overflow.Width), Height: of(c.Overflow.Height)}
	v.ScrollbarNone, v.ScrollbarThin = c.ScrollbarNone, c.ScrollbarThin
	v.ScrollbarColored, v.ScrollbarThumb, v.ScrollbarTrack = c.ScrollbarColored, c.ScrollbarThumb, c.ScrollbarTrack
	if bars := v.Overflow.Width != computed.Hidden || v.Overflow.Height != computed.Hidden; bars && !v.ScrollbarNone {
		if v.ScrollbarOverlay = x.overlay || v.ScrollbarColored || v.ScrollbarThin; !v.ScrollbarOverlay {
			v.ScrollbarWidth, v.ScrollbarHeight = barGutter, barGutter
		}
	}
	c.Viewport = v
	if own {
		c.OverflowPropagated = true
		c.Overflow = computed.Size[computed.Overflow]{}
		c.ScrollbarWidth, c.ScrollbarHeight, c.ScrollbarOverlay = 0, 0, false
	}
}

// usedBorders gives c the border widths layout uses: the computed ones,
// 0 on a side whose border-style is none.
func usedBorders(c *computed.Computed) {
	c.Border = c.BorderWidth
	none := func(s computed.BorderStyle) bool { return s == computed.BorderNone }
	if none(c.BorderStyle.Top) {
		c.Border.Top = 0
	}
	if none(c.BorderStyle.Right) {
		c.Border.Right = 0
	}
	if none(c.BorderStyle.Bottom) {
		c.Border.Bottom = 0
	}
	if none(c.BorderStyle.Left) {
		c.Border.Left = 0
	}
}

// finish applies what depends on several properties.
func (x *ctx) finish(root bool) {
	c := x.c
	c.Root = root
	c.OverlayBars = x.overlay
	x.snapWidths()
	usedBorders(c)
	ox, oy := c.Overflow.Width, c.Overflow.Height
	scrolls := func(o computed.Overflow) bool {
		return o == computed.Hidden || o == computed.Scroll || o == computed.OverflowAuto
	}
	fix := func(o computed.Overflow) computed.Overflow {
		if o == computed.Visible {
			return computed.OverflowAuto
		}
		return o
	}
	if (c.Overflow.Width == computed.Scroll || c.Overflow.Width == computed.OverflowAuto ||
		c.Overflow.Height == computed.Scroll || c.Overflow.Height == computed.OverflowAuto ||
		c.GutterStable && scrolls(oy)) && !c.ScrollbarNone {
		if c.ScrollbarOverlay = x.overlay || c.ScrollbarColored || c.ScrollbarThin; !c.ScrollbarOverlay {
			c.ScrollbarWidth, c.ScrollbarHeight = barGutter, barGutter
		}
	}
	if !scrolls(ox) && !scrolls(oy) {
		c.Resize = computed.ResizeNone
	}
	c.Resize = c.Resize.Physical(c.Mode)
	if scrolls(ox) && !scrolls(oy) {
		c.Overflow.Height = fix(oy)
	} else if scrolls(oy) && !scrolls(ox) {
		c.Overflow.Width = fix(ox)
	}
	if x.toViewport {
		x.propagateOverflow(root)
	}
	x.display(root)
	x.transitions()
	x.animations()
	c.FollowColor(c.Color)
	x.finishText()
	c.Shadows = followColor(c.Shadows, c.Color)
	c.Filters = followFilterColor(c.Filters, c.Color)
	c.BackdropFilters = followFilterColor(c.BackdropFilters, c.Color)
}

// finishText works out what follows from the text group, once the
// colours followed currentColor (the decorations carry text-decoration's,
// which follows the text fill): on a shared one, the parent's values
// hold, but for the decorations and the strictness, which read the
// element's box and language, and are worked out and written only where
// they differ.
func (x *ctx) finishText() {
	c := x.c
	decorations := x.decorations()
	strictness := x.strictness()
	if c.SharesText() {
		if computed.SameDecorations(decorations, c.Decorations) && strictness == c.Strictness {
			return
		}
		c.OwnText()
		c.Decorations, c.Strictness = decorations, strictness
		return
	}
	c.Font.Features = shapingFeatures(c.Text)
	c.TextShadows = followColor(c.TextShadows, c.Color)
	c.Decorations, c.Strictness = decorations, strictness
	if c.AccentAuto {
		c.AccentColor = c.Color
	}
	if c.CaretAuto {
		c.CaretColor = c.Color
	}
}

// snapWidths snaps the widths of borders, the outline and the gap rules
// that have a style and outline-offset to device pixels, as Chrome does,
// and keeps border-spacing to Chrome's layout units of them.
func (x *ctx) snapWidths() {
	c := x.c
	for i := range 4 {
		w := c.BorderWidth.Side(i)
		*w = x.env.snap(*w, true)
	}
	c.OutlineWidth = x.env.snap(c.OutlineWidth, true)
	if c.ColumnRuleStyle != computed.BorderNone {
		c.ColumnRuleWidth = x.env.snap(c.ColumnRuleWidth, true)
	}
	if c.RowRuleStyle != computed.BorderNone {
		c.RowRuleWidth = x.env.snap(c.RowRuleWidth, true)
	}
	c.OutlineOffset = x.env.snap(c.OutlineOffset, true)
	c.BorderSpacing = [2]float32{x.env.layoutUnits(c.BorderSpacing[0]), x.env.layoutUnits(c.BorderSpacing[1])}
}

// display is the box the element's display makes where it stands: a block for the root,
// a legend (not its pseudo-elements), a flex or grid item, a float or a box out of
// the flow.
func (x *ctx) display(root bool) {
	c := x.c
	x.webkitBox()
	if c.Display == computed.Contents && x.node != nil && !x.self && showsMoreThanContents(x.node) {
		c.Display = computed.DisplayNone
	}
	if !root && blockifies(x.parent) {
		c.Display, c.TablePart = blockified(c.Display), computed.NoTablePart
		c.Float = computed.FloatNone
	}
	if x.node != nil && !x.self && dom.TagOf(x.node) == dom.Legend {
		c.Display, c.TablePart = blockified(c.Display), computed.NoTablePart
	}
	if !root && inlinifies(x.parent) && c.Ruby == computed.NoRubyPart {
		c.Display = inlinified(c.Display)
	}
	outside := c.Position == computed.Absolute || c.Position == computed.FixedPosition
	c.StaticInline = !root && outside && blockified(c.Display) != c.Display
	if root || outside {
		c.Display, c.TablePart = blockified(c.Display), computed.NoTablePart
		c.Float = computed.FloatNone
		c.Ruby = outOfRuby(c.Ruby)
	}
	if c.Float != computed.FloatNone {
		c.Display, c.TablePart = blockified(c.Display), computed.NoTablePart
		c.Ruby = outOfRuby(c.Ruby)
	}
	if !root && c.Display == computed.Contents {
		c.HoldsItems = blockifies(x.parent)
	}
	through := c.Display == computed.Contents || c.Display == computed.Inline && c.TablePart == computed.NoTablePart
	c.HoldsRuby = !root && through && inlinifies(x.parent)
}

// webkitBox lays display: -webkit-box out as Chrome does: a vertical one
// clamping its lines as flow-root, any other as flex along its orient and
// direction on one line, packed and aligned by -webkit-box-pack and
// -webkit-box-align alone.
func (x *ctx) webkitBox() {
	c := x.c
	switch {
	case !c.WebkitBox:
	case c.BoxVertical && (c.WebkitLineClamp > 0 || c.ClampLegacy):
		if c.Display == computed.InlineFlex {
			c.Display = computed.InlineBlock
		} else {
			c.Display = computed.Block
		}
		c.FlowRoot = true
	default:
		f := c.OwnFlex()
		f.Direction = computed.Row
		if c.BoxVertical {
			f.Direction = computed.Column
		}
		if c.BoxReverse {
			f.Direction++
		}
		f.Wrap = computed.NoWrap
		f.JustifyContent, f.AlignItems = c.BoxPack, c.BoxAlign
	}
}

// outOfRuby is the ruby part of a box that floats or leaves the flow: a
// ruby stays one, laid out as a block, its parts none, as Chrome's.
func outOfRuby(part computed.RubyPart) computed.RubyPart {
	if part == computed.RubyRoot {
		return part
	}

	return computed.NoRubyPart
}

// showsMoreThanContents reports an element that is no box round its contents: a picture, a
// control that draws itself, a line break. With display: contents it shows nothing, as CSS
// Display 3 has it for its unusual elements.
func showsMoreThanContents(n *dom.Node) bool {
	switch dom.TagOf(n) { //nolint:exhaustive // the unusual elements, of all there are
	case dom.Br, dom.Canvas, dom.Iframe, dom.Img, dom.Input, dom.Meter, dom.Progress, dom.Select, dom.Svg, dom.Textarea:
		return true
	case dom.Unknown:
		return slices.Contains(unusualNames, n.TagName())
	}

	return false
}

// unusualNames are the unusual elements of CSS Display 3 a node knows by name alone.
//
//nolint:gochecknoglobals // a table
var unusualNames = []string{"audio", "embed", "frame", "frameset", "object", "video", "wbr"}

// inlinifies reports a box of style parent whose children are laid out
// inline-level, as CSS Ruby inlinifies them: a ruby, its annotations and
// the inline elements in them.
func inlinifies(parent *computed.Computed) bool {
	part := parent.Ruby

	return part == computed.RubyRoot || part == computed.RubyText || parent.HoldsRuby
}

// blockifies reports whether the children of an element of style parent are flex or grid
// items, blocks whatever their display. A -webkit-box's inline-level children stay inline,
// its lines wrapped in one item.
func blockifies(parent *computed.Computed) bool {
	switch parent.Display {
	case computed.FlexDisplay, computed.InlineFlex, computed.GridDisplay, computed.InlineGrid:
		return !parent.WebkitBox
	case computed.Contents:
		return parent.HoldsItems
	case computed.Inline, computed.Block, computed.InlineBlock, computed.DisplayNone:
		return false
	}

	return false
}

// inlinified is d made inline-level: a block an inline-block, a flex or
// grid container an inline one.
func inlinified(d computed.Display) computed.Display {
	switch d {
	case computed.Block:
		return computed.InlineBlock
	case computed.FlexDisplay:
		return computed.InlineFlex
	case computed.GridDisplay:
		return computed.InlineGrid
	case computed.Inline, computed.InlineBlock, computed.InlineFlex, computed.InlineGrid, computed.DisplayNone,
		computed.Contents:
		// already inline-level, or no box
	}

	return d
}

func blockified(d computed.Display) computed.Display {
	switch d {
	case computed.Inline, computed.InlineBlock:
		return computed.Block
	case computed.InlineFlex:
		return computed.FlexDisplay
	case computed.InlineGrid:
		return computed.GridDisplay
	case computed.Block, computed.FlexDisplay, computed.GridDisplay, computed.DisplayNone, computed.Contents:
		// already block-level, or no box
	}
	return d
}
