package css

import (
	"maps"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/values"
)

// languageProps is the language's half of every longhand, by name: how its
// declarations read and its values are written. engineProps is the engine's.
//
//nolint:gochecknoglobals,goconst // the longhands' table
var languageProps = func() map[string]languageProp {
	m := map[string]languageProp{
		"display":                  reads(one(readDisplay)).prop(),
		computed.PropInitialLetter: plainly(initialLetterOf).prop(),
		"float":                    reads(one(readSide[values.FloatSide])).writtenAs(sideDeclared[values.FloatSide]).prop(),
		"direction":                keywords(directions).prop(),
		computed.PropWritingMode:   keywords(writingModes).prop(),
		"text-orientation": keywords(map[string]computed.TextOrientation{
			"mixed":          computed.OrientMixed,
			"upright":        computed.OrientUpright,
			"sideways":       computed.OrientSideways,
			"sideways-right": computed.OrientSideways,
		}).prop(),
		"text-combine-upright": keywords(map[string]bool{
			"none": false,
			"all":  true,
		}).prop(),
		"unicode-bidi":   keywords(unicodeBidis).prop(),
		"vertical-align": reads(one(readVerticalAlign)).writtenAs(verticalAlignDeclared).prop(),
		"clear":          reads(one(readSide[values.ClearSide])).writtenAs(sideDeclared[values.ClearSide]).prop(),
		"container-type": reads(readContainerType).prop(),
		propWillChange:   plainly(readWillChange).prop(),
		"container-name": plainly(func(v []Component) []string {
			if isWord(v[0], kwNone) {
				return nil
			}
			names := make([]string, len(v))
			for i, c := range v {
				names[i] = c.Text
			}
			return names
		}).prop(),
		"box-sizing": keywords(map[string]computed.BoxSizing{
			"border-box":  computed.BorderBox,
			"content-box": computed.ContentBox,
		}).prop(),
		"position": keywords(map[string]computed.Position{
			"static":   computed.Static,
			"relative": computed.Relative,
			"absolute": computed.Absolute,
			"fixed":    computed.FixedPosition,
			"sticky":   computed.Sticky,
		}).prop(),
		"width":                  lengthLanguage().prop(),
		"height":                 lengthLanguage().prop(),
		"min-width":              lengthLanguage().prop(),
		"min-height":             lengthLanguage().prop(),
		"max-width":              lengthLanguage().prop(),
		"max-height":             lengthLanguage().prop(),
		computed.PropAspectRatio: plainly(ratioOf).writtenAs(ratioDeclared).prop(),
		"overflow-x":             keywords(overflows).prop(),
		"overflow-y":             keywords(overflows).prop(),
		computed.PropZIndex:      reads(one(readZIndex)).prop(),
		"flex-direction": keywords(map[string]computed.FlexDirection{
			"row":            computed.Row,
			"row-reverse":    computed.RowReverse,
			"column":         computed.Column,
			"column-reverse": computed.ColumnReverse,
		}).prop(),
		computed.PropFlexWrap:          plainly(flexWrapOf).writtenAs(flexWrapDeclared).prop(),
		computed.PropFlexLineCount:     reads(one(readWhole)).prop(),
		"flex-grow":                    reads(one(readNumber)).prop(),
		"flex-shrink":                  reads(one(readNumber)).prop(),
		"flex-basis":                   lengthLanguage().prop(),
		"row-gap":                      lengthLanguage().writtenAs(gapDeclared).prop(),
		"column-gap":                   lengthLanguage().writtenAs(gapDeclared).prop(),
		computed.PropAlignItems:        reads(readSelfAlign).prop(),
		"align-self":                   reads(readSelfAlign).prop(),
		"align-content":                reads(readAlign).prop(),
		computed.PropJustifyContent:    reads(readJustifyContent).prop(),
		"justify-items":                reads(readSelfAlign).prop(),
		"justify-self":                 reads(readSelfAlign).prop(),
		computed.PropOrder:             reads(one(readWhole)).writtenAs(wholeDeclared).prop(),
		computed.PropColumnCount:       reads(one(readCount)).writtenAs(countDeclared).prop(),
		"column-width":                 lengthLanguage().prop(),
		"column-height":                lengthLanguage().prop(),
		"column-wrap":                  keywords(columnWraps).prop(),
		"column-fill":                  plainly(func(v []Component) bool { return isWord(v[0], "auto") }).prop(),
		"column-span":                  plainly(func(v []Component) bool { return isWord(v[0], kwAll) }).prop(),
		computed.PropColumnRuleWidth:   ruleListLanguage(readWidth, widthDeclared).prop(),
		"column-rule-style":            ruleStyleLanguage().prop(),
		computed.PropColumnRuleColor:   ruleListLanguage(readColourValue(false), colourDeclared).prop(),
		computed.PropRowRuleWidth:      ruleListLanguage(readWidth, widthDeclared).prop(),
		"row-rule-style":               ruleStyleLanguage().prop(),
		computed.PropRowRuleColor:      ruleListLanguage(readColourValue(false), colourDeclared).prop(),
		"column-rule-break":            keywords(ruleBreaks).prop(),
		"row-rule-break":               keywords(ruleBreaks).prop(),
		"column-rule-visibility-items": keywords(ruleItems).prop(),
		"row-rule-visibility-items":    keywords(ruleItems).prop(),
		"rule-overlap":                 plainly(func(v []Component) bool { return isWord(v[0], "column-over-row") }).prop(),
		"break-inside": plainly(func(v []Component) bool {
			return isWord(v[0], "avoid", "avoid-column")
		}).inWords(kwAuto, "avoid").prop(),
		"break-before":       keywords(breaks).prop(),
		"break-after":        keywords(breaks).prop(),
		"line-clamp":         reads(readLineClamp).writtenAs(lineClampDeclared).prop(),
		"-webkit-line-clamp": plainly(clampOf).prop(),
		"-webkit-box-orient": plainly(func(v []Component) bool {
			return isWord(v[0], "vertical", "block-axis")
		}).prop(),
		"-webkit-box-pack": keywords(map[string]computed.Align{
			"start":   computed.AlignFlexStart,
			"end":     computed.AlignFlexEnd,
			"center":  computed.AlignCenter,
			kwJustify: computed.AlignSpaceBetween,
		}).prop(),
		"-webkit-box-align": keywords(map[string]computed.Align{
			"start":    computed.AlignFlexStart,
			"end":      computed.AlignFlexEnd,
			"center":   computed.AlignCenter,
			"baseline": computed.AlignBaseline,
			"stretch":  computed.AlignStretch,
		}).prop(),
		"-webkit-box-direction":     plainly(func(v []Component) bool { return isWord(v[0], "reverse") }).prop(),
		"-webkit-box-flex":          reads(one(readNumber)).prop(),
		"-webkit-box-ordinal-group": plainly(func(v []Component) int { return int(v[0].Num) }).prop(),
		computed.PropOrphans:        reads(one(readWhole)).prop(),
		computed.PropWidows:         reads(one(readWhole)).prop(),
		"grid-template-columns":     reads(readTemplate).writtenAs(templateDeclared).prop(),
		"grid-template-rows":        reads(readTemplate).writtenAs(templateDeclared).prop(),
		"grid-template-areas":       plainly(templateAreas).prop(),
		"grid-auto-columns":         reads(readAutoTracks).prop(),
		"grid-auto-rows":            reads(readAutoTracks).prop(),
		"grid-lanes-direction":      plainly(lanesDirectionOf).prop(),
		"grid-lanes-pack":           plainly(func(v []Component) bool { return isWord(v[0], "dense") }).prop(),
		"fit-tolerance":             reads(one(readTolerance)).prop(),
		"grid-auto-flow": plainly(func(v []Component) computed.GridFlow {
			column, dense := false, false
			for _, c := range v {
				column = column || isWord(c, "column")
				dense = dense || isWord(c, "dense")
			}
			switch {
			case column && dense:
				return computed.FlowColumnDense
			case column:
				return computed.FlowColumn
			case dense:
				return computed.FlowRowDense
			}
			return computed.FlowRow
		}).prop(),
		"grid-column-start":         reads(readGridLine).prop(),
		"grid-column-end":           reads(readGridLine).prop(),
		"grid-row-start":            reads(readGridLine).prop(),
		"grid-row-end":              reads(readGridLine).prop(),
		"font-family":               plainly(familiesOf).writtenAs(familiesDeclared).prop(),
		"font-size":                 reads(one(readFontSize)).prop(),
		"font-weight":               reads(one(readWeight)).prop(),
		computed.PropFontStyle:      reads(readFontStyle).writtenAs(fontStyleDeclared).prop(),
		computed.PropFontPalette:    plainly(paletteOf).prop(),
		"font-stretch":              reads(one(readStretch)).prop(),
		computed.PropSynthWeight:    synthesisLanguage(computed.PropSynthWeight).prop(),
		computed.PropSynthStyle:     synthesisLanguage(computed.PropSynthStyle).prop(),
		computed.PropSynthSmallCaps: synthesisLanguage(computed.PropSynthSmallCaps).prop(),
		computed.PropSynthPosition:  synthesisLanguage(computed.PropSynthPosition).prop(),
		computed.PropFontVariations: plainly(func(v []Component) []computed.FontVariation {
			out, _ := fontVariations(v)
			return out
		}).prop(),
		"line-height":           reads(one(readLineHeight)).prop(),
		computed.PropCaps:       keywords(capsWords).prop(),
		computed.PropEmoji:      keywords(emojiWords).prop(),
		computed.PropLigatures:  variantLanguage(computed.PropLigatures).prop(),
		computed.PropNumeric:    variantLanguage(computed.PropNumeric).prop(),
		computed.PropEastAsian:  variantLanguage(computed.PropEastAsian).prop(),
		computed.PropAlternates: variantLanguage(computed.PropAlternates).prop(),
		computed.PropPosition:   variantLanguage(computed.PropPosition).prop(),
		computed.PropFeatures:   plainly(featureSettings).prop(),
		computed.PropOpticalSizing: keywords(map[string]bool{
			kwAuto: false,
			kwNone: true,
		}).prop(),
		computed.PropKerning:        keywords(kerningWords).prop(),
		computed.PropFontSizeAdjust: reads(readSizeAdjust).prop(),
		computed.PropHyphenateChars: reads(readHyphenChars).prop(),
		computed.PropHyphenateLines: reads(one(readLines)).prop(),
		"letter-spacing":            reads(one(readLength)).writtenAs(spacingDeclared).prop(),
		"word-spacing":              reads(one(readLength)).writtenAs(spacingDeclared).prop(),
		"color":                     colourLanguage(false).prop(),
		computed.PropColorScheme:    plainly(colorScheme).prop(),
		"-webkit-font-smoothing": reads(one(readFontSmoothing)).inWords(
			kwAuto,
			kwNone,
			"antialiased",
			"subpixel-antialiased",
		).prop(),
		"text-rendering": keywords(map[string]computed.TextRendering{
			"auto":               computed.TextRenderingAuto,
			"optimizespeed":      computed.OptimizeSpeed,
			"optimizelegibility": computed.OptimizeLegibility,
			"geometricprecision": computed.GeometricPrecision,
		}).prop(),
		computed.PropTextTransform:     plainly(textTransformOf).prop(),
		computed.PropTextAlignLast:     plainly(lowerKeyword).prop(),
		computed.PropTextJustify:       plainly(justifyOf).prop(),
		computed.PropInteractivity:     plainly(lowerKeyword).prop(),
		computed.PropOverlay:           reads(one(readWord)).prop(),
		computed.PropAlignmentBaseline: plainly(lowerKeyword).prop(),
		computed.PropDominantBaseline:  plainly(lowerKeyword).prop(),
		computed.PropBaselineSource:    plainly(lowerKeyword).prop(),
		computed.PropBaselineShift:     reads(one(readBaselineShift)).prop(),
		computed.PropWhiteSpaceTrim:    plainly(whiteSpaceTrimOf).writtenAs(trimText).prop(),
		"text-align": keywords(map[string]computed.TextAlign{
			"start":          computed.Start,
			"end":            computed.End,
			"left":           computed.Left,
			"right":          computed.Right,
			"center":         computed.Center,
			"justify":        computed.Justify,
			"-webkit-left":   computed.BlockLeft,
			"-webkit-right":  computed.BlockRight,
			"-webkit-center": computed.BlockCenter,
		}).prop(),
		"text-indent": reads(readIndent).writtenAs(indentDeclared).prop(),
		"caption-side": keywords(map[string]computed.CaptionSide{
			"top":    computed.CaptionTop,
			"bottom": computed.CaptionBottom,
		}).prop(),
		"empty-cells":     plainly(func(v []Component) bool { return isWord(v[0], "hide") }).prop(),
		"border-collapse": plainly(alwaysWord("collapse")).inWords("collapse", "separate").prop(),
		"table-layout": keywords(map[string]computed.TableLayout{
			"auto":  computed.TableAuto,
			"fixed": computed.TableFixed,
		}).prop(),
		"border-spacing": reads(readBorderSpacing).prop(),
		"overflow-wrap":  reads(one(readOverflowWrap)).inWords(kwNormal, "break-word", "anywhere").prop(),
		"text-decoration-skip-ink": keywords(map[string]computed.SkipInk{
			"auto": computed.SkipInkAuto,
			"all":  computed.SkipInkAll,
			"none": computed.SkipInkNone,
		}).prop(),
		"tab-size": reads(one(readTabSize)).prop(),
		"word-break": keywords(map[string]computed.WordBreak{
			"normal":     computed.WordBreakNormal,
			"break-all":  computed.BreakAll,
			"keep-all":   computed.KeepAll,
			"break-word": computed.WordBreakBreakWord,
		}).prop(),
		"line-break": keywords(map[string]computed.LineBreak{
			"auto":     computed.LineBreakAuto,
			"loose":    computed.LineBreakLoose,
			"normal":   computed.LineBreakNormal,
			"strict":   computed.LineBreakStrict,
			"anywhere": computed.LineBreakAnywhere,
		}).prop(),
		"scrollbar-width":  reads(one(readScrollbarWidth)).inWords(kwAuto, kwThin, kwNone).prop(),
		"scrollbar-gutter": reads(readScrollbarGutter).prop(),
		"scrollbar-color":  reads(readScrollbarColour).writtenAs(scrollbarColourDeclared).prop(),
		"text-overflow": plainly(func(v []Component) bool {
			return isWord(v[0], "ellipsis")
		}).inWords("clip", "ellipsis").prop(),
		"list-style-image": reads(readSourceAsWritten).prop(),
		"list-style-position": plainly(func(v []Component) bool {
			return isWord(v[0], "inside")
		}).inWords("outside", "inside").prop(),
		computed.PropListStyleType: reads(one(readListStyleType)).writtenAs(listStyleTypeDeclared).prop(),
		"visibility":               reads(one(readVisibility)).prop(),
		"pointer-events": plainly(func(v []Component) bool {
			return isWord(v[0], kwNone)
		}).inWords(kwAuto, kwNone).prop(),
		"app-region": keywords(map[string]computed.AppRegion{
			"drag":    computed.AppRegionDrag,
			"no-drag": computed.AppRegionNoDrag,
			"none":    computed.AppRegionNoDrag,
		}).prop(),
		"user-select": plainly(func(v []Component) computed.UserSelect {
			switch strings.ToLower(v[0].Text) {
			case "text":
				return computed.SelectText
			case "none":
				return computed.SelectNone
			case kwAll:
				return computed.SelectAll
			}
			// auto set on an element is text in Chrome, whatever its parent
			return computed.SelectText
		}).inWords("text", kwNone, kwAll).prop(),
		"cursor": plainly(func(v []Component) computed.Cursor {
			// the keyword ends the list; its images ui does not draw
			keyword := v[len(v)-1]
			if isWord(keyword, "auto") {
				return ""
			}
			return computed.Cursor(strings.ToLower(keyword.Text))
		}).inWords(cursorWords...).prop(),
		"background-color":            colourLanguage(false).prop(),
		"background-image":            layersOf(readImage).language().prop(),
		"mask-image":                  layersOf(readImage).language().prop(),
		"clip-path":                   reads(readClipPath).writtenAs(clipShapeDeclared).prop(),
		"border-shape":                reads(readBorderShapeValue).prop(),
		"shape-outside":               reads(readShapeOutsideValue).prop(),
		"shape-margin":                lengthLanguage().prop(),
		"offset-path":                 reads(readOffsetPathValue).prop(),
		"offset-distance":             lengthLanguage().prop(),
		"offset-position":             reads(readOffsetPlace).prop(),
		"offset-anchor":               reads(readOffsetPlace).prop(),
		"offset-rotate":               reads(readOffsetRotateValue).prop(),
		"shape-image-threshold":       reads(one(readNumber)).prop(),
		"clip":                        reads(readClipRectValue).prop(),
		"text-shadow":                 reads(readShadows).prop(),
		"-webkit-text-stroke-width":   reads(one(readWidth)).prop(),
		"-webkit-text-stroke-color":   colourLanguage(false).prop(),
		computed.PropFill:             reads(readPaint).prop(),
		computed.PropStroke:           reads(readPaint).prop(),
		computed.PropFillOpacity:      reads(one(readNumber)).prop(),
		computed.PropStrokeOpacity:    reads(one(readNumber)).prop(),
		computed.PropStrokeWidth:      reads(one(readStrokeWidth)).prop(),
		computed.PropTextAnchor:       keywords(textAnchors).prop(),
		computed.PropStrokeLinecap:    keywords(lineCaps).prop(),
		computed.PropStrokeLinejoin:   keywords(lineJoins).prop(),
		computed.PropStrokeMiterlimit: reads(one(readNumber)).prop(),
		computed.PropStrokeDasharray:  reads(readDashes).prop(),
		computed.PropStrokeDashoffset: reads(one(readStrokeWidth)).prop(),
		computed.PropFillRule:         keywords(windingRules).prop(),
		computed.PropClipRule:         keywords(windingRules).prop(),
		computed.PropPaintOrder:       reads(readPaintOrder).prop(),
		"text-decoration-line":        plainly(decorationLine).writtenAs(decorationLineDeclared).prop(),
		"text-decoration-style":       keywords(decorationStyles).prop(),
		"text-decoration-color":       colourLanguage(false).prop(),
		computed.PropEmphasisColor:    colourLanguage(false).prop(),
		computed.PropEmphasisStyle:    reads(readEmphasis).writtenAs(emphasisDeclared).prop(),
		computed.PropEmphasisPosition: plainly(emphasisPositionOf).prop(),
		"text-decoration-thickness":   reads(one(readThickness)).prop(),
		"text-underline-offset":       lengthLanguage().prop(),
		"text-underline-position":     plainly(underlinePosition).prop(),
		"image-orientation": keywords(map[string]computed.ImageOrientation{
			"from-image": computed.OrientFromImage,
			"none":       computed.OrientNone,
		}).prop(),
		"image-rendering": keywords(map[string]computed.ImageRendering{
			"auto":      computed.RenderAuto,
			"pixelated": computed.RenderPixelated,
		}).prop(),
		"accent-color":            colourLanguage(true).prop(),
		"caret-color":             colourLanguage(true).prop(),
		"-webkit-text-fill-color": reads(one(readColourValue(false))).prop(),
		propObjectPosition:        reads(readPosition).prop(),
		"object-view-box":         reads(readViewBoxValue).prop(),
		"object-fit": keywords(map[string]computed.ObjectFit{
			kwFill:       computed.FitFill,
			"contain":    computed.FitContain,
			"cover":      computed.FitCover,
			"none":       computed.FitNone,
			"scale-down": computed.FitScaleDown,
		}).prop(),
		"box-shadow":              reads(readShadows).prop(),
		computed.PropOutlineWidth: reads(one(readWidth)).prop(),
		"outline-style":           keywords(outlineStyles).prop(),
		"outline-color":           colourLanguage(false).prop(),
		"outline-offset":          reads(one(readLength)).prop(),
		computed.PropOpacity:      reads(one(readNumber)).prop(),
		"transform":               reads(readTransforms).writtenAs(transformsDeclared).prop(),
		"filter":                  reads(readFilters).writtenAs(filtersDeclared).prop(),
		"backdrop-filter":         reads(readFilters).writtenAs(filtersDeclared).prop(),
		"mix-blend-mode":          keywords(blendModes).prop(),
		"isolation": keywords(map[string]bool{
			"auto":    false,
			"isolate": true,
		}).prop(),
		"backface-visibility": keywords(map[string]bool{
			"visible": false,
			"hidden":  true,
		}).prop(),
		"box-decoration-break": keywords(map[string]bool{
			"slice": false,
			"clone": true,
		}).prop(),
		"transform-origin":           reads(readOrigin).writtenAs(originDeclared).prop(),
		"perspective":                lengthLanguage().prop(),
		"perspective-origin":         reads(readPosition).prop(),
		"translate":                  reads(readTranslation).writtenAs(translationDeclared).prop(),
		"rotate":                     reads(readRotation).writtenAs(rotationDeclared).prop(),
		"scale":                      reads(readScaling).writtenAs(scalingDeclared).prop(),
		"appearance":                 keywords(appearances).prop(),
		"resize":                     keywords(resizes).writtenAs(resizeDeclared).prop(),
		"border-top-left-radius":     reads(readCorner).prop(),
		"border-top-right-radius":    reads(readCorner).prop(),
		"border-bottom-right-radius": reads(readCorner).prop(),
		"border-bottom-left-radius":  reads(readCorner).prop(),
	}
	m[computed.PropContain] = plainly(containedBy).prop()
	m[computed.PropClipMargin] = reads(readClipMargin).prop()
	m[computed.PropContentVisibility] = keywords(contentVisibilities).prop()

	for _, prefix := range []string{"margin-", "padding-", "", "scroll-padding-", "scroll-margin-"} {
		maps.Copy(m, sideLanguages(prefix))
	}
	for _, side := range []string{kwTop, kwRight, kwBottom, kwLeft} {
		m["border-"+side+"-width"] = reads(one(readWidth)).prop()
		m["border-"+side+"-style"] = reads(one(readBorderStyle)).prop()
		m["border-"+side+"-color"] = colourLanguage(false).prop()
	}
	for name := range computed.RuleInsetLonghands {
		m[name] = reads(one(readRuleInset)).prop()
	}
	for name := range computed.CornerShapeLonghands {
		m[name] = reads(one(readCornerShape)).prop()
	}

	maps.Copy(m, borderImageLanguages())
	maps.Copy(m, contentLanguages())
	maps.Copy(m, anchorLanguages())
	maps.Copy(m, layerLanguages())
	maps.Copy(m, containIntrinsicLanguages())
	maps.Copy(m, snapLanguages())
	maps.Copy(m, textWrapLanguages())
	maps.Copy(m, timesLanguages())

	return m
}()

