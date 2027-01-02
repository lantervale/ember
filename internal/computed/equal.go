package computed

import (
	"slices"

	"github.com/lantervale/ember/color"
)

// Equal reports whether s and o are the same style, each group by its
// pointer first, then field by field, as reflect.DeepEqual answers: a nil slice or map is not an empty one, a
// pointer is equal to itself or to one whose value is equal, and a NaN
// is equal to nothing but through a pointer, slice or map shared by
// both.
func (s *Computed) Equal(o *Computed) bool {
	if s == o {
		return true
	}
	if s == nil || o == nil {
		return false
	}
	return (s.Box == o.Box || s.Box.equal(o.Box)) &&
		(s.Flex == o.Flex || *s.Flex == *o.Flex) &&
		(s.Grid == o.Grid || s.Grid.equal(o.Grid)) &&
		(s.Text == o.Text || s.Text.equal(o.Text)) &&
		(s.Look == o.Look || s.Look.equal(o.Look)) &&
		s.ColorInherited == o.ColorInherited &&
		s.SetsCustoms == o.SetsCustoms &&
		s.PaintInherited == o.PaintInherited &&
		s.MixesCurrent == o.MixesCurrent &&
		s.CurrentColor == o.CurrentColor &&
		s.Customs.Equal(o.Customs) &&
		sameSlice(s.Reads, o.Reads)
}

//nolint:cyclop,gocyclo // one comparison a field
func (b *Box) equal(o *Box) bool {
	return b.Display == o.Display &&
		b.ListItem == o.ListItem &&
		b.FlowRoot == o.FlowRoot &&
		b.Table == o.Table &&
		b.TablePart == o.TablePart &&
		b.Ruby == o.Ruby &&
		b.BoxSizing == o.BoxSizing &&
		b.Position == o.Position &&
		b.StaticInline == o.StaticInline &&
		b.HoldsItems == o.HoldsItems &&
		b.HoldsRuby == o.HoldsRuby &&
		b.Float == o.Float && b.InitialLetter == o.InitialLetter &&
		b.Clear == o.Clear &&
		b.WhiteSpaceTrim == o.WhiteSpaceTrim &&
		b.VerticalAlign == o.VerticalAlign &&
		b.VerticalShift == o.VerticalShift &&
		b.Baseline == o.Baseline &&
		b.Inset == o.Inset &&
		b.Anchoring.equal(&o.Anchoring) &&
		b.Size == o.Size &&
		b.MinSize == o.MinSize &&
		b.MaxSize == o.MaxSize &&
		b.AspectRatio == o.AspectRatio &&
		b.ContainIntrinsic == o.ContainIntrinsic &&
		b.Margin == o.Margin &&
		b.Padding == o.Padding &&
		b.Border == o.Border &&
		b.Overflow == o.Overflow &&
		b.ScrollbarWidth == o.ScrollbarWidth &&
		b.ScrollbarHeight == o.ScrollbarHeight &&
		b.GutterStable == o.GutterStable &&
		b.GutterBothEdges == o.GutterBothEdges &&
		b.ScrollbarNone == o.ScrollbarNone &&
		b.ScrollbarThin == o.ScrollbarThin &&
		b.ScrollbarOverlay == o.ScrollbarOverlay &&
		b.OverlayBars == o.OverlayBars &&
		b.Root == o.Root &&
		b.Viewport.Equal(o.Viewport) && b.ViewportBars.Equal(o.ViewportBars) &&
		b.OverflowPropagated == o.OverflowPropagated &&
		b.ZIndex == o.ZIndex &&
		b.ZAuto == o.ZAuto &&
		b.ColumnCount == o.ColumnCount &&
		b.ColumnWidth == o.ColumnWidth &&
		b.ColumnHeight == o.ColumnHeight &&
		b.ColumnWrap == o.ColumnWrap &&
		b.ColumnFillAuto == o.ColumnFillAuto &&
		b.ColumnSpanAll == o.ColumnSpanAll &&
		b.ColumnRuleInsets == o.ColumnRuleInsets &&
		b.RowRuleInsets == o.RowRuleInsets &&
		b.BreakInsideAvoid == o.BreakInsideAvoid &&
		b.BreakBefore == o.BreakBefore &&
		b.BreakAfter == o.BreakAfter &&
		b.ContainerType == o.ContainerType &&
		b.WillChange.Does == o.WillChange.Does && sameSlice(b.WillChange.Names, o.WillChange.Names) &&
		b.Contain == o.Contain &&
		b.ClipMargin == o.ClipMargin &&
		b.ContentVisibility == o.ContentVisibility &&
		b.ContainerScrollState == o.ContainerScrollState &&
		b.Snap == o.Snap &&
		sameSlice(b.ContainerNames, o.ContainerNames) &&
		b.LineClamp == o.LineClamp &&
		b.NoEllipsis == o.NoEllipsis &&
		b.ClampAuto == o.ClampAuto &&
		b.ClampLegacy == o.ClampLegacy &&
		b.WebkitBox == o.WebkitBox &&
		b.BoxVertical == o.BoxVertical &&
		b.WebkitLineClamp == o.WebkitLineClamp &&
		b.BoxPack == o.BoxPack &&
		b.BoxAlign == o.BoxAlign &&
		b.BoxReverse == o.BoxReverse &&
		b.BoxFlex == o.BoxFlex &&
		b.BoxOrdinal == o.BoxOrdinal &&
		b.Overlay == o.Overlay &&
		b.Bidi == o.Bidi &&
		b.Content.equal(&o.Content) &&
		sameSlice(b.CounterReset, o.CounterReset) &&
		sameSlice(b.CounterIncrement, o.CounterIncrement) &&
		sameSlice(b.CounterSet, o.CounterSet) &&
		b.TableLayout == o.TableLayout &&
		b.Ellipsis == o.Ellipsis &&
		b.EllipsisStart == o.EllipsisStart &&
		b.TextBoxTrim == o.TextBoxTrim &&
		b.MarginTrim == o.MarginTrim
}

