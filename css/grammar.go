package css

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
)

// items drops whitespace between components; commas and '/' stay. A
// value without whitespace comes back as is, so callers never write to
// what it returns.
func items(cs []Component) []Component {
	if !slices.ContainsFunc(cs, func(c Component) bool { return c.Kind == Whitespace }) {
		return cs
	}
	out := make([]Component, 0, len(cs))
	for _, c := range cs {
		if c.Kind != Whitespace {
			out = append(out, c)
		}
	}
	return out
}

func isWord(c Component, words ...string) bool {
	if c.Kind != Ident {
		return false
	}
	for _, w := range words {
		if strings.EqualFold(c.Text, w) {
			return true
		}
	}
	return false
}

func isSlash(c Component) bool { return c.Kind == Delim && c.Text == "/" }

// globalKeyword returns inherit, initial or unset when v is one alone;
// revert and revert-layer, which the cascade rolls back where they win
// (settledKeyword), are unset wherever they are left, as in a keyframe.
func globalKeyword(v []Component) string {
	v = items(v)
	if len(v) != 1 {
		return ""
	}
	switch {
	case isWord(v[0], "inherit", "initial", kwUnset):
		return strings.ToLower(v[0].Text)
	case isWord(v[0], kwRevert, kwRevertLayer):
		return kwUnset
	}
	return ""
}

// settledKeyword is globalKeyword for a value an element settled, which revert and
// revert-layer still roll back.
func settledKeyword(v []Component) rules.Keyword {
	keyword := globalKeyword(v)
	if keyword == "" {
		return rules.NoKeyword
	}

	return rules.KeywordNamed(strings.ToLower(items(v)[0].Text))
}

// hasVar reports whether cs has a function the cascade replaces on each
// element (substitutes), so its value is checked only then.
func hasVar(cs []Component) bool {
	for _, c := range cs {
		if substitutes(c) || hasVar(c.Args) {
			return true
		}
	}
	return false
}

// term checks one component of a value.
type term func(Component) error

func words(ws ...string) term {
	return func(c Component) error {
		if isWord(c, ws...) {
			return nil
		}
		return fmt.Errorf("expected %s, found %q", strings.Join(ws, ", "), c.String())
	}
}

func either(ts ...term) term {
	return func(c Component) error {
		var first error
		for _, t := range ts {
			err := t(c)
			if err == nil {
				return nil
			}
			if first == nil {
				first = err
			}
		}
		return first
	}
}

const (
	nonNegative = 1 << iota
	allowPercent
	allowNumber
	allowFlex
	noLength
	allowAnchor
	allowAnchorSize
)

// dimTerm accepts a length (0 included) unless flags say noLength, and
// what flags allow.
func dimTerm(flags int) term {
	return func(c Component) error {
		d, err := parseDim(c)
		if err != nil {
			return err
		}
		switch {
		case d.IsAngle():
			return fmt.Errorf("expected a length, found %q", c.String())
		case d.Type() == typeLength && flags&noLength != 0:
			return fmt.Errorf("expected a number, found %q", c.String())
		case d.Type() == typeNumber && flags&allowNumber == 0 && !(c.Kind == Number && c.Num == 0):
			return fmt.Errorf("%q needs a unit", c.String())
		case d.IsFlex() && flags&allowFlex == 0:
			return fmt.Errorf("fr is only for grid tracks")
		case d.HasPercent() && flags&allowPercent == 0:
			return fmt.Errorf("a percentage is not allowed here")
		case anchored(d, flags):
			return fmt.Errorf("%q: anchor() goes only in insets, anchor-size() in insets, sizes and margins",
				c.String())
		case flags&nonNegative != 0 && c.Kind != Function && c.Num < 0:
			return fmt.Errorf("%q can't be negative", c.String())
		}
		return nil
	}
}

//nolint:gochecknoglobals,goconst // grammar terms, built once
var (
	length        = dimTerm(0)
	lengthPercent = dimTerm(allowPercent)
	sizeLP        = dimTerm(allowPercent | nonNegative)
	insetLP       = dimTerm(allowPercent | allowAnchor | allowAnchorSize)
	marginLP      = dimTerm(allowPercent | allowAnchorSize)
	anchorSizeLP  = dimTerm(allowPercent | nonNegative | allowAnchorSize)
	number        = dimTerm(allowNumber | nonNegative | noLength)
	boxSizes      = words("min-content", "max-content", "fit-content", "stretch")
	colorTerm     = term(func(c Component) error {
		if isWord(c, "currentcolor") {
			return nil
		}
		_, err := parseColor(c)
		return err
	})
	urlTerm = term(func(c Component) error {
		if c.Kind == URL {
			return nil
		}
		if c.Kind == Function && strings.EqualFold(c.Text, "url") {
			return checkURLModifiers(c)
		}
		return fmt.Errorf("expected url(), found %q", c.String())
	})
	integer = term(func(c Component) error {
		if c.Kind == Number && c.Int {
			return nil
		}
		return fmt.Errorf("expected an integer, found %q", c.String())
	})
	// wholeNumber is an integer, or a math function of numbers, which
	// computes rounded to the nearest one.
	wholeNumber = term(func(c Component) error {
		if c.Kind == Function {
			if d, err := parseDim(c); err == nil && d.IsNumber() {
				return nil
			}
		}
		return integer(c)
	})
	positiveInteger = term(func(c Component) error {
		if c.Kind == Number && c.Int && c.Num >= 1 {
			return nil
		}
		return fmt.Errorf("expected an integer of 1 or more, found %q", c.String())
	})
	// positiveWhole is an integer of 1 or more, or a math function of
	// numbers, which computes rounded to the nearest integer, 1 at least.
	positiveWhole = term(func(c Component) error {
		if c.Kind == Function {
			return wholeNumber(c)
		}
		return positiveInteger(c)
	})
	// breakWords are break-before's and break-after's: only avoid, avoid-column and column
	// act, between columns.
	breakWords  = []string{"auto", "avoid", "avoid-column", "avoid-page", "column", "page", "left", "right", "always"}
	borderWidth = either(dimTerm(nonNegative), words(kwThin, kwMedium, kwThick))
	borderStyle = words("none", "hidden", "solid", "dashed", "dotted", "inset", "outset", "groove", "ridge",
		"double")
	// outlineStyle has auto and not hidden, which is no style of an outline.
	outlineStyle = words("auto", "none", "solid", "dashed", "dotted", "inset", "outset", "groove", "ridge",
		"double")
	// textAlign has Chrome's -webkit- values, which place blocks as well as lines.
	blendMode = words("normal", "multiply", "screen", "overlay", "darken", "lighten", "color-dodge", "color-burn",
		"hard-light", "soft-light", "difference", "exclusion", "hue", "saturation", "color", "luminosity")
	textAlign = words("start", "end", "left", "right", "center", "justify", "-webkit-left", "-webkit-right",
		"-webkit-center")
)

// check validates a whole longhand value, given without whitespace.
type check func(v []Component) error

func single(t term) check {
	return func(v []Component) error {
		if len(v) != 1 {
			return fmt.Errorf("expected one value, found %d", len(v))
		}
		return t(v[0])
	}
}

func repeated(t term, most int) check {
	return func(v []Component) error {
		if len(v) < 1 || len(v) > most {
			return fmt.Errorf("expected 1 to %d values, found %d", most, len(v))
		}
		for _, c := range v {
			if err := t(c); err != nil {
				return err
			}
		}
		return nil
	}
}

// checkLineClamp takes none, or a number of lines and an ellipsis (auto or no-ellipsis), in
// either order and either alone, then -webkit-legacy, as Chrome reads it.
func checkLineClamp(v []Component) error {
	if len(v) == 1 && isWord(v[0], "none") {
		return nil
	}
	if len(v) > 1 && isWord(v[len(v)-1], "-webkit-legacy") {
		v = v[:len(v)-1]
	}
	var count, auto, bare bool
	for _, c := range v {
		switch {
		case !count && positiveInteger(c) == nil:
			count = true
		case !auto && isWord(c, "auto"):
			auto = true
		case !bare && isWord(c, "no-ellipsis"):
			bare = true
		default:
			return fmt.Errorf("expected none, or a number of lines, auto or no-ellipsis, found %q", c.String())
		}
	}
	if len(v) == 0 || len(v) > 2 {
		return errors.New("expected one or two of a number of lines, auto and no-ellipsis")
	}
	return nil
}