// sideLanguages are the four lengths of a box's sides, named after prefix.
func sideLanguages(prefix string) map[string]languageProp {
	m := make(map[string]languageProp, 4)
	for _, side := range []string{kwTop, kwRight, kwBottom, kwLeft} {
		m[prefix+side] = lengthLanguage().prop()
	}

	return m
}

// borderImageLanguages are the longhands of a border image's, a mask border's and
// -webkit-mask-box-image's longhands.
func borderImageLanguages() map[string]languageProp {
	return map[string]languageProp{
		computed.PropBorderImageSource: reads(readSourceImage).prop(),
		computed.PropBorderImageSlice:  reads(readImageSlice).writtenAs(imageSliceDeclared).prop(),
		computed.PropBorderImageWidth:  reads(readImageWidths).writtenAs(imageWidthsDeclared).prop(),
		computed.PropBorderImageRepeat: plainly(imageRepeatsOf).writtenAs(imageRepeatText).prop(),
		computed.PropMaskBoxSource:     reads(readSourceAsWritten).prop(),
		computed.PropMaskBoxSlice:      reads(readImageSlice).prop(),
		computed.PropMaskBoxWidth:      reads(readImageWidths).prop(),
		computed.PropMaskBoxOutset:     reads(readImageWidths).prop(),
		computed.PropMaskBoxRepeat:     plainly(imageRepeatsOf).prop(),
		computed.PropMaskBorderSource:  reads(readSourceAsWritten).prop(),
		computed.PropMaskBorderSlice:   reads(readImageSlice).prop(),
		computed.PropMaskBorderWidth:   reads(readImageWidths).prop(),
		computed.PropMaskBorderOutset:  reads(readImageWidths).prop(),
		computed.PropMaskBorderRepeat:  plainly(imageRepeatsOf).prop(),
		computed.PropMaskBorderMode: keywords(map[string]bool{
			kwAlpha:     false,
			kwLuminance: true,
		}).prop(),
		computed.PropBorderImageOutset: reads(readImageWidths).prop(),
	}
}

