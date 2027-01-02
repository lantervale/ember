package cascade

import (
	"maps"
	"math"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
)

// engineProps is the engine's half of every longhand, by name: how a value is
// placed, inherited and animated. languageProps is the language's.
//
//nolint:gochecknoglobals // the longhands' table
var engineProps = func() map[string]engineProp {
	m := map[string]engineProp{
		"display": describedDisplay().engine(),
		computed.PropInitialLetter: describedPlain(
			func(c *computed.Computed) *computed.InitialLetter { return &c.InitialLetter },
			flips[computed.InitialLetter](),
		).engine(),
		"float": describedOn(
			func(c *computed.Computed) *computed.Float { return &c.Float },
			(*ctx).resolveFloat,
			flips[computed.Float](),
		).engine(),
		"direction": describedKeyword(
			func(c *computed.Computed) *computed.Direction { return &c.Dir },
		).engine().still(),
		computed.PropWritingMode: describedKeyword(
			func(c *computed.Computed) *computed.WritingMode { return &c.Mode },
		).engine().still(),
		"text-orientation": describedKeyword(
			func(c *computed.Computed) *computed.TextOrientation { return &c.Orientation },
		).engine(),
		"text-combine-upright": describedKeyword(func(c *computed.Computed) *bool { return &c.Combine }).engine(),
		"unicode-bidi": describedKeyword(
			func(c *computed.Computed) *computed.UnicodeBidi { return &c.Bidi },
		).engine().still(),
		"vertical-align": describedVerticalAlign().engine(),
		"clear": describedOn(
			func(c *computed.Computed) *computed.Clear { return &c.Clear },
			(*ctx).resolveClear,
			flips[computed.Clear](),
		).engine(),
		"container-type": describedContainerType().engine(),
		"will-change": describedPlain(
			func(c *computed.Computed) *computed.WillChange { return &c.WillChange },
			flips[computed.WillChange](),
		).engine().still(),
		"container-name": describedPlain(
			func(c *computed.Computed) *[]string { return &c.ContainerNames },
			flips[[]string](),
		).engine(),
		"box-sizing": describedKeyword(
			func(c *computed.Computed) *computed.BoxSizing { return &c.BoxSizing },
		).engine(),
		"position": describedKeyword(func(c *computed.Computed) *computed.Position {
			return &c.Position
		}).engine(),
		"width":      sizeProp(func(c *computed.Computed) *computed.Length { return &c.Size.Width }),
		"height":     sizeProp(func(c *computed.Computed) *computed.Length { return &c.Size.Height }),
		"min-width":  sizeProp(func(c *computed.Computed) *computed.Length { return &c.MinSize.Width }),
		"min-height": sizeProp(func(c *computed.Computed) *computed.Length { return &c.MinSize.Height }),
		"max-width":  sizeProp(func(c *computed.Computed) *computed.Length { return &c.MaxSize.Width }),
		"max-height": sizeProp(func(c *computed.Computed) *computed.Length { return &c.MaxSize.Height }),
		computed.PropAspectRatio: describedPlain(
			func(c *computed.Computed) *computed.Ratio { return &c.AspectRatio },
			ratios,
		).engine(),
		"overflow-x": describedKeyword(
			func(c *computed.Computed) *computed.Overflow { return &c.Overflow.Width },
		).engine(),
		"overflow-y": describedKeyword(
			func(c *computed.Computed) *computed.Overflow { return &c.Overflow.Height },
		).engine(),
		computed.PropZIndex: describedZIndex().engine(),

		"flex-direction": describedKeyword(
			func(c *computed.Computed) *computed.FlexDirection { return &c.OwnFlex().Direction },
		).engine(),
		computed.PropFlexWrap: describedPlain(
			func(c *computed.Computed) *computed.FlexWrap { return &c.OwnFlex().Wrap },
			flips[computed.FlexWrap](),
		).engine(),
		computed.PropFlexLineCount: describedOn(
			func(c *computed.Computed) *int { return &c.OwnFlex().LineCount },
			(*ctx).resolveLineCount,
			integers(1),
		).engine(),
		"flex-grow": describedOn(
			func(c *computed.Computed) *float32 { return &c.OwnFlex().Grow },
			(*ctx).resolveNumber,
			numbers(0, math.MaxFloat32),
		).engine(),
		"flex-shrink": describedOn(
			func(c *computed.Computed) *float32 { return &c.OwnFlex().Shrink },
			(*ctx).resolveNumber,
			numbers(0, math.MaxFloat32),
		).engine(),
		"flex-basis": sizeProp(func(c *computed.Computed) *computed.Length { return &c.OwnFlex().Basis }),
		"row-gap": describedLength(
			func(c *computed.Computed) *computed.Length {
				return &c.OwnFlex().Gap.Height
			},
			sizeLength,
		).engine(),
		"column-gap": describedLength(
			func(c *computed.Computed) *computed.Length {
				return &c.OwnFlex().Gap.Width
			},
			sizeLength,
		).engine(),
		computed.PropAlignItems: describedAlign(
			func(c *computed.Computed) *computed.Align { return &c.OwnFlex().AlignItems },
		).engine(),
		"align-self": describedAlign(
			func(c *computed.Computed) *computed.Align { return &c.OwnFlex().AlignSelf },
		).engine(),
		"align-content": describedAlign(
			func(c *computed.Computed) *computed.Align { return &c.OwnFlex().AlignContent },
		).engine(),
		computed.PropJustifyContent: describedAlign(func(c *computed.Computed) *computed.Align {
			return &c.OwnFlex().JustifyContent
		}).engine(),
		"justify-items": describedAlign(
			func(c *computed.Computed) *computed.Align { return &c.OwnFlex().JustifyItems },
		).engine(),
		"justify-self": describedAlign(
			func(c *computed.Computed) *computed.Align { return &c.OwnFlex().JustifySelf },
		).engine(),
		computed.PropOrder: describedOn(
			func(c *computed.Computed) *int { return &c.OwnFlex().Order },
			(*ctx).resolveWhole,
			integers(math.MinInt),
		).engine(),

		computed.PropColumnCount: describedOn(
			func(c *computed.Computed) *int { return &c.ColumnCount },
			(*ctx).resolveCount,
			counts,
		).engine(),
		"column-width": describedLength(
			func(c *computed.Computed) *computed.Length { return &c.ColumnWidth },
			sizeLength,
		).engine(),
		"column-height": describedLength(
			func(c *computed.Computed) *computed.Length { return &c.ColumnHeight },
			sizeLength,
		).engine(),
		"column-wrap": describedKeyword(
			func(c *computed.Computed) *computed.ColumnWrap { return &c.ColumnWrap },
		).engine(),
		"column-fill": describedPlain(
			func(c *computed.Computed) *bool { return &c.ColumnFillAuto },
			flips[bool](),
		).engine(),
		"column-span": describedPlain(
			func(c *computed.Computed) *bool { return &c.ColumnSpanAll },
			flips[bool](),
		).engine(),
		computed.PropColumnRuleWidth: ruleWidthList(computed.ColumnRuleWidth, computed.ColumnRuleWidths),
		"column-rule-style": describedKeyword(
			func(c *computed.Computed) *computed.BorderStyle { return &c.ColumnRuleStyle },
		).engine(),
		computed.PropColumnRuleColor: ruleColourList(computed.ColumnRuleCurrent, computed.ColumnRuleColor,
			computed.ColumnRuleColors),
		computed.PropRowRuleWidth: ruleWidthList(computed.RowRuleWidth, computed.RowRuleWidths),
		"row-rule-style": describedKeyword(
			func(c *computed.Computed) *computed.BorderStyle { return &c.RowRuleStyle },
		).engine(),
		computed.PropRowRuleColor: ruleColourList(computed.RowRuleCurrent, computed.RowRuleColor, computed.RowRuleColors),
		"column-rule-break": describedKeyword(
			func(c *computed.Computed) *computed.RuleBreak { return &c.ColumnRuleBreak },
		).engine(),
		"row-rule-break": describedKeyword(
			func(c *computed.Computed) *computed.RuleBreak { return &c.RowRuleBreak },
		).engine(),
		"column-rule-visibility-items": describedKeyword(
			func(c *computed.Computed) *computed.RuleItems { return &c.ColumnRuleItems },
		).engine(),
		"row-rule-visibility-items": describedKeyword(
			func(c *computed.Computed) *computed.RuleItems { return &c.RowRuleItems },
		).engine(),
		"rule-overlap": describedPlain(
			func(c *computed.Computed) *bool { return &c.ColumnOverRow },
			flips[bool](),
		).engine(),
		"break-inside": describedPlain(
			func(c *computed.Computed) *bool { return &c.BreakInsideAvoid },
			flips[bool](),
		).engine(),
		"break-before": describedKeyword(
			func(c *computed.Computed) *computed.Break { return &c.BreakBefore },
		).engine(),
		"break-after": describedKeyword(
			func(c *computed.Computed) *computed.Break { return &c.BreakAfter },
		).engine(),
		"line-clamp": describedLineClamp().engine(),
		"-webkit-line-clamp": describedPlain(
			func(c *computed.Computed) *int { return &c.WebkitLineClamp },
			flips[int](),
		).engine(),
		"-webkit-box-orient": describedPlain(
			func(c *computed.Computed) *bool { return &c.BoxVertical },
			flips[bool](),
		).engine(),
		"-webkit-box-pack": describedKeyword(
			func(c *computed.Computed) *computed.Align { return &c.BoxPack },
		).engine(),
		"-webkit-box-align": describedKeyword(
			func(c *computed.Computed) *computed.Align { return &c.BoxAlign },
		).engine(),
		"-webkit-box-direction": describedPlain(
			func(c *computed.Computed) *bool { return &c.BoxReverse },
			flips[bool](),
		).engine(),
		"-webkit-box-flex": describedOn(
			func(c *computed.Computed) *float32 { return &c.BoxFlex },
			(*ctx).resolveNumber,
			numbers(0, math.MaxFloat32),
		).engine(),
		"-webkit-box-ordinal-group": describedPlain(
			func(c *computed.Computed) *int { return &c.BoxOrdinal },
			integers(1),
		).engine(),
		computed.PropOrphans: describedOn(
			func(c *computed.Computed) *int { return &c.Orphans },
			(*ctx).resolveAtLeastOne,
			integers(1),
		).engine(),
		computed.PropWidows: describedOn(
			func(c *computed.Computed) *int { return &c.Widows },
			(*ctx).resolveAtLeastOne,
			integers(1),
		).engine(),

		"grid-template-columns": describedTemplate(func(c *computed.Computed) (*[]computed.TrackRepeat, *bool) {
			return &c.OwnGrid().Columns, &c.OwnGrid().Subgrid.Width
		}).engine(),
		"grid-template-rows": describedTemplate(func(c *computed.Computed) (*[]computed.TrackRepeat, *bool) {
			return &c.OwnGrid().Rows, &c.OwnGrid().Subgrid.Height
		}).engine(),
		"grid-template-areas": describedPlain(
			func(c *computed.Computed) *[]computed.GridArea { return &c.OwnGrid().Areas },
			flips[[]computed.GridArea](),
		).engine(),
		"grid-auto-columns": describedOn(
			func(c *computed.Computed) *[]computed.Track { return &c.OwnGrid().AutoColumns },
			(*ctx).resolveAutoTracks,
			flips[[]computed.Track](),
		).engine(),
		"grid-auto-rows": describedOn(
			func(c *computed.Computed) *[]computed.Track { return &c.OwnGrid().AutoRows },
			(*ctx).resolveAutoTracks,
			flips[[]computed.Track](),
		).engine(),
		"grid-lanes-direction": describedPlain(
			func(c *computed.Computed) *computed.LanesDirection { return &c.OwnGrid().Lanes },
			flips[computed.LanesDirection](),
		).engine(),
		"grid-lanes-pack": describedPlain(
			func(c *computed.Computed) *bool { return &c.OwnGrid().LanesDense },
			flips[bool](),
		).engine(),
		"fit-tolerance": describedOn(
			func(c *computed.Computed) *computed.FitTolerance { return &c.OwnGrid().FitTolerance },
			(*ctx).resolveTolerance,
			tolerances,
		).engine(),
		"grid-auto-flow": describedPlain(
			func(c *computed.Computed) *computed.GridFlow { return &c.OwnGrid().Flow },
			flips[computed.GridFlow](),
		).engine(),
		"grid-column-start": describedOn(
			func(c *computed.Computed) *computed.GridLine { return &c.OwnGrid().Column[0] },
			(*ctx).resolveGridLine,
			flips[computed.GridLine](),
		).engine(),
		"grid-column-end": describedOn(
			func(c *computed.Computed) *computed.GridLine { return &c.OwnGrid().Column[1] },
			(*ctx).resolveGridLine,
			flips[computed.GridLine](),
		).engine(),
		"grid-row-start": describedOn(
			func(c *computed.Computed) *computed.GridLine { return &c.OwnGrid().Row[0] },
			(*ctx).resolveGridLine,
			flips[computed.GridLine](),
		).engine(),
		"grid-row-end": describedOn(
			func(c *computed.Computed) *computed.GridLine { return &c.OwnGrid().Row[1] },
			(*ctx).resolveGridLine,
			flips[computed.GridLine](),
		).engine(),

		"font-family": describedPlain(
			func(c *computed.Computed) *[]string { return &c.Font.Family },
			flips[[]string](),
		).engine(),
		"font-size": describedOn(
			func(c *computed.Computed) *float32 { return &c.Font.Size },
			(*ctx).resolveFontSize,
			numbers(0, math.MaxFloat32),
		).engine(),
		"font-weight": describedOn(
			func(c *computed.Computed) *float32 { return &c.Font.Weight },
			(*ctx).resolveWeight,
			weights,
		).engine(),
		computed.PropFontStyle: describedFontStyle().engine(),
		computed.PropFontPalette: describedPlain(
			func(c *computed.Computed) *string { return &c.Font.Palette },
			palettesMoving,
		).engine(),
		"font-stretch": describedOn(
			func(c *computed.Computed) *float32 { return &c.Font.Stretch },
			(*ctx).resolveStretch,
			numbers(0, math.MaxFloat32),
		).engine(),
		computed.PropSynthWeight:    describedSynthesis(computed.PropSynthWeight).engine(),
		computed.PropSynthStyle:     describedSynthesis(computed.PropSynthStyle).engine(),
		computed.PropSynthSmallCaps: describedSynthesis(computed.PropSynthSmallCaps).engine(),
		computed.PropSynthPosition:  describedSynthesis(computed.PropSynthPosition).engine(),
		computed.PropFontVariations: describedPlain(
			func(c *computed.Computed) *[]computed.FontVariation { return &c.Font.Variations },
			fontVariationsMoving,
		).engine(),
		"line-height": describedOn(
			func(c *computed.Computed) *computed.LineHeight { return &c.LineHeight },
			(*ctx).resolveLineHeight,
			lineHeights,
		).engine(),
		computed.PropCaps: describedKeyword(func(c *computed.Computed) *computed.FontCaps { return &c.Font.Caps }).engine(),
		computed.PropEmoji: describedKeyword(
			func(c *computed.Computed) *computed.FontEmoji { return &c.Font.Emoji },
		).engine(),
		computed.PropLigatures: describedPlain(
			func(c *computed.Computed) *string { return &c.FontVariant.Ligatures },
			flips[string](),
		).engine(),
		computed.PropNumeric: describedPlain(
			func(c *computed.Computed) *string { return &c.FontVariant.Numeric },
			flips[string](),
		).engine(),
		computed.PropEastAsian: describedPlain(
			func(c *computed.Computed) *string { return &c.FontVariant.EastAsian },
			flips[string](),
		).engine(),
		computed.PropAlternates: describedPlain(
			func(c *computed.Computed) *string { return &c.FontVariant.Alternates },
			flips[string](),
		).engine(),
		computed.PropPosition: describedPlain(
			func(c *computed.Computed) *string { return &c.FontVariant.Position },
			flips[string](),
		).engine(),
		computed.PropFeatures: describedPlain(
			func(c *computed.Computed) *string { return &c.FeatureSettings },
			flips[string](),
		).engine(),
		computed.PropOpticalSizing: describedKeyword(func(c *computed.Computed) *bool { return &c.NoOpticalSizing }).engine(),
		computed.PropKerning: describedKeyword(
			func(c *computed.Computed) *computed.FontKerning { return &c.Kerning },
		).engine(),
		computed.PropFontSizeAdjust: describedOn(
			func(c *computed.Computed) *computed.FontSizeAdjust { return &c.SizeAdjust },
			(*ctx).resolveSizeAdjust,
			sizeAdjusts,
		).engine(),
		computed.PropHyphenateChars: describedOn(
			func(c *computed.Computed) *computed.HyphenChars { return &c.Hyphenation.Chars },
			(*ctx).resolveHyphenChars,
			hyphenCharsMoving,
		).engine(),
		computed.PropHyphenateLines: describedOn(
			func(c *computed.Computed) *computed.HyphenLines { return &c.Hyphenation.Lines },
			(*ctx).resolveLines,
			hyphenLinesMoving,
		).engine(),
		"letter-spacing": describedOn(
			func(c *computed.Computed) *computed.Spacing { return &c.LetterSpacing },
			(*ctx).resolveSpacing,
			textSpacings,
		).engine(),
		"word-spacing": describedOn(
			func(c *computed.Computed) *computed.Spacing { return &c.WordSpacing },
			(*ctx).resolveSpacing,
			textSpacings,
		).engine(),
		"color": describedTextColor().engine(),
		computed.PropColorScheme: describedPlain(
			func(c *computed.Computed) *computed.ColorScheme { return &c.ColorScheme },
			flips[computed.ColorScheme](),
		).engine(),
		"-webkit-font-smoothing": describedSmoothing().engine(),
		"text-rendering": describedKeyword(
			func(c *computed.Computed) *computed.TextRendering { return &c.TextRendering },
		).engine(),
		computed.PropTextTransform: describedPlain(
			func(c *computed.Computed) *computed.TextTransform { return &c.TextTransform },
			flips[computed.TextTransform](),
		).engine(),
		computed.PropTextAlignLast: describedOn(
			func(c *computed.Computed) *computed.LastLine { return &c.AlignLast },
			(*ctx).resolveLastLine,
			flips[computed.LastLine](),
		).engine(),
		computed.PropTextJustify: describedPlain(
			func(c *computed.Computed) *string { return &c.Justify },
			flips[string](),
		).engine(),
		computed.PropInteractivity: describedPlain(
			func(c *computed.Computed) *string { return &c.Interactivity },
			flips[string](),
		).engine(),
		computed.PropOverlay: describedOn(overlayValue, (*ctx).resolveOverlay, flips[string]()).engine(),
		computed.PropAlignmentBaseline: describedPlain(
			func(c *computed.Computed) *string { return &c.Baseline.Alignment },
			flips[string](),
		).engine(),
		computed.PropDominantBaseline: describedPlain(
			func(c *computed.Computed) *string { return &c.DominantBaseline },
			flips[string](),
		).engine(),
		computed.PropBaselineSource: describedPlain(
			func(c *computed.Computed) *string { return &c.Baseline.Source },
			flips[string](),
		).engine(),
		computed.PropBaselineShift: describedOn(
			func(c *computed.Computed) *computed.BaselineShift { return &c.Baseline.Shift },
			(*ctx).resolveBaselineShift,
			baselineShiftMoving,
		).engine(),
		computed.PropWhiteSpaceTrim: describedPlain(
			func(c *computed.Computed) *string { return &c.WhiteSpaceTrim },
			flips[string](),
		).engine(),
		"text-align": describedKeyword(
			func(c *computed.Computed) *computed.TextAlign { return &c.TextAlign },
		).engine(),
		"text-indent": describedIndent().engine(),
		"caption-side": describedKeyword(
			func(c *computed.Computed) *computed.CaptionSide { return &c.CaptionSide },
		).engine(),
		"empty-cells": describedPlain(
			func(c *computed.Computed) *bool { return &c.EmptyCellsHide },
			flips[bool](),
		).engine(),
		"border-collapse": describedPlain(
			func(c *computed.Computed) *bool { return &c.BorderCollapse },
			flips[bool](),
		).engine(),
		"table-layout": describedKeyword(
			func(c *computed.Computed) *computed.TableLayout { return &c.TableLayout },
		).engine(),
		"border-spacing": describedOn(
			func(c *computed.Computed) *[2]float32 { return &c.BorderSpacing },
			(*ctx).resolveBorderSpacing,
			spacings,
		).engine(),
		"overflow-wrap": describedOverflowWrap().engine(),
		"text-decoration-skip-ink": describedKeyword(
			func(c *computed.Computed) *computed.SkipInk { return &c.SkipInk },
		).engine(),
		"tab-size": describedOn(
			func(c *computed.Computed) *computed.TabSize { return &c.TabSize },
			(*ctx).resolveTabSize,
			tabSizes,
		).engine(),
		"word-break": describedKeyword(
			func(c *computed.Computed) *computed.WordBreak { return &c.WordBreak },
		).engine(),
		"line-break": describedKeyword(
			func(c *computed.Computed) *computed.LineBreak { return &c.LineBreak },
		).engine(),
		"scrollbar-width":  describedScrollbarWidth().engine(),
		"scrollbar-gutter": describedScrollbarGutter().engine(),
		"scrollbar-color":  describedScrollbarColour().engine(),
		"text-overflow": describedPlain(
			func(c *computed.Computed) *bool { return &c.Ellipsis },
			flips[bool](),
		).engine(),
		"list-style-image": listStyleImageProp(),
		"list-style-position": describedPlain(
			func(c *computed.Computed) *bool { return &c.ListInside },
			flips[bool](),
		).engine(),
		computed.PropListStyleType: describedListStyleType().engine(),

		"visibility": describedVisibility().engine(),
		"pointer-events": describedPlain(
			func(c *computed.Computed) *bool { return &c.PointerNone },
			flips[bool](),
		).engine(),
		"app-region": describedKeyword(
			func(c *computed.Computed) *computed.AppRegion { return &c.AppRegion },
		).engine(),
		"user-select": describedPlain(
			func(c *computed.Computed) *computed.UserSelect { return &c.UserSelect },
			flips[computed.UserSelect](),
		).engine(),
		"cursor": describedPlain(
			func(c *computed.Computed) *computed.Cursor {
				return &c.Cursor
			},
			flips[computed.Cursor](),
		).engine(),

		"background-color": describedCurrentColor(
			computed.BackgroundCurrent,
			func(c *computed.Computed) *color.Color { return &c.Background },
		).engine().painted(),
		"background-image": backgroundImageProp(),
		"mask-image":       maskImageProp(),
		"clip-path": describedOn(
			func(c *computed.Computed) *computed.ClipPath { return &c.OwnRare().ClipPath },
			(*ctx).resolveShape,
			clipPaths,
		).engine().painted(),
		"border-shape": describedOn(
			func(c *computed.Computed) *computed.BorderShape { return &c.OwnRare().BorderShape },
			(*ctx).resolveBorderShape,
			borderShapes,
		).engine(),
		"shape-outside": describedOn(
			func(c *computed.Computed) *computed.ClipPath { return &c.OwnRare().ShapeOutside },
			(*ctx).resolveShape,
			clipPaths,
		).engine(),
		"shape-margin": describedLength(
			func(c *computed.Computed) *computed.Length {
				return &c.OwnRare().ShapeMargin
			},
			sizeLength,
		).engine(),
		"offset-path": describedOn(
			func(c *computed.Computed) *computed.OffsetPath { return &c.OwnRare().OffsetPath },
			(*ctx).resolveOffsetPath,
			offsetPaths,
		).engine(),
		"offset-distance": describedLength(
			func(c *computed.Computed) *computed.Length { return &c.OwnRare().OffsetDistance },
			anyLength,
		).engine(),
		"offset-position": describedOn(
			func(c *computed.Computed) *computed.OffsetPlace { return &c.OwnRare().OffsetPosition },
			(*ctx).resolveOffsetPlace,
			offsetPlaces,
		).engine(),
		"offset-anchor": describedOn(
			func(c *computed.Computed) *computed.OffsetPlace { return &c.OwnRare().OffsetAnchor },
			(*ctx).resolveOffsetPlace,
			offsetPlaces,
		).engine(),
		"offset-rotate": describedOn(
			func(c *computed.Computed) *computed.OffsetRotation { return &c.OwnRare().OffsetRotate },
			(*ctx).resolveOffsetRotate,
			offsetRotations,
		).engine(),
		"shape-image-threshold": describedOn(
			func(c *computed.Computed) *float32 { return &c.OwnRare().ShapeImageThreshold },
			(*ctx).resolveFraction,
			numbers(0, 1),
		).engine(),
		"clip": describedOn(
			func(c *computed.Computed) *computed.ClipRect { return &c.OwnRare().Clip },
			(*ctx).resolveClipRect,
			clipRects,
		).engine().painted(),
		"text-shadow": describedOn(
			func(c *computed.Computed) *[]computed.Shadow { return &c.TextShadows },
			(*ctx).resolveShadows,
			shadows,
		).engine(),
		// thin, medium and thick are drawn 1, 3 and 5 pixels wide, as a
		// border's are, though Chrome's getComputedStyle writes them as
		// 48ths of the font size
		"-webkit-text-stroke-width": describedOn(
			func(c *computed.Computed) *float32 { return &c.TextStroke.Width },
			(*ctx).resolveWidth,
			strokeWidths,
		).engine(),
		"-webkit-text-stroke-color": describedCurrentColor(
			computed.StrokeCurrent,
			func(c *computed.Computed) *color.Color { return &c.TextStroke.Color },
		).engine().painted(),
		computed.PropFill: describedInk(
			func(ink *computed.SvgInk) *computed.SvgPaint { return &ink.Fill },
			(*ctx).resolvePaint,
		).engine(),
		computed.PropStroke: describedInk(
			func(ink *computed.SvgInk) *computed.SvgPaint { return &ink.Stroke },
			(*ctx).resolvePaint,
		).engine(),
		computed.PropFillOpacity: describedInk(
			func(ink *computed.SvgInk) *float32 { return &ink.FillOpacity },
			(*ctx).resolveFraction,
		).engine(),
		computed.PropStrokeOpacity: describedInk(
			func(ink *computed.SvgInk) *float32 { return &ink.StrokeOpacity },
			(*ctx).resolveFraction,
		).engine(),
		computed.PropStrokeWidth: describedInk(
			func(ink *computed.SvgInk) *computed.Length { return &ink.StrokeWidth },
			(*ctx).resolvePositive,
		).engine(),
		computed.PropTextAnchor: describedInk(
			func(ink *computed.SvgInk) *computed.TextAnchor { return &ink.Anchor },
			asGiven[computed.TextAnchor],
		).engine(),
		computed.PropStrokeLinecap: describedInk(
			func(ink *computed.SvgInk) *computed.LineCap { return &ink.Cap },
			asGiven[computed.LineCap],
		).engine(),
		computed.PropStrokeLinejoin: describedInk(
			func(ink *computed.SvgInk) *computed.LineJoin { return &ink.Join },
			asGiven[computed.LineJoin],
		).engine(),
		computed.PropFillRule: describedInk(
			func(ink *computed.SvgInk) *computed.WindingRule { return &ink.FillRule },
			asGiven[computed.WindingRule],
		).engine(),
		computed.PropClipRule: describedInk(
			func(ink *computed.SvgInk) *computed.WindingRule { return &ink.ClipRule },
			asGiven[computed.WindingRule],
		).engine(),
		computed.PropPaintOrder: describedInk(
			func(ink *computed.SvgInk) *computed.PaintOrder { return &ink.PaintOrder },
			asGiven[computed.PaintOrder],
		).engine(),
		computed.PropStrokeMiterlimit: describedInk(
			func(ink *computed.SvgInk) *float32 { return &ink.MiterLimit },
			(*ctx).resolvePositiveNumber,
		).engine(),
		computed.PropStrokeDasharray: describedInk(
			func(ink *computed.SvgInk) *[]computed.Length { return &ink.Dashes },
			(*ctx).resolveDashes,
		).engine(),
		computed.PropStrokeDashoffset: describedInk(
			func(ink *computed.SvgInk) *computed.Length { return &ink.DashOffset },
			(*ctx).resolveLength,
		).engine(),
		"text-decoration-line": describedPlain(
			func(c *computed.Computed) *computed.DecorationLine { return &c.TextDecoration.Line },
			flips[computed.DecorationLine](),
		).engine(),
		"text-decoration-style": describedKeyword(func(c *computed.Computed) *computed.DecorationStyle {
			return &c.TextDecoration.Style
		}).engine(),
		"text-decoration-color": describedCurrentColor(
			computed.DecorationCurrent,
			func(c *computed.Computed) *color.Color { return &c.TextDecoration.Color },
		).engine(),
		computed.PropEmphasisColor: describedCurrentColor(
			computed.EmphasisCurrent,
			func(c *computed.Computed) *color.Color { return &c.EmphasisColor },
		).engine(),
		computed.PropEmphasisStyle: describedOn(
			func(c *computed.Computed) *string { return &c.EmphasisStyle },
			(*ctx).resolveEmphasis,
			flips[string](),
		).engine(),
		computed.PropEmphasisPosition: describedPlain(
			func(c *computed.Computed) *string { return &c.EmphasisPosition },
			flips[string](),
		).engine(),
		"text-decoration-thickness": describedOn(
			func(c *computed.Computed) *computed.Length { return &c.TextDecoration.Thickness },
			(*ctx).resolveThickness,
			anyLength,
		).engine(),
		"text-underline-offset": describedLength(
			func(c *computed.Computed) *computed.Length { return &c.UnderlineOffset },
			anyLength,
		).engine(),
		"text-underline-position": describedPlain(
			func(c *computed.Computed) *computed.UnderlinePosition { return &c.UnderlinePosition },
			flips[computed.UnderlinePosition](),
		).engine(),
		"image-orientation": describedKeyword(
			func(c *computed.Computed) *computed.ImageOrientation { return &c.ImageOrientation },
		).engine(),
		"image-rendering": describedKeyword(
			func(c *computed.Computed) *computed.ImageRendering { return &c.ImageRendering },
		).engine(),
		"accent-color": describedAutoColor(
			computed.AccentCurrent,
			func(c *computed.Computed) (*color.Color, *bool) { return &c.AccentColor, &c.AccentAuto },
		).engine(),
		"caret-color": describedAutoColor(
			computed.CaretCurrent,
			func(c *computed.Computed) (*color.Color, *bool) { return &c.CaretColor, &c.CaretAuto },
		).engine(),

		"-webkit-text-fill-color": describedTextFill().engine(),

		"object-position": describedOn(
			func(c *computed.Computed) *computed.BackgroundPosition { return &c.ObjectPosition },
			(*ctx).resolvePosition,
			positions,
		).engine(),
		"object-view-box": describedOn(
			func(c *computed.Computed) *computed.ObjectViewBox { return &c.OwnRare().ObjectViewBox },
			(*ctx).resolveViewBox,
			viewBoxes,
		).engine(),
		"object-fit": describedKeyword(
			func(c *computed.Computed) *computed.ObjectFit { return &c.ObjectFit },
		).engine(),
		"box-shadow": describedOn(
			func(c *computed.Computed) *[]computed.Shadow { return &c.Shadows },
			(*ctx).resolveShadows,
			shadows,
		).engine().painted(),
		computed.PropOutlineWidth: describedOn(
			func(c *computed.Computed) *float32 { return &c.OutlineWidth },
			(*ctx).resolveWidth,
			widths,
		).engine(),
		"outline-style": describedKeyword(
			func(c *computed.Computed) *computed.BorderStyle { return &c.OutlineStyle },
		).engine(),
		"outline-color": describedCurrentColor(
			computed.OutlineCurrent,
			func(c *computed.Computed) *color.Color { return &c.OutlineColor },
		).engine().painted(),
		"outline-offset": describedOn(
			func(c *computed.Computed) *float32 { return &c.OutlineOffset },
			(*ctx).resolvePixels,
			numbers(-math.MaxFloat32, math.MaxFloat32),
		).engine(),
		computed.PropOpacity: describedOn(
			func(c *computed.Computed) *float32 { return &c.Opacity },
			(*ctx).resolveFraction,
			numbers(0, 1),
		).engine().painted(),
		"transform": describedOn(
			func(c *computed.Computed) *[]computed.TransformOp { return &c.Transform },
			(*ctx).resolveTransforms,
			transforms,
		).engine().painted(),
		"filter": describedOn(
			func(c *computed.Computed) *[]computed.Filter { return &c.Filters },
			(*ctx).resolveFilters,
			filters,
		).engine().painted(),
		"backdrop-filter": describedOn(
			func(c *computed.Computed) *[]computed.Filter { return &c.BackdropFilters },
			(*ctx).resolveFilters,
			filters,
		).engine().painted(),
		"mix-blend-mode": describedKeyword(
			func(c *computed.Computed) *computed.BlendMode { return &c.BlendMode },
		).engine(),
		"isolation": describedKeyword(func(c *computed.Computed) *bool { return &c.Isolate }).engine(),
		"backface-visibility": describedKeyword(
			func(c *computed.Computed) *bool { return &c.BackfaceHidden },
		).engine(),
		"box-decoration-break": describedKeyword(
			func(c *computed.Computed) *bool { return &c.ClonesDecoration },
		).engine(),
		"transform-origin": describedOrigin().engine(),
		"perspective": describedLength(
			func(c *computed.Computed) *computed.Length { return &c.Perspective },
			sizeLength,
		).engine(),
		"perspective-origin": describedOn(
			func(c *computed.Computed) *computed.Size[computed.Length] { return &c.PerspectiveOrigin },
			(*ctx).resolvePerspectiveOrigin,
			pairs(anyLength),
		).engine(),
		"translate": describedOn(
			func(c *computed.Computed) *computed.Translation { return &c.Translate },
			(*ctx).resolveTranslation,
			translations,
		).engine().painted(),
		"rotate": describedOn(
			func(c *computed.Computed) *computed.Rotation { return &c.Rotate },
			(*ctx).resolveRotation,
			rotations,
		).engine().painted(),
		"scale": describedOn(
			func(c *computed.Computed) *computed.Scaling { return &c.Scale },
			(*ctx).resolveScaling,
			scalings,
		).engine().painted(),
		"appearance": describedKeyword(
			func(c *computed.Computed) *computed.Appearance { return &c.Appearance },
		).engine(),
		"resize": describedKeyword(func(c *computed.Computed) *computed.Resize { return &c.Resize }).engine(),

		"border-top-left-radius": describedOn(
			func(c *computed.Computed) *computed.Size[computed.Length] { return &c.Radius.TopLeft },
			(*ctx).resolveCorner,
			pairs(sizeLength),
		).engine(),
		"border-top-right-radius": describedOn(
			func(c *computed.Computed) *computed.Size[computed.Length] { return &c.Radius.TopRight },
			(*ctx).resolveCorner,
			pairs(sizeLength),
		).engine(),
		"border-bottom-right-radius": describedOn(
			func(c *computed.Computed) *computed.Size[computed.Length] { return &c.Radius.BottomRight },
			(*ctx).resolveCorner,
			pairs(sizeLength),
		).engine(),
		"border-bottom-left-radius": describedOn(
			func(c *computed.Computed) *computed.Size[computed.Length] { return &c.Radius.BottomLeft },
			(*ctx).resolveCorner,
			pairs(sizeLength),
		).engine(),
	}
	boxes := map[string]func(c *computed.Computed) *computed.Sides[computed.Length]{
		"margin-":  func(c *computed.Computed) *computed.Sides[computed.Length] { return &c.Margin },
		"padding-": func(c *computed.Computed) *computed.Sides[computed.Length] { return &c.Padding },
		"":         func(c *computed.Computed) *computed.Sides[computed.Length] { return &c.Inset },
	}
	how := map[string]interp[computed.Length]{"margin-": anyLength, "padding-": sizeLength, "": anyLength}
	for prefix, get := range boxes {
		maps.Copy(m, sideProps(prefix, "", how[prefix], get))
	}
	for i, side := range []string{"top", "right", "bottom", "left"} {
		maps.Copy(m, borderSideProps(i, side))
		m["border-"+side+"-color"] = describedCurrentColor(computed.BorderTopCurrent<<i,
			func(c *computed.Computed) *color.Color { return c.BorderColor.Side(i) }).engine().painted()
	}
	maps.Copy(m, borderImageProps())
	maps.Copy(m, contentProps())
	maps.Copy(m, anchorProps())
	maps.Copy(m, layerProps())
	m[computed.PropContain] = describedPlain(
		func(c *computed.Computed) *computed.Containment { return &c.Contain },
		flips[computed.Containment](),
	).engine()
	m[computed.PropClipMargin] = clipMarginProp()
	m[computed.PropContentVisibility] = contentVisibilityProp()
	maps.Copy(m, containIntrinsicProps())
	maps.Copy(m, snapProps())
	maps.Copy(m, textWrapProps())
	maps.Copy(m, timesProps())
	for name, get := range computed.RuleInsetLonghands {
		m[name] = ruleInsetField(get)
	}
	maps.Copy(m, cornerShapeProps())
	return m
}()

func sideProps(prefix, suffix string, how interp[computed.Length],
	get func(*computed.Computed) *computed.Sides[computed.Length]) map[string]engineProp {
	return map[string]engineProp{
		prefix + computed.WordTop + suffix: describedLength(
			func(c *computed.Computed) *computed.Length { return &get(c).Top },
			how,
		).engine(),
		prefix + computed.WordRight + suffix: describedLength(
			func(c *computed.Computed) *computed.Length { return &get(c).Right },
			how,
		).engine(),
		prefix + computed.WordBottom + suffix: describedLength(
			func(c *computed.Computed) *computed.Length { return &get(c).Bottom },
			how,
		).engine(),
		prefix + computed.WordLeft + suffix: describedLength(
			func(c *computed.Computed) *computed.Length { return &get(c).Left },
			how,
		).engine(),
	}
}