// checkScrollbarColor takes auto, or the thumb's colour then the track's.
func checkScrollbarColor(v []Component) error {
	if len(v) == 1 && isWord(v[0], "auto") {
		return nil
	}
	if len(v) != 2 {
		return errors.New("expected auto, or two colours: the thumb's then the track's")
	}
	return repeated(colorTerm, 2)(v)
}

// checkSnapType takes none, or an axis with mandatory or proximity after
// it or not.
func checkSnapType(v []Component) error {
	axes := words("x", "y", kwBlock, kwInline, kwBoth)
	switch {
	case len(v) == 1 && isWord(v[0], kwNone):
		return nil
	case len(v) == 1:
		return axes(v[0])
	case len(v) == 2:
		if err := axes(v[0]); err != nil {
			return err
		}
		return words("mandatory", "proximity")(v[1])
	}
	return errors.New("expected none, or an axis and mandatory or proximity")
}

// checkScrollbarGutter takes auto, or stable with both-edges in either
// order.
func checkScrollbarGutter(v []Component) error {
	switch {
	case len(v) == 1 && isWord(v[0], "auto", "stable"):
		return nil
	case len(v) == 2 && (isWord(v[0], "stable") && isWord(v[1], "both-edges") ||
		isWord(v[0], "both-edges") && isWord(v[1], "stable")):
		return nil
	}
	return errors.New("expected auto, or stable with both-edges")
}

// checkBackgroundSize takes cover or contain alone, or a width then a
// height, each a length, a percentage or auto.
func checkBackgroundSize(v []Component) error {
	if len(v) == 1 && isWord(v[0], "cover", "contain") {
		return nil
	}
	return repeated(either(sizeLP, words("auto")), 2)(v)
}

// checkMaskPosition takes a position of one, two or four values: the
// three of a background's ("right 6px center") are not a mask's.
func checkMaskPosition(v []Component) error {
	if len(v) == 3 {
		return fmt.Errorf("mask-position takes one, two or four values")
	}
	return checkPosition(v)
}

// checkContainerType takes normal, or size or inline-size and
// scroll-state, either or both in any order. anchored, which Chrome
// reads too, is not supported.
func checkContainerType(v []Component) error {
	if len(v) == 1 && isWord(v[0], "normal") {
		return nil
	}
	sized, scrolled := false, false
	for _, c := range v {
		switch {
		case isWord(c, "size", "inline-size") && !sized:
			sized = true
		case isWord(c, kwScrollState) && !scrolled:
			scrolled = true
		default:
			return fmt.Errorf("expected normal, or size or inline-size and scroll-state, found %q", join(v))
		}
	}
	return nil
}

// checkContainerName takes none, or names none of which is a word a
// container query reserves.
func checkContainerName(v []Component) error {
	if len(v) == 1 && isWord(v[0], kwNone) {
		return nil
	}
	for _, c := range v {
		if c.Kind != Ident || isWord(c, kwNone, "and", "or", "not") || cssWide(c.Text) {
			return fmt.Errorf("container-name takes none or names, found %q", c.String())
		}
	}
	return nil
}

// commaList checks each comma-separated part of v with each.
func commaList(each check) check {
	return func(v []Component) error {
		for _, part := range splitOn(v, func(c Component) bool { return c.Kind == Comma }) {
			if len(part) == 0 {
				return fmt.Errorf("empty item in a list")
			}
			if err := each(part); err != nil {
				return err
			}
		}
		return nil
	}
}

func splitOn(v []Component, sep func(Component) bool) [][]Component {
	var out [][]Component
	start := 0
	for i, c := range v {
		if sep(c) {
			out = append(out, v[start:i])
			start = i + 1
		}
	}
	return append(out, v[start:])
}