// contentLanguages are the longhands of content, the counters and quotes.
func contentLanguages() map[string]languageProp {
	return map[string]languageProp{
		"content":           reads(readContent).writtenAs(contentDeclared).prop(),
		"counter-reset":     reads(readCounters(0)).writtenAs(countersDeclared).prop(),
		"counter-increment": reads(readCounters(1)).writtenAs(countersDeclared).prop(),
		"counter-set":       reads(readCounters(0)).writtenAs(countersDeclared).prop(),
		"quotes":            reads(readQuotes).writtenAs(quotesDeclared).prop(),
	}
}

// anchorLanguages are the longhands of the anchor longhands.
//
//nolint:goconst // the longhands' table
func anchorLanguages() map[string]languageProp {
	return map[string]languageProp{
		"anchor-name":             reads(readAnchorNames).prop(),
		"anchor-scope":            reads(readAnchorScope).prop(),
		"position-anchor":         reads(one(readPositionAnchor)).prop(),
		computed.PropPositionArea: reads(readPositionArea).writtenAs(areaDeclared).prop(),
		"position-try-fallbacks":  reads(readTryFallbacks).prop(),
		"position-try-order":      reads(one(readTryOrder)).prop(),
		"position-visibility":     reads(readPositionVisibility).prop(),
	}
}