func (g *Grid) equal(o *Grid) bool {
	return sameSliceFunc(g.Columns, o.Columns, (*TrackRepeat).equal) &&
		sameSliceFunc(g.Rows, o.Rows, (*TrackRepeat).equal) &&
		sameSlice(g.Areas, o.Areas) &&
		sameSlice(g.AutoColumns, o.AutoColumns) &&
		sameSlice(g.AutoRows, o.AutoRows) &&
		g.Flow == o.Flow &&
		g.Lanes == o.Lanes &&
		g.LanesDense == o.LanesDense &&
		g.FitTolerance == o.FitTolerance &&
		g.Subgrid == o.Subgrid &&
		g.Column == o.Column &&
		g.Row == o.Row
}

func (r *TrackRepeat) equal(o *TrackRepeat) bool {
	return r.Count == o.Count && r.Repeated == o.Repeated && sameSlice(r.Tracks, o.Tracks) &&
		sameSliceFunc(r.Names, o.Names, func(a, b *[]string) bool { return sameSlice(*a, *b) }) &&
		sameSlice(r.Before, o.Before) && sameSlice(r.After, o.After)
}

// Equal reports whether f and o are the same font, as Computed.Equal
// compares them.
func (f Font) Equal(o Font) bool {
	return sameSlice(f.Family, o.Family) &&
		f.Size == o.Size && f.Keyword == o.Keyword && f.Absolute == o.Absolute &&
		f.Weight == o.Weight &&
		f.Italic == o.Italic && f.Slant == o.Slant && f.Stretch == o.Stretch && f.Synthesis == o.Synthesis &&
		f.Caps == o.Caps && f.Emoji == o.Emoji && f.Features == o.Features && sameSlice(f.Variations, o.Variations) &&
		f.Palette == o.Palette && f.Lang == o.Lang && f.Backwards == o.Backwards
}

// Equal reports whether t and o are the same text group, by pointer
// first.
func (t *Text) Equal(o *Text) bool {
	return t == o || t.equal(o)
}