//nolint:gochecknoglobals,goconst // the properties' grammar
var checks = map[string]check{
	"container-type":                    checkContainerType,
	"container-name":                    checkContainerName,
	propWillChange:                      checkWillChange,
	"anchor-name":                       checkDashedList(false),
	"anchor-scope":                      checkDashedList(true),
	"position-anchor":                   checkPositionAnchor,
	"position-area":                     checkPositionArea,
	computed.PropContain:                checkContain,
	computed.PropClipMargin:             checkClipMargin,
	computed.PropContentVisibility:      single(words(kwVisible, kwAuto, kwHidden)),
	computed.PropContainIntrinsicWidth:  checkIntrinsicSize,
	computed.PropContainIntrinsicHeight: checkIntrinsicSize,
	"position-try-order":                checkTryOrder,
	"position-try-fallbacks":            checkTryFallbacks,
	"position-visibility":               checkPositionVisibility,
	"display": single(words("block", "inline", "inline-block", "flex", "inline-flex", "grid", "inline-grid", "none",
		kwContents, "list-item", "flow-root", "table", "inline-table", "table-row", "table-cell", "table-row-group",
		"table-header-group", "table-footer-group", "table-column", "table-column-group", "table-caption",
		"-webkit-box", "-webkit-inline-box", "ruby", "ruby-text")),
	"box-sizing": single(words("content-box", "border-box")),
	"width":      single(either(anchorSizeLP, words("auto"), boxSizes, calcSizeTerm)),
	"height":     single(either(anchorSizeLP, words("auto"), boxSizes, calcSizeTerm)),
	"min-width":  single(either(anchorSizeLP, words("auto"), boxSizes, calcSizeTerm)),
	"min-height": single(either(anchorSizeLP, words("auto"), boxSizes, calcSizeTerm)),
	"max-width":  single(either(anchorSizeLP, words("none"), boxSizes, mostCalcSizeTerm)),
	"max-height": single(either(anchorSizeLP, words("none"), boxSizes, mostCalcSizeTerm)),

	"margin-trim":    checkMarginTrim,
	"margin-top":     single(either(marginLP, words("auto"))),
	"margin-right":   single(either(marginLP, words("auto"))),
	"margin-bottom":  single(either(marginLP, words("auto"))),
	"margin-left":    single(either(marginLP, words("auto"))),
	"padding-top":    single(sizeLP),
	"padding-right":  single(sizeLP),
	"padding-bottom": single(sizeLP),
	"padding-left":   single(sizeLP),

	"border-top-width":           single(borderWidth),
	"border-right-width":         single(borderWidth),
	"border-bottom-width":        single(borderWidth),
	"border-left-width":          single(borderWidth),
	"border-top-style":           single(borderStyle),
	"border-right-style":         single(borderStyle),
	"border-bottom-style":        single(borderStyle),
	"border-left-style":          single(borderStyle),
	"border-top-color":           single(colorTerm),
	"border-right-color":         single(colorTerm),
	"border-bottom-color":        single(colorTerm),
	"border-left-color":          single(colorTerm),
	"border-top-left-radius":     repeated(sizeLP, 2),
	"corner-top-left-shape":      single(term(cornerShape)),
	"corner-top-right-shape":     single(term(cornerShape)),
	"corner-bottom-right-shape":  single(term(cornerShape)),
	"corner-bottom-left-shape":   single(term(cornerShape)),
	"border-top-right-radius":    repeated(sizeLP, 2),
	"border-bottom-right-radius": repeated(sizeLP, 2),
	"border-bottom-left-radius":  repeated(sizeLP, 2),
	"border-image-source":        single(either(words("none"), imageTerm)),
	"border-image-slice":         checkImageSlice,
	"border-image-width":         repeated(either(dimTerm(allowPercent|allowNumber|nonNegative), words("auto")), 4),
	"border-image-outset":        repeated(dimTerm(allowNumber|nonNegative), 4),
	"border-image-repeat":        repeated(words("stretch", "repeat", "round", "space"), 2),

	"row-gap":                   single(either(sizeLP, words("normal"))),
	"column-gap":                single(either(sizeLP, words("normal"))),
	"flex-grow":                 single(number),
	"flex-shrink":               single(number),
	"flex-basis":                single(either(sizeLP, words("auto", "content"), boxSizes, calcSizeTerm, contentCalcSize)),
	computed.PropFlexWrap:       checkFlexWrap,
	computed.PropFlexLineCount:  single(lineCount),
	"flex-direction":            single(words("row", "row-reverse", "column", "column-reverse")),
	computed.PropAlignItems:     alignItems.check,
	"align-self":                alignSelf.check,
	"align-content":             alignContent.check,
	computed.PropJustifyContent: justifyContent.check,
	"justify-items":             justifyItems.check,
	"justify-self":              justifySelf.check,

	"grid-template-columns":            checkTracks,
	"grid-template-rows":               checkTracks,
	"grid-template-areas":              checkTemplateAreas,
	"grid-column-start":                checkGridLine,
	"grid-column-end":                  checkGridLine,
	"grid-row-start":                   checkGridLine,
	"grid-row-end":                     checkGridLine,
	"grid-auto-columns":                repeated(trackSize, 64),
	"grid-auto-rows":                   repeated(trackSize, 64),
	"grid-auto-flow":                   checkAutoFlow,
	"grid-lanes-direction":             checkLanesDirection,
	"grid-lanes-pack":                  single(words(kwNormal, "dense")),
	"fit-tolerance":                    single(fitTolerance),
	computed.PropOrder:                 single(wholeNumber),
	computed.PropColumnCount:           single(either(positiveWhole, words("auto"))),
	"column-width":                     single(either(dimTerm(nonNegative), words("auto"))),
	"column-height":                    single(either(dimTerm(nonNegative), words("auto"))),
	"column-wrap":                      single(words("auto", kwNowrap, kwWrap)),
	"column-fill":                      single(words("balance", "auto")),
	"column-span":                      single(words("none", kwAll)),
	"column-rule-inset-cap-start":      single(ruleInset),
	"column-rule-inset-cap-end":        single(ruleInset),
	"column-rule-inset-junction-start": single(ruleInset),
	"column-rule-inset-junction-end":   single(ruleInset),
	"row-rule-inset-cap-start":         single(ruleInset),
	"row-rule-inset-cap-end":           single(ruleInset),
	"row-rule-inset-junction-start":    single(ruleInset),
	"row-rule-inset-junction-end":      single(ruleInset),
	computed.PropColumnRuleWidth:       ruleList(borderWidth),
	"column-rule-style":                ruleList(borderStyle),
	computed.PropColumnRuleColor:       ruleList(colorTerm),
	computed.PropRowRuleWidth:          ruleList(borderWidth),
	"row-rule-style":                   ruleList(borderStyle),
	computed.PropRowRuleColor:          ruleList(colorTerm),
	"column-rule-break":                single(words(ruleBreakWords...)),
	"row-rule-break":                   single(words(ruleBreakWords...)),
	"column-rule-visibility-items":     single(words(ruleItemsWords...)),
	"row-rule-visibility-items":        single(words(ruleItemsWords...)),
	"rule-overlap":                     single(words("row-over-column", "column-over-row")),
	"break-inside":                     single(words("auto", "avoid", "avoid-column", "avoid-page")),
	"break-before":                     single(words(breakWords...)),
	"break-after":                      single(words(breakWords...)),
	computed.PropOrphans:               single(positiveWhole),
	"line-clamp":                       checkLineClamp,
	"-webkit-line-clamp":               single(either(positiveInteger, words("none"))),
	"-webkit-box-orient":               single(words("horizontal", "vertical", "inline-axis", "block-axis")),
	"-webkit-box-pack":                 single(words("start", "end", "center", kwJustify)),
	"-webkit-box-align":                single(words("start", "end", "center", "baseline", "stretch")),
	"-webkit-box-direction":            single(words("normal", "reverse")),
	"-webkit-box-flex":                 single(number),
	"-webkit-box-ordinal-group":        single(positiveInteger),
	computed.PropWidows:                single(positiveWhole),
	"aspect-ratio":                     checkAspectRatio,
	"overflow-x":                       single(words("visible", "hidden", "clip", "auto", "scroll")),
	"overflow-y":                       single(words("visible", "hidden", "clip", "auto", "scroll")),
	"position":                         single(words("static", "relative", "absolute", "fixed", "sticky")),
	"float":                            single(words("none", "left", "right", "inline-start", "inline-end")),
	computed.PropInitialLetter:         checkInitialLetter,
	"vertical-align": single(either(lengthPercent,
		words("baseline", "sub", "super", "text-top", "text-bottom", "middle", "top", "bottom",
			"-webkit-baseline-middle"))),
	"clear":             single(words("none", "left", "right", "both", "inline-start", "inline-end")),
	"top":               single(either(insetLP, words("auto"))),
	"right":             single(either(insetLP, words("auto"))),
	"bottom":            single(either(insetLP, words("auto"))),
	"left":              single(either(insetLP, words("auto"))),
	computed.PropZIndex: single(either(wholeNumber, words("auto"))),

	"font-family": checkFontFamily,
	// the widths the font shorthand may name
	"font-stretch-word": single(words("ultra-condensed", "extra-condensed", "condensed", "semi-condensed",
		"semi-expanded", "expanded", "extra-expanded", "ultra-expanded")),
	"font-stretch": single(either(dimTerm(allowPercent|noLength|nonNegative), words("normal", "ultra-condensed",
		"extra-condensed", "condensed", "semi-condensed", "semi-expanded", "expanded", "extra-expanded",
		"ultra-expanded"))),
	computed.PropSynthWeight:    checkSynthesisLonghand(computed.PropSynthWeight),
	computed.PropSynthStyle:     checkSynthesisLonghand(computed.PropSynthStyle),
	computed.PropSynthSmallCaps: checkSynthesisLonghand(computed.PropSynthSmallCaps),
	computed.PropSynthPosition:  checkSynthesisLonghand(computed.PropSynthPosition),
	computed.PropFontVariations: func(v []Component) error {
		if _, ok := fontVariations(v); !ok {
			return fmt.Errorf(`font-variation-settings: expected normal, or "tag" and a number, with commas between`)
		}
		return nil
	},
	"font-size": single(either(sizeLP,
		words("xx-small", "x-small", "small", "medium", "large", "x-large", "xx-large", "xxx-large", "smaller",
			"larger"))),
	"font-style":                checkFontStyle,
	computed.PropFontSizeAdjust: checkFontSizeAdjust,
	computed.PropFontPalette:    single(checkPalette),
	"font-weight":               single(either(fontWeightNumber, words("normal", "bold", "bolder", "lighter"))),
	"line-height":               single(either(dimTerm(allowPercent|allowNumber|nonNegative), words("normal"))),
	"letter-spacing":            single(either(lengthPercent, words("normal"))),
	computed.PropCaps: single(words("normal", "small-caps", "all-small-caps", "petite-caps", "all-petite-caps",
		"unicase", "titling-caps")),
	computed.PropEmoji:             single(words(kwNormal, kwText, "emoji", "unicode")),
	computed.PropLigatures:         checkVariant(computed.PropLigatures),
	computed.PropNumeric:           checkVariant(computed.PropNumeric),
	computed.PropEastAsian:         checkVariant(computed.PropEastAsian),
	computed.PropAlternates:        checkVariant(computed.PropAlternates),
	computed.PropPosition:          checkVariant(computed.PropPosition),
	computed.PropFeatures:          checkFeatures,
	computed.PropOpticalSizing:     single(words(kwAuto, kwNone)),
	computed.PropKerning:           single(words("auto", "normal", "none")),
	"word-spacing":                 single(either(lengthPercent, words("normal"))),
	"border-spacing":               repeated(dimTerm(nonNegative), 2),
	"border-collapse":              single(words("separate", "collapse")),
	"caption-side":                 single(words("top", "bottom")),
	"empty-cells":                  single(words("show", "hide")),
	"table-layout":                 single(words("auto", "fixed")),
	"text-align":                   single(textAlign),
	computed.PropTextAlignLast:     single(words(alignLastWords...)),
	computed.PropTextJustify:       single(words(justifyWords...)),
	computed.PropInteractivity:     single(words(interactivityWords...)),
	computed.PropOverlay:           single(words(kwNone, kwAuto)),
	computed.PropAlignmentBaseline: single(words(alignmentBaselineWords...)),
	computed.PropDominantBaseline:  single(words(dominantBaselineWords...)),
	computed.PropBaselineSource:    single(words(baselineSourceWords...)),
	computed.PropBaselineShift:     single(either(lengthPercent, words(baselineShiftWords...))),
	"direction":                    single(words("ltr", "rtl")),
	computed.PropWhiteSpaceTrim:    checkWhiteSpaceTrim,
	computed.PropWritingMode: single(words("horizontal-tb", "vertical-rl", "vertical-lr", "sideways-rl", "sideways-lr",
		"lr", "lr-tb", "rl", "rl-tb", "tb", "tb-rl")),
	"text-orientation":     single(words("mixed", "upright", "sideways", "sideways-right")),
	"text-combine-upright": single(words("none", "all")),
	"unicode-bidi": single(words("normal", "embed", "isolate", "bidi-override", "isolate-override",
		"plaintext")),
	"text-indent":                   checkTextIndent,
	computed.PropTextTransform:      checkTextTransform,
	"-webkit-font-smoothing":        single(words("auto", "none", "antialiased", "subpixel-antialiased")),
	"text-rendering":                single(words("auto", "optimizespeed", "optimizelegibility", "geometricprecision")),
	"-webkit-text-fill-color":       single(colorTerm),
	"-webkit-text-stroke-width":     single(borderWidth),
	"-webkit-text-stroke-color":     single(colorTerm),
	computed.PropFill:               checkPaint,
	computed.PropStroke:             checkPaint,
	computed.PropFillOpacity:        single(dimTerm(allowNumber | allowPercent | noLength)),
	computed.PropStrokeOpacity:      single(dimTerm(allowNumber | allowPercent | noLength)),
	computed.PropStrokeWidth:        single(either(number, sizeLP)),
	computed.PropTextAnchor:         single(words("start", "middle", "end")),
	computed.PropStrokeLinecap:      single(words("butt", "round", "square")),
	computed.PropStrokeLinejoin:     single(words("miter", "round", "bevel")),
	computed.PropStrokeMiterlimit:   single(number),
	computed.PropStrokeDasharray:    checkDashes,
	computed.PropStrokeDashoffset:   single(either(dimTerm(allowNumber|noLength), lengthPercent)),
	computed.PropFillRule:           single(words("nonzero", "evenodd")),
	computed.PropClipRule:           single(words("nonzero", "evenodd")),
	computed.PropPaintOrder:         checkPaintOrder,
	"white-space-collapse":          single(words("collapse", "preserve", "preserve-breaks", "break-spaces")),
	"text-wrap-mode":                single(words("wrap", "nowrap")),
	propTextWrapStyle:               single(words("auto", "balance", "pretty", "stable")),
	computed.PropHyphens:            single(words("manual", "none", "auto")),
	computed.PropRubyAlign:          single(words("space-around", "space-between", kwCenter, kwStart)),
	computed.PropRubyPosition:       single(words("over", "under")),
	computed.PropHyphenateCharacter: single(either(words("auto"), quoted)),
	computed.PropHyphenateChars:     checkHyphenateChars,
	computed.PropHyphenateLines:     single(either(words(kwNoLimit), nonNegativeInteger)),
	"text-box-trim":                 single(words("none", "trim-start", "trim-end", "trim-both")),
	"text-box-edge":                 checkTextBoxEdge,
	"text-spacing-trim":             single(words("normal", "space-all", "space-first", "trim-start")),
	"text-autospace":                single(words("normal", "no-autospace")),
	"interpolate-size":              single(words("numeric-only", "allow-keywords")),
	"overflow-wrap":                 single(words("normal", "break-word", "anywhere")),
	"word-break":                    single(words("normal", "break-all", "keep-all", "break-word")),
	"line-break":                    single(words("auto", "loose", "normal", "strict", "anywhere")),
	"tab-size":                      single(either(number, dimTerm(nonNegative))),
	"text-decoration-skip-ink":      single(words("auto", "none", "all")),
	"text-underline-offset":         single(either(words("auto"), dimTerm(allowPercent))),
	"text-underline-position":       checkUnderlinePosition,
	"color":                         single(colorTerm),
	"color-scheme":                  checkColorScheme,
	"cursor":                        checkCursor,
	"text-overflow":                 single(words("clip", "ellipsis")),
	"scrollbar-width":               single(words(kwAuto, kwThin, kwNone)),
	"scrollbar-color":               checkScrollbarColor,
	"scrollbar-gutter":              checkScrollbarGutter,
	computed.PropSnapType:           checkSnapType,
	computed.PropSnapAlign:          repeated(words(kwNone, kwStart, kwEnd, kwCenter), 2),
	computed.PropSnapStop:           single(words(kwNormal, "always")),
	"scroll-padding-top":            single(either(sizeLP, words(kwAuto))),
	"scroll-padding-right":          single(either(sizeLP, words(kwAuto))),
	"scroll-padding-bottom":         single(either(sizeLP, words(kwAuto))),
	"scroll-padding-left":           single(either(sizeLP, words(kwAuto))),
	"scroll-margin-top":             single(length),
	"scroll-margin-right":           single(length),
	"scroll-margin-bottom":          single(length),
	"scroll-margin-left":            single(length),
	computed.PropScrollBehavior:     single(words(kwAuto, "smooth")),
	computed.PropOverscrollX:        single(words(kwAuto, kwContain, kwNone)),
	computed.PropOverscrollY:        single(words(kwAuto, kwContain, kwNone)),
	computed.PropListStyleType:      checkListStyle,
	"list-style-image":              checkListImage,
	"content":                       checkContent,
	"counter-reset":                 checkCounters,
	"counter-increment":             checkCounters,
	"counter-set":                   checkCounters,
	"quotes":                        checkQuotes,
	"visibility":                    single(words("visible", "hidden", "collapse")),
	"pointer-events":                single(words("auto", "none")),
	"app-region":                    single(words("none", "drag", "no-drag")),
	"user-select":                   single(words("auto", "text", "none", "all")),
	"list-style-position":           single(words("inside", "outside")),

	"background-color":                single(colorTerm),
	"background-image":                commaList(single(either(words("none"), backgroundImageTerm))),
	computed.PropBackgroundRepeat:     commaList(checkTiling),
	computed.PropBackgroundAttachment: commaList(single(words("scroll", "fixed", "local"))),
	computed.PropBackgroundOrigin:     commaList(single(backgroundBox)),
	computed.PropBackgroundClip:       commaList(single(either(words("text"), backgroundBox))),
	computed.PropBackgroundSize:       commaList(checkBackgroundSize),
	computed.PropBackgroundPositionX:  commaList(checkMaskAxis(isXSide)),
	computed.PropBackgroundPositionY:  commaList(checkMaskAxis(isYSide)),
	"mask-image":                      commaList(single(either(words("none"), imageTerm))),
	computed.PropMaskRepeat:           commaList(checkTiling),
	computed.PropMaskSize:             commaList(checkBackgroundSize),
	computed.PropMaskBoxSource:        single(either(words("none"), urlTerm)),
	computed.PropMaskBoxSlice:         checkImageSlice,
	computed.PropMaskBoxWidth:         repeated(either(dimTerm(allowPercent|allowNumber|nonNegative), words("auto")), 4),
	computed.PropMaskBoxOutset:        repeated(dimTerm(allowNumber|nonNegative), 4),
	computed.PropMaskBoxRepeat:        repeated(words("stretch", "repeat", "round", "space"), 2),
	computed.PropMaskBorderSource:     single(either(words("none"), imageTerm)),
	computed.PropMaskBorderSlice:      checkImageSlice,
	computed.PropMaskBorderWidth:      repeated(either(dimTerm(allowPercent|allowNumber|nonNegative), words("auto")), 4),
	computed.PropMaskBorderOutset:     repeated(dimTerm(allowNumber|nonNegative), 4),
	computed.PropMaskBorderRepeat:     repeated(words("stretch", "repeat", "round", "space"), 2),
	computed.PropMaskBorderMode:       single(words("alpha", "luminance")),
	computed.PropMaskPositionX:        commaList(checkMaskAxis(isXEdge)),
	computed.PropMaskPositionY:        commaList(checkMaskAxis(isYEdge)),
	computed.PropMaskOrigin:           commaList(single(maskBox)),
	computed.PropMaskClip:             commaList(single(either(words("no-clip"), maskBox))),
	computed.PropMaskMode:             commaList(single(words("alpha", "luminance", "match-source"))),
	"mask-composite":                  commaList(single(checkMaskComposite)),
	"clip-path":                       checkClipPath,
	"border-shape":                    checkBorderShape,
	"shape-outside":                   checkShapeOutside,
	"offset-path":                     checkOffsetPath,
	"offset-distance":                 single(lengthPercent),
	"offset-position":                 checkOffsetPlace(kwAuto, kwNormal),
	"offset-anchor":                   checkOffsetPlace(kwAuto),
	"offset-rotate":                   checkOffsetRotate,
	"shape-margin":                    single(sizeLP),
	"shape-image-threshold":           single(dimTerm(allowNumber | allowPercent | noLength)),
	"clip":                            checkClip,
	"text-shadow":                     checkTextShadow,
	"image-rendering":                 single(words("auto", "pixelated")),
	"image-orientation":               single(words("from-image", "none")),
	"accent-color":                    single(either(words("auto"), colorTerm)),
	"caret-color":                     single(either(words("auto"), colorTerm)),
	"object-fit":                      single(words(kwFill, "contain", "cover", "none", "scale-down")),
	propObjectPosition:                checkPlace,
	"object-view-box":                 checkObjectViewBox,
	"box-shadow":                      checkBoxShadow,
	computed.PropOutlineWidth:         single(borderWidth),
	"outline-style":                   single(outlineStyle),
	"outline-color":                   single(colorTerm),
	"outline-offset":                  single(length),
	computed.PropOpacity:              single(dimTerm(allowNumber | allowPercent | noLength)),
	"transform":                       checkTransform,
	"filter":                          checkFilter,
	"backdrop-filter":                 checkFilter,
	"mix-blend-mode":                  single(either(blendMode, words("plus-lighter"))),
	"isolation":                       single(words("auto", "isolate")),
	"backface-visibility":             single(words("visible", "hidden")),
	"box-decoration-break":            single(words("slice", "clone")),
	computed.PropBackgroundBlend:      commaList(single(blendMode)),
	"transform-origin":                checkTransformOrigin,
	"perspective":                     single(either(words(kwNone), dimTerm(nonNegative))),
	"perspective-origin":              checkOffsetPlace(),
	"translate":                       checkTranslate,
	"rotate":                          checkRotate,
	"scale":                           checkScale,
	"appearance": single(words("none", "auto", "textfield", "menulist-button", "checkbox", "radio", "button", "listbox",
		"menulist", "meter", "progress-bar", "slider-vertical", "searchfield", "textarea", "base-select")),
	"resize": single(words("none", "both", "horizontal", "vertical", "block", "inline", "auto")),

	"transition-property":        checkTransitionProperty,
	"transition-duration":        commaList(single(timeTerm(true))),
	"transition-delay":           commaList(single(timeTerm(false))),
	"transition-timing-function": commaList(single(timingFunction)),
	"transition-behavior":        commaList(single(words(kwNormal, kwAllowDiscrete))),
	"animation-name":             commaList(single(either(words(kwNone), keyframesName))),
	"animation-duration":         commaList(single(timeTerm(true))),
	"animation-delay":            commaList(single(timeTerm(false))),
	"animation-timing-function":  commaList(single(timingFunction)),
	"animation-iteration-count":  commaList(single(either(words(kwInfinite), iterationCount))),
	"animation-direction":        commaList(single(words(animationDirections...))),
	"animation-fill-mode":        commaList(single(words(animationFills...))),
	"animation-play-state":       commaList(single(words(kwRunning, kwPaused))),
	"animation-composition":      commaList(single(words(compositeWords...))),

	"text-decoration-line":        checkDecorationLine,
	"text-decoration-style":       single(decorationStyle),
	"text-decoration-color":       single(colorTerm),
	computed.PropEmphasisStyle:    checkEmphasisStyle,
	computed.PropEmphasisColor:    single(colorTerm),
	computed.PropEmphasisPosition: checkEmphasisPosition,
	"text-decoration-thickness":   single(decorationThickness),
}