// layerLanguages are the longhands of a background's and a mask's layers, but for
// their images.
func layerLanguages() map[string]languageProp {
	return map[string]languageProp{
		computed.PropBackgroundSize:       layersOf(readLayerSize).language().prop(),
		computed.PropBackgroundRepeat:     layersOf(readTiling).language().prop(),
		computed.PropBackgroundAttachment: layersOfWords(layerAttachments).language().prop(),
		computed.PropBackgroundOrigin:     layersOfWords(layerOrigins).language().prop(),
		computed.PropBackgroundClip:       layersOfWords(layerClips).language().prop(),
		computed.PropBackgroundBlend:      layersOfWords(blendModes).language().prop(),
		computed.PropBackgroundPositionX: layersOf(readAxisPosition).
			writtenAs(axisPositionsDeclared(kwLeft, kwRight)).language().prop(),
		computed.PropBackgroundPositionY: layersOf(readAxisPosition).
			writtenAs(axisPositionsDeclared(kwTop, kwBottom)).language().prop(),
		computed.PropMaskSize:      layersOf(readLayerSize).language().prop(),
		computed.PropMaskRepeat:    layersOf(readTiling).language().prop(),
		computed.PropMaskOrigin:    layersOf(readWordOf(maskBoxes)).language().prop(),
		computed.PropMaskClip:      layersOf(readWordOf(maskBoxes)).language().prop(),
		computed.PropMaskMode:      layersOf(readWordOf(maskModes)).language().prop(),
		computed.PropMaskComposite: layersOf(readWordOf(maskComposites)).language().prop(),
		computed.PropMaskPositionX: layersOf(readAxisPosition).
			writtenAs(axisPositionsDeclared(kwLeft, kwRight)).language().prop(),
		computed.PropMaskPositionY: layersOf(readAxisPosition).
			writtenAs(axisPositionsDeclared(kwTop, kwBottom)).language().prop(),
	}
}