//nolint:cyclop,gocyclo // one comparison a field
func (t *Text) equal(o *Text) bool {
	return t.Font.Equal(o.Font) &&
		t.LineHeight == o.LineHeight &&
		t.LetterSpacing == o.LetterSpacing &&
		t.FontVariant == o.FontVariant &&
		t.FeatureSettings == o.FeatureSettings &&
		t.Kerning == o.Kerning &&
		t.WordSpacing == o.WordSpacing &&
		t.Hyphenation == o.Hyphenation &&
		t.SizeAdjust == o.SizeAdjust &&
		t.Color == o.Color &&
		t.TextAlign == o.TextAlign &&
		t.AlignLast == o.AlignLast &&
		t.Justify == o.Justify &&
		t.Interactivity == o.Interactivity &&
		t.NoOpticalSizing == o.NoOpticalSizing &&
		t.DominantBaseline == o.DominantBaseline &&
		t.Dir == o.Dir &&
		t.Mode == o.Mode &&
		t.Orientation == o.Orientation &&
		t.Combine == o.Combine &&
		t.WhiteSpace == o.WhiteSpace &&
		t.TextIndent == o.TextIndent &&
		t.IndentHanging == o.IndentHanging &&
		t.IndentEachLine == o.IndentEachLine &&
		t.EmphasisStyle == o.EmphasisStyle &&
		t.EmphasisPosition == o.EmphasisPosition &&
		t.EmphasisColor == o.EmphasisColor &&
		t.TextStroke == o.TextStroke &&
		SameInk(t.Svg, o.Svg) &&
		sameSlice(t.TextShadows, o.TextShadows) &&
		sameSliceFunc(t.Decorations, o.Decorations, (*Decoration).equal) &&
		t.AccentColor == o.AccentColor &&
		t.ColorScheme == o.ColorScheme &&
		t.Dark == o.Dark &&
		t.CaretColor == o.CaretColor &&
		t.AccentAuto == o.AccentAuto &&
		t.CaretAuto == o.CaretAuto &&
		t.TextFill == o.TextFill &&
		t.TextFilled == o.TextFilled &&
		sameSlice(t.Quotes, o.Quotes) &&
		t.QuotesNone == o.QuotesNone &&
		t.ListStyle == o.ListStyle &&
		t.ListName == o.ListName &&
		t.ListImage == o.ListImage &&
		t.ListDensity == o.ListDensity &&
		t.ListGradient.equal(o.ListGradient) &&
		t.ListInside == o.ListInside &&
		t.BorderSpacing == o.BorderSpacing &&
		t.BorderCollapse == o.BorderCollapse &&
		t.EmptyCellsHide == o.EmptyCellsHide &&
		t.CaptionSide == o.CaptionSide &&
		t.TextTransform == o.TextTransform &&
		t.PixelText == o.PixelText &&
		t.ExactText == o.ExactText &&
		t.SubpixelText == o.SubpixelText &&
		t.TextRendering == o.TextRendering &&
		t.Orphans == o.Orphans &&
		t.Widows == o.Widows &&
		t.BreakWord == o.BreakWord &&
		t.BreakAnywhere == o.BreakAnywhere &&
		t.WordBreak == o.WordBreak &&
		t.LineBreak == o.LineBreak &&
		t.Strictness == o.Strictness &&
		t.TabSize == o.TabSize &&
		t.SkipInk == o.SkipInk &&
		t.UnderlineOffset == o.UnderlineOffset &&
		t.UnderlinePosition == o.UnderlinePosition &&
		t.WrapStyle == o.WrapStyle &&
		t.Hyphens == o.Hyphens &&
		t.RubyPosition == o.RubyPosition &&
		t.RubyAlign == o.RubyAlign &&
		t.HyphenChar == o.HyphenChar &&
		t.HyphenChosen == o.HyphenChosen &&
		t.TextBoxEdge == o.TextBoxEdge &&
		t.SpacingTrim == o.SpacingTrim &&
		t.Autospace == o.Autospace &&
		t.KeywordSizes == o.KeywordSizes &&
		t.ScrollbarThumb == o.ScrollbarThumb && t.ScrollbarTrack == o.ScrollbarTrack &&
		t.ScrollbarColored == o.ScrollbarColored &&
		t.ImageRendering == o.ImageRendering &&
		t.ImageOrientation == o.ImageOrientation &&
		t.Visible == o.Visible &&
		t.Collapse == o.Collapse &&
		t.PointerNone == o.PointerNone &&
		t.AppRegion == o.AppRegion &&
		t.Cursor == o.Cursor &&
		t.UserSelect == o.UserSelect
}

// SameDecorations reports whether a and b are the same decorations, as
// Equal compares them.
func SameDecorations(a, b []Decoration) bool {
	return sameSliceFunc(a, b, (*Decoration).equal)
}

func (d *Decoration) equal(o *Decoration) bool {
	return d.TextDecoration == o.TextDecoration && d.Font.Equal(o.Font) && d.Offset == o.Offset &&
		d.Position == o.Position && d.RightInVertical == o.RightInVertical
}

func (c *Content) equal(o *Content) bool {
	return c.Kind == o.Kind && sameSlice(c.Items, o.Items)
}