func fontWeightNumber(c Component) error {
	if c.Kind == Number && c.Num >= 1 && c.Num <= 1000 {
		return nil
	}
	if c.Kind == Function {
		if d, err := parseDim(c); err == nil && d.IsNumber() {
			return nil
		}
	}
	return fmt.Errorf("font-weight is 1 to 1000, found %q", c.String())
}

func timeTerm(nonNeg bool) term {
	return func(c Component) error {
		d, err := duration(c)
		// A math function's negative duration is clamped to 0, not refused.
		if err == nil && nonNeg && d < 0 && c.Kind != Function {
			return fmt.Errorf("%q can't be negative", c.String())
		}
		return err
	}
}

// checkTransitionProperty takes none alone, or a list of names.
func checkTransitionProperty(v []Component) error {
	if len(v) == 1 && isWord(v[0], kwNone) {
		return nil
	}

	return commaList(single(transitionTarget))(v)
}

// transitionTarget is a name in transition-property: all, or any other, as in Chrome.
// One no property has moves nothing.
func transitionTarget(c Component) error {
	if c.Kind == Ident && !isWord(c, kwNone) && !cssWide(c.Text) {
		return nil
	}

	return fmt.Errorf("expected none, all or a property's name, found %q", c.String())
}

// keyframesName is an @keyframes name: an identifier other than none,
// or a string.
func keyframesName(c Component) error {
	if c.Kind == String || c.Kind == Ident && !isWord(c, kwNone) && !cssWide(c.Text) {
		return nil
	}
	return fmt.Errorf("expected a keyframes name, found %q", c.String())
}