// containIntrinsicLanguages are the longhands of contain-intrinsic-size.
func containIntrinsicLanguages() map[string]languageProp {
	return map[string]languageProp{
		computed.PropContainIntrinsicWidth:  reads(readIntrinsicSize).prop(),
		computed.PropContainIntrinsicHeight: reads(readIntrinsicSize).prop(),
	}
}

// snapLanguages are the longhands of scroll-snap, scroll-behavior and
// overscroll-behavior.
func snapLanguages() map[string]languageProp {
	return map[string]languageProp{
		computed.PropSnapType:       reads(readSnapType).prop(),
		computed.PropSnapAlign:      reads(readSnapAlign).prop(),
		computed.PropSnapStop:       plainly(alwaysWord(kwAlways)).prop(),
		computed.PropScrollBehavior: plainly(alwaysWord("smooth")).prop(),
		computed.PropOverscrollX:    keywords(overscrolls).prop(),
		computed.PropOverscrollY:    keywords(overscrolls).prop(),
	}
}

// textWrapLanguages are the longhands of white-space, text-wrap, text-box and the text
// longhands beside them.
func textWrapLanguages() map[string]languageProp {
	return map[string]languageProp{
		computed.PropCollapse: reads(one(readCollapse)).inWords(
			"collapse",
			"preserve",
			"preserve-breaks",
			"break-spaces",
		).prop(),
		computed.PropTextWrapMode: reads(one(readWrapMode)).inWords("wrap", "nowrap").prop(),
		propTextWrapStyle: keywords(map[string]computed.WrapStyle{
			"auto":    computed.WrapAuto,
			"balance": computed.WrapBalance,
			"pretty":  computed.WrapPretty,
			"stable":  computed.WrapStable,
		}).prop(),
		"hyphens": keywords(map[string]computed.Hyphens{
			"manual": computed.HyphensManual,
			"none":   computed.HyphensNone,
			"auto":   computed.HyphensAuto,
		}).prop(),
		computed.PropRubyAlign: keywords(map[string]computed.RubyAlign{
			"space-around":  computed.RubySpaceAround,
			"space-between": computed.RubySpaceBetween,
			kwCenter:        computed.RubyCenter,
			kwStart:         computed.RubyStart,
		}).prop(),
		computed.PropRubyPosition: keywords(map[string]computed.RubyPosition{
			"over":  computed.RubyOver,
			"under": computed.RubyUnder,
		}).prop(),
		"hyphenate-character": reads(one(readHyphenateCharacter)).prop(),
		computed.PropBoxTrim: keywords(map[string]computed.TextBoxTrim{
			"none":       computed.TrimNone,
			"trim-start": computed.TrimStart,
			"trim-end":   computed.TrimEnd,
			"trim-both":  computed.TrimBoth,
		}).prop(),
		"margin-trim":        plainly(readMarginTrim).writtenAs(marginTrimDeclared).prop(),
		computed.PropBoxEdge: plainly(readTextBoxEdge).writtenAs(boxEdgeDeclared).prop(),
		"text-spacing-trim": keywords(map[string]computed.SpacingTrim{
			"normal":      computed.SpacingTrimNormal,
			"space-all":   computed.SpaceAll,
			"space-first": computed.SpaceFirst,
			"trim-start":  computed.TrimStartSpacing,
		}).prop(),
		"text-autospace": keywords(map[string]bool{
			"normal":       true,
			"no-autospace": false,
		}).prop(),
		"interpolate-size": keywords(map[string]bool{
			"numeric-only":   false,
			"allow-keywords": true,
		}).prop(),
	}
}