//nolint:cyclop,gocyclo // one comparison a field
func (l *Look) equal(o *Look) bool {
	return l.Background == o.Background &&
		l.Appearance == o.Appearance && l.Reframed == o.Reframed &&
		l.Parts.Equal(o.Parts) &&
		l.Scrollbar.Equal(o.Scrollbar) &&
		l.Resize == o.Resize && l.Resizer.Equal(o.Resizer) &&
		sameSliceFunc(l.BackgroundImages, o.BackgroundImages, (*Image).equal) &&
		sameSlice(l.BackgroundSizes, o.BackgroundSizes) &&
		sameSlice(l.BackgroundRepeats, o.BackgroundRepeats) &&
		sameSlice(l.BackgroundPositionsX, o.BackgroundPositionsX) &&
		sameSlice(l.BackgroundPositionsY, o.BackgroundPositionsY) &&
		sameSlice(l.BackgroundAttachments, o.BackgroundAttachments) &&
		sameSlice(l.BackgroundOrigins, o.BackgroundOrigins) &&
		sameSlice(l.BackgroundClips, o.BackgroundClips) &&
		sameSlice(l.BackgroundBlends, o.BackgroundBlends) &&
		l.Rare.equal(o.Rare) &&
		l.ObjectFit == o.ObjectFit &&
		l.ObjectPosition == o.ObjectPosition &&
		l.BorderColor == o.BorderColor &&
		l.BorderStyle == o.BorderStyle &&
		l.BorderHidden == o.BorderHidden &&
		l.BorderWidth == o.BorderWidth &&
		l.Radius == o.Radius &&
		l.CornerShapes == o.CornerShapes &&
		sameSlice(l.Shadows, o.Shadows) &&
		l.OutlineWidth == o.OutlineWidth &&
		l.OutlineStyle == o.OutlineStyle &&
		l.OutlineColor == o.OutlineColor &&
		l.OutlineOffset == o.OutlineOffset &&
		l.ColumnRuleWidth == o.ColumnRuleWidth &&
		l.ColumnRuleStyle == o.ColumnRuleStyle &&
		l.ColumnRuleColor == o.ColumnRuleColor &&
		l.RowRuleWidth == o.RowRuleWidth &&
		l.RowRuleStyle == o.RowRuleStyle &&
		l.RowRuleColor == o.RowRuleColor &&
		l.ColumnRuleWidths.Equal(o.ColumnRuleWidths) &&
		l.RowRuleWidths.Equal(o.RowRuleWidths) &&
		l.ColumnRuleColors.Equal(o.ColumnRuleColors) &&
		l.RowRuleColors.Equal(o.RowRuleColors) &&
		l.ColumnRuleBreak == o.ColumnRuleBreak &&
		l.RowRuleBreak == o.RowRuleBreak &&
		l.ColumnRuleItems == o.ColumnRuleItems &&
		l.RowRuleItems == o.RowRuleItems &&
		l.ColumnOverRow == o.ColumnOverRow &&
		l.Opacity == o.Opacity &&
		sameSlice(l.Transform, o.Transform) &&
		l.TransformOrigin == o.TransformOrigin &&
		l.TransformOriginZ == o.TransformOriginZ &&
		l.Perspective == o.Perspective &&
		l.PerspectiveOrigin == o.PerspectiveOrigin &&
		l.Translate == o.Translate &&
		l.Rotate == o.Rotate &&
		l.Scale == o.Scale &&
		sameSlice(l.Filters, o.Filters) &&
		sameSlice(l.BackdropFilters, o.BackdropFilters) &&
		l.BlendMode == o.BlendMode &&
		l.Isolate == o.Isolate &&
		l.Stacks == o.Stacks &&
		l.BackfaceHidden == o.BackfaceHidden &&
		l.ClonesDecoration == o.ClonesDecoration &&
		sameSlice(l.Transitions, o.Transitions) &&
		sameSlice(l.Animations, o.Animations) &&
		sameTransitionLists(l.TransitionLists, o.TransitionLists) &&
		sameAnimationLists(l.AnimationLists, o.AnimationLists) &&
		l.TextDecoration == o.TextDecoration &&
		l.highlightsEqual(o)
}

// equal compares two rare looks, the shared one first by its pointer.
func (l *Rare) equal(o *Rare) bool {
	if l == o {
		return true
	}
	return l.masksEqual(o) && l.shapesEqual(o)
}