func iterationCount(c Component) error {
	if _, ok := knownNumber(c); ok {
		return nil
	}
	return fmt.Errorf("an iteration count is a number from 0 or infinite, found %q", c.String())
}

//nolint:gochecknoglobals // the keywords of two animation longhands
var (
	animationDirections = []string{kwNormal, "reverse", "alternate", "alternate-reverse"}
	animationFills      = []string{kwNone, "forwards", "backwards", kwBoth}
)

func timingFunction(c Component) error {
	if isWord(c, kwEase, kwLinear, kwEaseIn, kwEaseOut, kwEaseInOut, kwStepStart, kwStepEnd) {
		return nil
	}
	if c.Kind != Function {
		return fmt.Errorf("expected a timing function, found %q", c.String())
	}
	args := splitOn(items(c.Args), func(c Component) bool { return c.Kind == Comma })
	switch strings.ToLower(c.Text) {
	case fnCubicBezier:
		if len(args) != 4 {
			return fmt.Errorf("cubic-bezier() takes four numbers")
		}
		for i, a := range args {
			if len(a) != 1 || a[0].Kind != Number || i%2 == 0 && (a[0].Num < 0 || a[0].Num > 1) {
				return fmt.Errorf("bad cubic-bezier() argument")
			}
		}
		return nil
	case fnSteps:
		if _, err := stepsOf(args); err != nil {
			return err
		}
		return nil
	}
	return fmt.Errorf("%s() is not a timing function", c.Text)
}

func checkImageSlice(v []Component) error {
	n := 0
	for i, c := range v {
		if isWord(c, kwFill) {
			if i != 0 && i != len(v)-1 {
				return fmt.Errorf("fill goes first or last")
			}
			continue
		}
		if _, ok := sliceSide(c); !ok {
			return fmt.Errorf("border-image-slice takes numbers or percentages, found %q", c.String())
		}
		n++
	}
	if n < 1 || n > 4 {
		return fmt.Errorf("border-image-slice takes 1 to 4 values")
	}
	return nil
}

// checkGridLine reads auto, or a line number, a name or both, or span
// with a count, a name or both, in any order.
func checkGridLine(v []Component) error {
	if len(v) == 1 && isWord(v[0], "auto") {
		return nil
	}
	spans, numbers, names := 0, 0, 0
	var n float64
	// a math function's number is known when it computes, where a span under 1 is 1
	computed := false
	for i, c := range v {
		switch {
		case isWord(c, "span"):
			// span and the number with the name stand apart: span is first or last
			if i != 0 && i != len(v)-1 {
				return fmt.Errorf("span goes before or after a line's number and name, not between them")
			}
			spans++
		case integer(c) == nil:
			numbers++
			n = c.Num
		case wholeNumber(c) == nil:
			numbers++
			computed = true
		case gridIdent(c):
			names++
		default:
			return fmt.Errorf("expected auto, a line number, a line's name or span, found %q", c.String())
		}
	}
	if spans > 1 || numbers > 1 || names > 1 || numbers+names == 0 ||
		numbers == 1 && !computed && (n == 0 || spans == 1 && n < 0) {
		return fmt.Errorf("expected auto, a line number, a line's name or span n, or a name with a number or span")
	}
	return nil
}