// timesLanguages are the longhands of transition and animation.
func timesLanguages() map[string]languageProp {
	return map[string]languageProp{
		computed.PropTransitionProperty:   entriesOf(readTransitionTarget).writtenAs(namesDeclared).prop(),
		computed.PropTransitionDuration:   entriesOf(readTime).writtenAs(timesDeclared).prop(),
		computed.PropTransitionTiming:     entriesOf(readEasing).prop(),
		computed.PropTransitionDelay:      entriesOf(readTime).writtenAs(timesDeclared).prop(),
		computed.PropTransitionBehavior:   entriesOf(readDiscrete).writtenAs(behavioursDeclared).prop(),
		computed.PropAnimationName:        entriesOf(readAnimationName).writtenAs(animationNamesDeclared).prop(),
		computed.PropAnimationDuration:    entriesOf(readTime).writtenAs(timesDeclared).prop(),
		computed.PropAnimationTiming:      entriesOf(readEasing).writtenAs(easingsDeclared).prop(),
		computed.PropAnimationDelay:       entriesOf(readTime).writtenAs(timesDeclared).prop(),
		computed.PropAnimationCount:       entriesOf(readIterations).writtenAs(iterationsDeclared).prop(),
		computed.PropAnimationDir:         entriesOf(readPlayDirection).writtenAs(directionsDeclared).prop(),
		computed.PropAnimationFill:        entriesOf(readFill).writtenAs(fillsDeclared).prop(),
		computed.PropAnimationPlay:        entriesOf(readPaused).writtenAs(playStatesDeclared).prop(),
		computed.PropAnimationComposition: entriesOf(readComposite).writtenAs(compositesDeclared).prop(),
	}
}