// masksEqual compares the mask layers, the mask box images and the
// border image.
func (l *Rare) masksEqual(o *Rare) bool {
	return sameSliceFunc(l.MaskImages, o.MaskImages, (*Image).equal) &&
		sameSlice(l.MaskSizes, o.MaskSizes) &&
		sameSlice(l.MaskRepeats, o.MaskRepeats) &&
		sameSlice(l.MaskPositionsX, o.MaskPositionsX) &&
		sameSlice(l.MaskPositionsY, o.MaskPositionsY) &&
		sameSlice(l.MaskOrigins, o.MaskOrigins) &&
		sameSlice(l.MaskClips, o.MaskClips) &&
		sameSlice(l.MaskModes, o.MaskModes) &&
		sameSlice(l.MaskComposites, o.MaskComposites) &&
		l.MaskBoxImage.Image.equal(&o.MaskBoxImage.Image) &&
		l.MaskBoxImage.Width == o.MaskBoxImage.Width && l.MaskBoxImage.Outset == o.MaskBoxImage.Outset &&
		l.MaskBoxImage.Repeat == o.MaskBoxImage.Repeat &&
		l.MaskBorder.Image.equal(&o.MaskBorder.Image) &&
		l.MaskBorder.Width == o.MaskBorder.Width && l.MaskBorder.Outset == o.MaskBorder.Outset &&
		l.MaskBorder.Repeat == o.MaskBorder.Repeat &&
		l.MaskBorderLuminance == o.MaskBorderLuminance &&
		l.BorderImage.equal(&o.BorderImage) &&
		l.BorderImageRepeat == o.BorderImageRepeat &&
		l.BorderImageWidth == o.BorderImageWidth &&
		l.BorderImageOutset == o.BorderImageOutset
}

// shapesEqual compares the clip and shape paths, the border shape, the
// motion path, the clip and the object view box.
func (l *Rare) shapesEqual(o *Rare) bool {
	return l.ClipPath.Equal(&o.ClipPath) &&
		l.BorderShape.Equal(&o.BorderShape) &&
		l.ShapeOutside.Equal(&o.ShapeOutside) &&
		l.ShapeMargin == o.ShapeMargin &&
		l.ShapeImageThreshold == o.ShapeImageThreshold &&
		l.OffsetPath.Equal(&o.OffsetPath) &&
		l.OffsetDistance == o.OffsetDistance &&
		l.OffsetPosition == o.OffsetPosition &&
		l.OffsetAnchor == o.OffsetAnchor &&
		l.OffsetRotate == o.OffsetRotate &&
		l.Clip == o.Clip &&
		l.ObjectViewBox == o.ObjectViewBox
}

// HighlightsEqual reports whether s and o colour their text's selection
// and placeholder alike: what an element's children take from it
// through their ::selection.
func (s *Computed) HighlightsEqual(o *Computed) bool {
	return s.Look == o.Look || s.highlightsEqual(o.Look)
}

// highlightsEqual compares the ::placeholder and ::selection fields.
func (l *Look) highlightsEqual(o *Look) bool {
	return l.PlaceholderColor == o.PlaceholderColor &&
		l.HasPlaceholder == o.HasPlaceholder &&
		l.SelectionColor == o.SelectionColor &&
		l.HasSelection == o.HasSelection &&
		l.SelectionText == o.SelectionText &&
		l.HasSelectionText == o.HasSelectionText &&
		sameSlice(l.SelectionShadows, o.SelectionShadows) &&
		l.HasSelectionShadows == o.HasSelectionShadows &&
		l.SelectionDecoration == o.SelectionDecoration &&
		l.HasSelectionDecoration == o.HasSelectionDecoration &&
		l.SelectionStroke == o.SelectionStroke &&
		l.HasSelectionStroke == o.HasSelectionStroke
}

func (i *Image) equal(o *Image) bool {
	sameSource := i.Source == o.Source && i.Text == o.Text
	sameSize := i.Density == o.Density && i.Slice == o.Slice
	return sameSource && sameSize && i.Fill == o.Fill && i.Gradient.equal(o.Gradient) &&
		i.Fallback.equal(o.Fallback) && sameSliceFunc(i.Fades, o.Fades, (*Fade).equal) &&
		sameSlice(i.Filters, o.Filters)
}