// gridIdent reports a name a grid line or area may take.
func gridIdent(c Component) bool {
	return c.Kind == Ident && !isWord(c, "auto", "span") && !cssWide(c.Text)
}

func checkFontFamily(v []Component) error {
	parts := splitOn(v, func(c Component) bool { return c.Kind == Comma })
	for _, part := range parts {
		switch {
		case len(part) == 1 && part[0].Kind == String:
		case len(parts) > 1 && reservedFamily(part):
			return fmt.Errorf("font-family: %s names no face in a list; quote it", join(part))
		case len(part) > 0 && allIdents(part):
		default:
			return fmt.Errorf("font-family names a face, a quoted file, or a list of them")
		}
	}
	return nil
}

// reservedFamily reports a family of one bare word a family list can't
// name: default, or a CSS-wide keyword.
func reservedFamily(part []Component) bool {
	if len(part) != 1 || part[0].Kind != Ident {
		return false
	}

	return cssWide(part[0].Text)
}

func allIdents(v []Component) bool {
	for _, c := range v {
		if c.Kind != Ident {
			return false
		}
	}
	return true
}

// trackBreadth is a track's size, or one end of its minmax(): fit-content
// is a track only as fit-content(), with its limit.
//
//nolint:gochecknoglobals // a grammar term, built once
var trackBreadth = either(sizeLP, dimTerm(allowFlex|nonNegative), words("auto", kwMinContent, kwMaxContent))

func trackSize(c Component) error {
	if c.Kind == Function {
		args := splitOn(items(c.Args), func(c Component) bool { return c.Kind == Comma })
		switch strings.ToLower(c.Text) {
		case "minmax":
			if len(args) != 2 || len(args[0]) != 1 || len(args[1]) != 1 {
				return fmt.Errorf("minmax() takes two sizes")
			}
			if d, err := parseDim(args[0][0]); err == nil && d.IsFlex() {
				return fmt.Errorf("minmax()'s minimum can't be fr")
			}
			if err := trackBreadth(args[0][0]); err != nil {
				return err
			}
			return trackBreadth(args[1][0])
		case kwFitContent:
			if len(args) != 1 || len(args[0]) != 1 {
				return fmt.Errorf("fit-content() takes one length")
			}
			return sizeLP(args[0][0])
		}
	}
	return trackBreadth(c)
}

func checkTracks(v []Component) error {
	if len(v) == 0 {
		return errors.New("expected tracks")
	}
	if len(v) == 1 && isWord(v[0], kwNone) {
		return nil
	}
	if isWord(v[0], kwSubgrid) {
		return checkLineNameList(v[1:])
	}
	if err := checkAutoRepeat(v); err != nil {
		return err
	}
	return trackList(v, func(c Component) error {
		if c.Kind == Function && strings.EqualFold(c.Text, "repeat") {
			return checkRepeat(c)
		}
		return trackSize(c)
	})
}

// trackList checks tracks with names in brackets before, between and
// after them, never two brackets in a row.
func trackList(v []Component, track func(Component) error) error {
	named, tracks := false, 0
	for _, c := range v {
		if c.Kind != LBracket {
			named = false
			tracks++
			if err := track(c); err != nil {
				return err
			}
			continue
		}
		if named {
			return fmt.Errorf("a line's names go in one bracket")
		}
		named = true
		if err := checkLineNames(c); err != nil {
			return err
		}
	}
	if tracks == 0 {
		return fmt.Errorf("expected tracks")
	}
	return nil
}

// checkLineNameList checks a subgrid's names of its lines: brackets, and
// repeat() of brackets, one of them repeat(auto-fill, …) at most.
func checkLineNameList(v []Component) error {
	autos := 0
	for _, c := range v {
		if c.Kind == LBracket {
			if err := checkLineNames(c); err != nil {
				return err
			}
			continue
		}
		if c.Kind != Function || !strings.EqualFold(c.Text, kwRepeat) {
			return fmt.Errorf("subgrid takes the names of its lines in brackets, found %q", c.String())
		}
		args := items(c.Args)
		if len(args) < 3 || args[1].Kind != Comma {
			return fmt.Errorf("repeat() takes a count, a comma and names in brackets")
		}
		switch {
		case isWord(args[0], "auto-fill"):
			autos++
		case !counts(args[0]):
			return fmt.Errorf("a subgrid's repeat() counts a positive integer or auto-fill")
		}
		for _, n := range args[2:] {
			if n.Kind != LBracket {
				return fmt.Errorf("a subgrid's repeat() holds names in brackets, found %q", n.String())
			}
			if err := checkLineNames(n); err != nil {
				return err
			}
		}
	}
	if autos > 1 {
		return fmt.Errorf("only one repeat(auto-fill) per subgrid")
	}
	return nil
}

func checkLineNames(c Component) error {
	for _, n := range items(c.Args) {
		if !gridIdent(n) {
			return fmt.Errorf("a line's name is a word other than span and auto, found %q", n.String())
		}
	}
	return nil
}

func isAutoRepeat(c Component) bool {
	if c.Kind != Function || !strings.EqualFold(c.Text, "repeat") {
		return false
	}
	a := items(c.Args)
	return len(a) > 0 && isWord(a[0], "auto-fill", "auto-fit")
}

// checkAutoRepeat enforces CSS's rule for a track list with
// repeat(auto-fill|auto-fit, …): one such repeat, its tracks fixed or
// intrinsic but never flexible, and only fixed sizes everywhere else in
// the list.
func checkAutoRepeat(v []Component) error {
	autos := 0
	for _, c := range v {
		if isAutoRepeat(c) {
			autos++
		}
	}
	if autos == 0 {
		return nil
	}
	if autos > 1 {
		return fmt.Errorf("only one repeat(auto-fill/auto-fit) per track list")
	}
	for _, c := range v {
		tracks := []Component{c}
		if c.Kind == Function && strings.EqualFold(c.Text, "repeat") {
			if a := items(c.Args); len(a) > 2 {
				tracks = a[2:]
			}
		}
		sized := fixedSize
		if isAutoRepeat(c) {
			sized = intrinsicOrFixedSize
		}
		for _, t := range tracks {
			if t.Kind != LBracket && !sized(t) {
				return fmt.Errorf("with repeat(auto-fill/auto-fit), every track needs a fixed size; %q is not", t.String())
			}
		}
	}
	return nil
}

// intrinsicOrFixedSize reports whether c is a track an auto repeat()
// takes: a fixed size, or an intrinsic one that is never flexible.
func intrinsicOrFixedSize(c Component) bool {
	if fixedSize(c) {
		return true
	}
	return trackSize(c) == nil && !flexibleTrack(c)
}

// flexibleTrack reports whether c is a fr, or a minmax() whose maximum
// is one.
func flexibleTrack(c Component) bool {
	if c.Kind == Function && strings.EqualFold(c.Text, "minmax") {
		args := splitOn(items(c.Args), isComma)
		last := args[len(args)-1]
		return len(last) == 1 && flexibleTrack(last[0])
	}
	d, err := parseDim(c)
	return err == nil && d.IsFlex()
}

func fixedBreadth(c Component) bool { return sizeLP(c) == nil }

func fixedSize(c Component) bool {
	if c.Kind == Function && strings.EqualFold(c.Text, "minmax") {
		args := splitOn(items(c.Args), func(c Component) bool { return c.Kind == Comma })
		if len(args) != 2 || len(args[0]) != 1 || len(args[1]) != 1 {
			return false
		}
		lo, hi := args[0][0], args[1][0]
		inflexible := fixedBreadth(lo) || isWord(lo, "auto", "min-content", "max-content")
		return fixedBreadth(lo) && trackBreadth(hi) == nil || inflexible && fixedBreadth(hi)
	}
	return fixedBreadth(c)
}

func checkRepeat(c Component) error {
	args := items(c.Args)
	if len(args) < 3 || args[1].Kind != Comma {
		return fmt.Errorf("repeat() takes a count, a comma and tracks")
	}
	if !isWord(args[0], "auto-fill", "auto-fit") && !counts(args[0]) {
		return fmt.Errorf("repeat()'s count is a positive integer, auto-fill or auto-fit")
	}
	return trackList(args[2:], func(t Component) error {
		if t.Kind == Function && strings.EqualFold(t.Text, "repeat") {
			return fmt.Errorf("repeat() can't nest")
		}
		return trackSize(t)
	})
}