// synthesisLanguage is the language of the font-synthesis-* longhand name,
// written as the first of its words.
func synthesisLanguage(name string) language[computed.FontSynthesis] {
	return reads(one(readSynthesis(name))).inWords(kwAuto, kwNone, kwObliqueOnly)
}

// ruleStyleLanguage is the language of a gap rule's style: the first of the
// list, the one a rule is drawn with.
func ruleStyleLanguage() language[computed.BorderStyle] {
	styles := keywords(borderStyles)
	readFirst := func(v []Component) (computed.BorderStyle, bool) {
		if len(v) == 0 {
			return computed.BorderNone, false
		}

		return styles.read([]Component{firstRuleValue(v)})
	}

	write := func(s computed.BorderStyle) string {
		if s == computed.BorderNone {
			return kwNone
		}

		return styles.write(s)
	}

	return reads(readFirst).writtenAs(write).movingAs(styles.moving)
}

// ruleListLanguage is the language of a gap rule list, each value read by each and
// written by write. Only a list of one value has a text of its own: the others are
// written from their tokens.
func ruleListLanguage[S any](
	each func(c Component) (S, bool),
	write func(value S) string,
) language[values.RuleList[S]] {
	readList := func(v []Component) (values.RuleList[S], bool) {
		return readRuleList(v, each)
	}
	writeList := func(list values.RuleList[S]) string {
		if len(list.Entries) != 1 || list.Entries[0].Repeat {
			return ""
		}

		return write(list.First)
	}

	return reads(readList).writtenAs(writeList)
}

// longhandLanguages are the language's halves of longhands, in their order.
//
//nolint:gochecknoglobals // derived from the properties
var longhandLanguages = func() []languageProp {
	out := make([]languageProp, len(properties.Order))
	for i, name := range properties.Order {
		out[i] = languageProps[name]
	}

	return out
}()