func (g *Gradient) equal(o *Gradient) bool {
	if g == o {
		return true
	}
	if g == nil || o == nil {
		return false
	}
	return g.Kind == o.Kind &&
		g.Repeating == o.Repeating &&
		g.Angle == o.Angle &&
		g.Corner == o.Corner &&
		g.At == o.At &&
		g.Circle == o.Circle &&
		g.Size == o.Size &&
		g.Sized == o.Sized &&
		g.Radii == o.Radii &&
		sameSlice(g.Stops, o.Stops)
}

func sameSlice[T comparable](a, b []T) bool {
	if len(a) != len(b) || (a == nil) != (b == nil) {
		return false
	}
	return len(a) == 0 || &a[0] == &b[0] || slices.Equal(a, b)
}

func sameSliceFunc[T any](a, b []T, equal func(a, b *T) bool) bool {
	if len(a) != len(b) || (a == nil) != (b == nil) {
		return false
	}
	if len(a) == 0 || &a[0] == &b[0] {
		return true
	}
	for i := range a {
		if !equal(&a[i], &b[i]) {
			return false
		}
	}
	return true
}

// LayoutEqual reports whether s and o are equal in what layout reads:
// not in colours, backgrounds, borders' looks, shadows or opacity, which
// paint reads through Shown. Transforms are read by both: their own
// values grow a scroller's overflow, and their animations repaint. So is
// image-orientation: none swaps a turned picture's sides,
// object-view-box is a picture's natural size, and a range's goes with
// its appearance. A filter and a perspective are paint's, but for the
// fixed boxes they make the element hold. So are the borders' looks, but in
// a table whose borders collapse, where layout says which border an edge
// takes. The groups are compared by pointer first.
func (s *Computed) LayoutEqual(o *Computed) bool {
	if s == o {
		return true
	}
	if s == nil || o == nil {
		return false
	}
	return (s.Box == o.Box || s.Box.equal(o.Box)) &&
		(s.Flex == o.Flex || *s.Flex == *o.Flex) &&
		(s.Grid == o.Grid || s.Grid.equal(o.Grid)) &&
		(s.Text == o.Text || s.Text.layoutEqual(o.Text)) &&
		(s.Look == o.Look || s.Look.layoutEqual(o.Look) && s.HoldsFixed() == o.HoldsFixed() && s.sharedBordersEqual(o))
}

// sharedBordersEqual reports whether s and o give the edges of their table the same borders to
// choose from: true for an element that shares none.
func (s *Computed) sharedBordersEqual(o *Computed) bool {
	if !s.sharesBorders() {
		return true
	}

	return s.BorderColor == o.BorderColor && s.BorderStyle == o.BorderStyle && s.BorderHidden == o.BorderHidden
}

// sharesBorders reports a table whose borders collapse, or a part of one that has borders.
func (s *Computed) sharesBorders() bool {
	isPart := s.TablePart != NoTablePart && s.TablePart != TableCaption

	return s.BorderCollapse && (s.Table || isPart)
}

// layoutEqual is equal but for the fields paint alone reads.
func (t *Text) layoutEqual(o *Text) bool {
	a, b := *t, *o
	a.withoutPaint()
	b.withoutPaint()

	return a.equal(&b)
}

// withoutPaint zeroes the fields of the group paint alone reads.
func (t *Text) withoutPaint() {
	var zero color.Color
	t.Color, t.AccentColor, t.CaretColor, t.EmphasisColor = zero, zero, zero, zero
	t.AccentAuto, t.CaretAuto = false, false
	t.TextStroke, t.TextFill, t.TextFilled = TextStroke{}, zero, false
	t.Svg = nil
	t.TextShadows, t.Decorations = nil, nil
	t.ColorScheme, t.Dark = 0, false
	t.Visible, t.PointerNone, t.AppRegion, t.Cursor, t.UserSelect = false, false, 0, "", 0
	t.ImageRendering, t.ScrollbarColored, t.ScrollbarThumb, t.ScrollbarTrack = 0, false, zero, zero
}

// layoutEqual is equal on the fields layout reads of the group: the
// transforms, object-view-box, the appearance and box-decoration-break.
func (l *Look) layoutEqual(o *Look) bool {
	return l.Appearance == o.Appearance &&
		l.ClonesDecoration == o.ClonesDecoration &&
		sameSlice(l.Transform, o.Transform) &&
		l.TransformOrigin == o.TransformOrigin &&
		l.Translate == o.Translate &&
		l.Rotate == o.Rotate &&
		l.Scale == o.Scale &&
		l.ObjectViewBox == o.ObjectViewBox
}