func checkBoxShadow(v []Component) error {
	if len(v) == 1 && isWord(v[0], kwNone) {
		return nil
	}
	return commaList(func(part []Component) error {
		lengths, colors, insets, lastLength := 0, 0, 0, -1
		for i, c := range part {
			switch {
			case isWord(c, kwInset):
				insets++
			case length(c) == nil:
				if lastLength >= 0 && lastLength != i-1 {
					return fmt.Errorf("a shadow's lengths go together")
				}
				lastLength = i
				lengths++
			case colorTerm(c) == nil:
				colors++
			default:
				return fmt.Errorf("bad shadow part %q", c.String())
			}
		}
		if lengths < 2 || lengths > 4 || colors > 1 || insets > 1 {
			return fmt.Errorf("a shadow is inset? <x> <y> <blur>? <spread>? <colour>?")
		}
		return nil
	})(v)
}

// filterAmounts are the filter functions of one number or percentage.
//
//nolint:gochecknoglobals // lookup table
var filterAmounts = map[string]bool{
	"brightness": true, "contrast": true, "grayscale": true, "invert": true, computed.PropOpacity: true, "saturate": true,
	"sepia": true,
}

// checkFilter takes none or filter functions and url()s to a filter
// element of the Document; one to another file is refused, as ui fetches
// none.
func checkFilter(v []Component) error {
	if len(v) == 1 && isWord(v[0], kwNone) {
		return nil
	}
	for _, c := range v {
		if ref, ok := filterURL(c); ok {
			if !strings.HasPrefix(ref, "#") || len(ref) == 1 {
				return fmt.Errorf("a url() filter in another file is not fetched: name a filter element of the page")
			}
			continue
		}
		if c.Kind != Function {
			return fmt.Errorf("expected a filter function, found %q", c.String())
		}
		if err := checkFilterFunction(strings.ToLower(c.Text), items(c.Args)); err != nil {
			return err
		}
	}
	return nil
}

func checkFilterFunction(name string, args []Component) error {
	switch {
	case filterAmounts[name]:
		if len(args) > 1 {
			return fmt.Errorf("%s() takes one amount", name)
		}
		if len(args) == 1 {
			return dimTerm(allowNumber | allowPercent | noLength | nonNegative)(args[0])
		}
	case name == "blur":
		if len(args) > 1 {
			return fmt.Errorf("blur() takes one length")
		}
		if len(args) == 1 {
			return dimTerm(nonNegative)(args[0])
		}
	case name == "hue-rotate":
		if len(args) > 1 {
			return fmt.Errorf("hue-rotate() takes one angle")
		}
		if len(args) == 1 {
			_, err := angle(args[0])
			return err
		}
	case name == "drop-shadow":
		return checkDropShadow(args)
	default:
		return fmt.Errorf("%s() is not a filter function", name)
	}
	return nil
}

// checkDropShadow takes a colour and two or three lengths, the third a
// radius, so not negative.
func checkDropShadow(args []Component) error {
	lengths, colors, lastLength := 0, 0, -1
	for i, c := range args {
		switch {
		case length(c) == nil:
			if lastLength >= 0 && lastLength != i-1 {
				return fmt.Errorf("a drop shadow's lengths go together")
			}
			if lengths == 2 && c.Num < 0 {
				return fmt.Errorf("a drop shadow's blur can't be negative")
			}
			lastLength = i
			lengths++
		case colorTerm(c) == nil:
			colors++
		default:
			return fmt.Errorf("bad drop shadow part %q", c.String())
		}
	}
	if lengths < 2 || lengths > 3 || colors > 1 {
		return fmt.Errorf("drop-shadow() takes <colour>? <x> <y> <blur>?")
	}
	return nil
}

//nolint:gochecknoglobals // lookup table
var transformArity = map[string][2]int{
	"translate": {1, 2}, "translatex": {1, 1}, "translatey": {1, 1},
	"scale": {1, 2}, "scalex": {1, 1}, "scaley": {1, 1},
	"rotate": {1, 1}, "skew": {1, 2}, "skewx": {1, 1}, "skewy": {1, 1},
	"matrix":     {6, 6},
	fnTranslateZ: {1, 1}, fnTranslate3D: {3, 3}, fnScaleZ: {1, 1}, fnScale3D: {3, 3},
	fnRotateX: {1, 1}, fnRotateY: {1, 1}, fnRotateZ: {1, 1}, fnRotate3D: {4, 4},
	fnPerspective: {1, 1}, fnMatrix3D: {16, 16},
}

// transformArg is what the argument at place i of the transform function
// name takes.
func transformArg(name string, i int) term {
	switch {
	case name == fnTranslateZ, name == fnTranslate3D && i == 2:
		return length
	case strings.HasPrefix(name, "translate"):
		return lengthPercent
	case strings.HasPrefix(name, "scale"):
		return dimTerm(allowNumber | allowPercent | noLength)
	case name == fnMatrix, name == fnMatrix3D, name == fnRotate3D && i < 3:
		return dimTerm(allowNumber | noLength)
	case name == fnPerspective:
		return either(words(kwNone), dimTerm(nonNegative))
	}
	return func(c Component) error {
		_, err := angle(c)
		return err
	}
}

func checkTransform(v []Component) error {
	if len(v) == 1 && isWord(v[0], kwNone) {
		return nil
	}
	for _, c := range v {
		if c.Kind != Function {
			return fmt.Errorf("expected a transform function, found %q", c.String())
		}
		name := strings.ToLower(c.Text)
		ar, ok := transformArity[name]
		if !ok {
			return fmt.Errorf("%s() is not a transform function", c.Text)
		}
		args := splitOn(items(c.Args), func(c Component) bool { return c.Kind == Comma })
		if len(args) < ar[0] || len(args) > ar[1] {
			return fmt.Errorf("%s() takes %d to %d arguments", c.Text, ar[0], ar[1])
		}
		for i, a := range args {
			if len(a) != 1 {
				return fmt.Errorf("%s() arguments are separated by commas", c.Text)
			}
			arg := transformArg(name, i)
			if err := arg(a[0]); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkTranslate(v []Component) error {
	if len(v) == 1 && isWord(v[0], kwNone) {
		return nil
	}
	if len(v) > 3 {
		return fmt.Errorf("translate takes up to three lengths")
	}
	for i, c := range v {
		if i < 2 {
			if err := lengthPercent(c); err != nil {
				return err
			}
			continue
		}
		if err := length(c); err != nil {
			return err
		}
	}
	return nil
}

// rotation is rotate's angle and its axis, z when none is written.
func rotation(v []Component) (Component, [3]float32, error) {
	aboutZ := [3]float32{0, 0, 1}
	isAngle := func(c Component) bool {
		_, err := angle(c)
		return err == nil && c.Kind != Number
	}
	var deg Component
	var axis []Component
	if len(v) == 1 || len(v) == 2 || len(v) == 4 {
		if isAngle(v[0]) {
			deg, axis = v[0], v[1:]
		} else if last := v[len(v)-1]; isAngle(last) {
			deg, axis = last, v[:len(v)-1]
		}
	}
	if deg.Kind == 0 {
		return deg, aboutZ, fmt.Errorf("rotate takes an angle, an axis or none")
	}
	switch {
	case len(axis) == 0:
		return deg, aboutZ, nil
	case len(axis) == 1:
		named, ok := computed.AxisOf(axis[0].Text)
		if axis[0].Kind != Ident || !ok {
			return deg, aboutZ, fmt.Errorf("rotate's axis is x, y, z or three numbers, found %q", axis[0].String())
		}
		return deg, named, nil
	}
	var out [3]float32
	for i, c := range axis {
		if c.Kind != Number {
			return deg, aboutZ, fmt.Errorf("rotate's axis is x, y, z or three numbers, found %q", c.String())
		}
		out[i] = float32(c.Num)
	}
	return deg, out, nil
}

func checkRotate(v []Component) error {
	if len(v) == 1 && isWord(v[0], kwNone) {
		return nil
	}
	_, _, err := rotation(v)
	return err
}

func checkScale(v []Component) error {
	if len(v) == 1 && isWord(v[0], kwNone) {
		return nil
	}
	if len(v) > 3 {
		return fmt.Errorf("scale takes up to three numbers")
	}
	for _, c := range v {
		if err := dimTerm(allowNumber | allowPercent | noLength)(c); err != nil {
			return err
		}
	}
	return nil
}

func checkAutoFlow(v []Component) error {
	if len(v) < 1 || len(v) > 2 {
		return fmt.Errorf("expected row or column, and dense")
	}
	dir, dense := 0, 0
	for _, c := range v {
		switch {
		case isWord(c, "row", "column"):
			dir++
		case isWord(c, "dense"):
			dense++
		default:
			return fmt.Errorf("expected row, column or dense, found %q", c.String())
		}
	}
	if dir > 1 || dense > 1 {
		return fmt.Errorf("expected row or column, and dense")
	}
	return nil
}

func checkTransformOrigin(v []Component) error {
	if len(v) == 3 {
		if err := length(v[2]); err != nil {
			return fmt.Errorf("transform-origin's third value is a length: %w", err)
		}
		v = v[:2]
	}
	return checkOriginXY(v)
}

func checkOriginXY(v []Component) error {
	if len(v) < 1 || len(v) > 2 {
		return fmt.Errorf("an origin takes one or two positions")
	}
	for _, c := range v {
		if err := either(lengthPercent, words(kwLeft, kwCenter, kwRight, kwTop, kwBottom))(c); err != nil {
			return err
		}
	}
	return nil
}

// position is a background-position read into its two axes: each an offset from the start
// edge, or from the end one (right, bottom) when that edge has an offset; keywords alone
// are percentages (left 0%, center 50%, right 100%), as Chrome computes them.
type position struct {
	x, y       Component
	right, bot bool
}

//nolint:gochecknoglobals // fixed values the grammar fills in
var (
	fifty      = Component{Token: Token{Kind: Percentage, Num: 50, Text: "50"}}
	zeroPct    = Component{Token: Token{Kind: Percentage, Num: 0, Text: "0"}}
	hundredPct = Component{Token: Token{Kind: Percentage, Num: 100, Text: "100"}}
)

func checkPosition(v []Component) error {
	_, err := parsePosition(v)
	return err
}

// checkPlace checks CSS's <position>: a <bg-position> but for three values, which only
// the layers of a background and of a mask take.
func checkPlace(v []Component) error {
	if len(v) == 3 {
		return errThreeValues
	}

	return checkPosition(v)
}

// parsePosition reads CSS's <bg-position>: one or two values (keywords or lengths), or
// three or four as edges with offsets ("right 6px center", "left 10% bottom 2px").
func parsePosition(v []Component) (position, error) {
	var p position
	var err error
	switch len(v) {
	case 1:
		p.x, p.y = fifty, fifty
		switch {
		case isYEdge(v[0]):
			err = p.set('y', v[0], nil)
		case isEdge(v[0]):
			err = p.set('x', v[0], nil)
		default:
			p.x, err = v[0], lengthPercent(v[0])
		}
	case 2:
		err = p.pair(v[0], v[1])
	case 3, 4:
		err = p.edges(v)
	default:
		err = fmt.Errorf("background-position takes 1 to 4 values")
	}
	return p, err
}

func isXEdge(c Component) bool { return isWord(c, kwLeft, kwRight) }
func isYEdge(c Component) bool { return isWord(c, kwTop, kwBottom) }
func isEdge(c Component) bool  { return isXEdge(c) || isYEdge(c) || isWord(c, kwCenter) }

// set places p on axis by the keyword kw, offset by off from that edge.
func (p *position) set(axis byte, kw Component, off *Component) error {
	end := isWord(kw, kwRight, kwBottom)
	o := zeroPct
	switch {
	case isWord(kw, kwCenter):
		if off != nil {
			return fmt.Errorf("center takes no offset")
		}
		o = fifty
	case off != nil:
		o = *off
	case end:
		o, end = hundredPct, false
	}
	if axis == 'x' {
		p.x, p.right = o, end
	} else {
		p.y, p.bot = o, end
	}
	return nil
}

// pair reads a two-value position, each a keyword or an offset.
func (p *position) pair(a, b Component) error {
	areWords := isEdge(a) && isEdge(b)
	if areWords && (isYEdge(a) || isXEdge(b)) {
		a, b = b, a
	}
	if isYEdge(a) || isXEdge(b) {
		return fmt.Errorf("a position goes across, then down")
	}
	for i, c := range []Component{a, b} {
		axis := byte('x' + i)
		if isEdge(c) {
			if err := p.set(axis, c, nil); err != nil {
				return err
			}
			continue
		}
		if err := lengthPercent(c); err != nil {
			return err
		}
		if axis == 'x' {
			p.x = c
		} else {
			p.y = c
		}
	}
	return nil
}

// edges reads a three- or four-value position: edges, each with an
// optional offset.
func (p *position) edges(v []Component) error {
	var groups [][2]*Component
	for i := 0; i < len(v); i++ {
		if !isEdge(v[i]) {
			return fmt.Errorf("with 3 or 4 values, background-position is edges with offsets")
		}
		g := [2]*Component{&v[i], nil}
		if i+1 < len(v) && !isEdge(v[i+1]) {
			g[1] = &v[i+1]
			if err := lengthPercent(v[i+1]); err != nil {
				return err
			}
			i++
		}
		groups = append(groups, g)
	}
	if len(groups) != 2 {
		return fmt.Errorf("bad background-position")
	}
	a, b := groups[0], groups[1]
	if isYEdge(*a[0]) || isXEdge(*b[0]) {
		a, b = b, a
	}
	if isYEdge(*a[0]) || isXEdge(*b[0]) {
		return fmt.Errorf("bad background-position")
	}
	if err := p.set('x', *a[0], a[1]); err != nil {
		return err
	}
	return p.set('y', *b[0], b[1])
}

// checkTextShadow is text-shadow: none, or shadows of two or three lengths
// and a colour.
func checkTextShadow(v []Component) error {
	if len(v) == 1 && isWord(v[0], kwNone) {
		return nil
	}
	return commaList(func(part []Component) error {
		lengths, colors, last := 0, 0, -1
		for i, c := range part {
			switch {
			case length(c) == nil:
				if last >= 0 && last != i-1 {
					return fmt.Errorf("a text shadow's lengths go together")
				}
				last = i
				lengths++
			case colorTerm(c) == nil:
				colors++
			default:
				return fmt.Errorf("bad text shadow part %q", c.String())
			}
		}
		if lengths < 2 || lengths > 3 || colors > 1 {
			return fmt.Errorf("a text shadow is <x> <y> <blur>? <colour>?")
		}
		return nil
	})(v)
}

// checkTiling is a layer of background-repeat: one word, or one for
// across and one for down.
func checkTiling(v []Component) error {
	if across, down, ok := pair(v); ok {
		return cmp.Or(repeatAxis(across), repeatAxis(down))
	}
	return single(words("repeat", "no-repeat", "repeat-x", "repeat-y", "space", "round"))(v)
}

func repeatAxis(c Component) error { return words("repeat", "no-repeat", "space", "round")(c) }

func backgroundBox(c Component) error { return words("border-box", "padding-box", "content-box")(c) }

// maskBox is a box a mask is placed or shown in: a background's, or an
// SVG shape's.
func maskBox(c Component) error {
	return words("border-box", "padding-box", "content-box", "fill-box", "stroke-box", "view-box")(c)
}

// pair is v's two components when it has just two.
func pair(v []Component) (Component, Component, bool) {
	if len(v) != 2 {
		return Component{}, Component{}, false
	}
	return v[0], v[1], true
}

// anchored reports whether d holds an anchor function flags don't allow.
func anchored(d Dim, flags int) bool {
	anchor, size := d.Anchors()
	return anchor && flags&allowAnchor == 0 || size && flags&allowAnchorSize == 0
}

// filterURL is the address of a url() in a filter list.
func filterURL(c Component) (string, bool) {
	switch {
	case c.Kind == URL:
		return strings.TrimSpace(c.Text), true
	case c.Kind == Function && strings.EqualFold(c.Text, "url"):
		if a := items(c.Args); len(a) == 1 && a[0].Kind == String {
			return strings.TrimSpace(a[0].Text), true
		}
		return "", true
	}
	return "", false
}
