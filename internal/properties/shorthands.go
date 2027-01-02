package properties

import (
	"strings"

	"github.com/lantervale/ember/internal/computed"
)

// Shorthands lists each shorthand's longhands, in the order CSS gives them.
//
//nolint:gochecknoglobals,goconst // the shorthands' table
var Shorthands = map[string][]string{
	"margin":        {"margin-top", "margin-right", "margin-bottom", "margin-left"},
	"padding":       {"padding-top", "padding-right", "padding-bottom", "padding-left"},
	"inset":         {"top", "right", "bottom", "left"},
	"margin-inline": {"margin-left", "margin-right"}, "margin-block": {"margin-top", "margin-bottom"},
	"padding-inline": {"padding-left", "padding-right"}, "padding-block": {"padding-top", "padding-bottom"},
	"inset-inline": {"left", "right"}, "inset-block": {"top", "bottom"},
	"border-width":  {"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"},
	"border-style":  {"border-top-style", "border-right-style", "border-bottom-style", "border-left-style"},
	"border-color":  {"border-top-color", "border-right-color", "border-bottom-color", "border-left-color"},
	"border-top":    {"border-top-width", "border-top-style", "border-top-color"},
	"border-right":  {"border-right-width", "border-right-style", "border-right-color"},
	"border-bottom": {"border-bottom-width", "border-bottom-style", "border-bottom-color"},
	"border-left":   {"border-left-width", "border-left-style", "border-left-color"},
	"border-inline": {"border-left-width", "border-left-style", "border-left-color", "border-right-width",
		"border-right-style", "border-right-color"},
	"border-block": {"border-top-width", "border-top-style", "border-top-color", "border-bottom-width",
		"border-bottom-style", "border-bottom-color"},
	"border-inline-width": {"border-left-width", "border-right-width"},
	"border-inline-style": {"border-left-style", "border-right-style"},
	"border-inline-color": {"border-left-color", "border-right-color"},
	"border-block-width":  {"border-top-width", "border-bottom-width"},
	"border-block-style":  {"border-top-style", "border-bottom-style"},
	"border-block-color":  {"border-top-color", "border-bottom-color"},
	"border": {"border-top-width", "border-right-width", "border-bottom-width", "border-left-width", "border-top-style",
		"border-right-style", "border-bottom-style", "border-left-style", "border-top-color", "border-right-color",
		"border-bottom-color", "border-left-color", "border-image-source", "border-image-slice", "border-image-width",
		"border-image-outset", "border-image-repeat"},
	"corner-shape": {"corner-top-left-shape", "corner-top-right-shape", "corner-bottom-right-shape",
		"corner-bottom-left-shape"},
	computed.ShortCornerTopShape:         {"corner-top-left-shape", "corner-top-right-shape"},
	computed.ShortCornerRightShape:       {"corner-top-right-shape", "corner-bottom-right-shape"},
	computed.ShortCornerBottomShape:      {"corner-bottom-left-shape", "corner-bottom-right-shape"},
	computed.ShortCornerLeftShape:        {"corner-top-left-shape", "corner-bottom-left-shape"},
	computed.ShortCornerBlockStartShape:  {"corner-top-left-shape", "corner-top-right-shape"},
	computed.ShortCornerBlockEndShape:    {"corner-bottom-left-shape", "corner-bottom-right-shape"},
	computed.ShortCornerInlineStartShape: {"corner-top-left-shape", "corner-bottom-left-shape"},
	computed.ShortCornerInlineEndShape:   {"corner-top-right-shape", "corner-bottom-right-shape"},
	"corner": {
		"border-top-left-radius", "border-top-right-radius", "border-bottom-right-radius", "border-bottom-left-radius",
		"corner-top-left-shape", "corner-top-right-shape", "corner-bottom-right-shape", "corner-bottom-left-shape",
	},
	"corner-top-left":     {"border-top-left-radius", "corner-top-left-shape"},
	"corner-top-right":    {"border-top-right-radius", "corner-top-right-shape"},
	"corner-bottom-right": {"border-bottom-right-radius", "corner-bottom-right-shape"},
	"corner-bottom-left":  {"border-bottom-left-radius", "corner-bottom-left-shape"},
	"corner-top": {
		"border-top-left-radius", "border-top-right-radius",
		"corner-top-left-shape", "corner-top-right-shape",
	},
	"corner-right": {
		"border-top-right-radius", "border-bottom-right-radius",
		"corner-top-right-shape", "corner-bottom-right-shape",
	},
	"corner-bottom": {
		"border-bottom-left-radius", "border-bottom-right-radius",
		"corner-bottom-left-shape", "corner-bottom-right-shape",
	},
	"corner-left": {
		"border-top-left-radius", "border-bottom-left-radius",
		"corner-top-left-shape", "corner-bottom-left-shape",
	},
	"corner-block-start": {
		"border-top-left-radius", "border-top-right-radius",
		"corner-top-left-shape", "corner-top-right-shape",
	},
	"corner-block-end": {
		"border-bottom-left-radius", "border-bottom-right-radius",
		"corner-bottom-left-shape", "corner-bottom-right-shape",
	},
	"corner-inline-start": {
		"border-top-left-radius", "border-bottom-left-radius",
		"corner-top-left-shape", "corner-bottom-left-shape",
	},
	"corner-inline-end": {
		"border-top-right-radius", "border-bottom-right-radius",
		"corner-top-right-shape", "corner-bottom-right-shape",
	},
	"border-radius": {"border-top-left-radius", "border-top-right-radius", "border-bottom-right-radius",
		"border-bottom-left-radius"},
	"border-image": {"border-image-source", "border-image-slice", "border-image-width", "border-image-outset",
		"border-image-repeat"},
	computed.ShortGap: {"row-gap", "column-gap"},
	"flex":            {"flex-grow", "flex-shrink", "flex-basis"},
	"flex-flow":       {"flex-direction", computed.PropFlexWrap},
	"place-items":     {computed.PropAlignItems, "justify-items"},
	"place-content":   {"align-content", computed.PropJustifyContent},
	"place-self":      {"align-self", "justify-self"},
	"grid-column":     {"grid-column-start", "grid-column-end"},
	"grid-row":        {"grid-row-start", "grid-row-end"},
	"grid-area":       {"grid-row-start", "grid-column-start", "grid-row-end", "grid-column-end"},
	"grid-template":   {"grid-template-rows", "grid-template-columns", "grid-template-areas"},
	"overflow":        {"overflow-x", "overflow-y"},
	"outline":         {"outline-color", "outline-style", computed.PropOutlineWidth},
	"columns":         {"column-width", computed.PropColumnCount, "column-height", "column-wrap"},
	"column-rule-inset": {"column-rule-inset-cap-start", "column-rule-inset-cap-end",
		"column-rule-inset-junction-start", "column-rule-inset-junction-end"},
	"column-rule-inset-cap":      {"column-rule-inset-cap-start", "column-rule-inset-cap-end"},
	"column-rule-inset-junction": {"column-rule-inset-junction-start", "column-rule-inset-junction-end"},
	"column-rule-inset-start":    {"column-rule-inset-cap-start", "column-rule-inset-junction-start"},
	"column-rule-inset-end":      {"column-rule-inset-cap-end", "column-rule-inset-junction-end"},
	"row-rule-inset": {"row-rule-inset-cap-start", "row-rule-inset-cap-end",
		"row-rule-inset-junction-start", "row-rule-inset-junction-end"},
	"row-rule-inset-cap":      {"row-rule-inset-cap-start", "row-rule-inset-cap-end"},
	"row-rule-inset-junction": {"row-rule-inset-junction-start", "row-rule-inset-junction-end"},
	"row-rule-inset-start":    {"row-rule-inset-cap-start", "row-rule-inset-junction-start"},
	"row-rule-inset-end":      {"row-rule-inset-cap-end", "row-rule-inset-junction-end"},
	"rule-inset": {"column-rule-inset-cap-start", "column-rule-inset-cap-end",
		"column-rule-inset-junction-start", "column-rule-inset-junction-end", "row-rule-inset-cap-start",
		"row-rule-inset-cap-end", "row-rule-inset-junction-start", "row-rule-inset-junction-end"},
	"rule-inset-cap": {"column-rule-inset-cap-start", "column-rule-inset-cap-end", "row-rule-inset-cap-start",
		"row-rule-inset-cap-end"},
	"rule-inset-junction": {"column-rule-inset-junction-start", "column-rule-inset-junction-end",
		"row-rule-inset-junction-start", "row-rule-inset-junction-end"},
	"rule-inset-start": {"column-rule-inset-cap-start", "column-rule-inset-junction-start",
		"row-rule-inset-cap-start", "row-rule-inset-junction-start"},
	"rule-inset-end": {"column-rule-inset-cap-end", "column-rule-inset-junction-end", "row-rule-inset-cap-end",
		"row-rule-inset-junction-end"},
	"white-space":  {"white-space-collapse", "text-wrap-mode", computed.PropWhiteSpaceTrim},
	"text-wrap":    {"text-wrap-mode", "text-wrap-style"},
	"text-box":     {"text-box-trim", "text-box-edge"},
	"container":    {"container-name", "container-type"},
	"position-try": {"position-try-order", "position-try-fallbacks"},
	"column-rule":  {computed.PropColumnRuleWidth, "column-rule-style", "column-rule-color"},
	"row-rule":     {computed.PropRowRuleWidth, "row-rule-style", "row-rule-color"},
	"rule": {computed.PropColumnRuleWidth, "column-rule-style", "column-rule-color",
		computed.PropRowRuleWidth, "row-rule-style", "row-rule-color"},
	"rule-width":            {computed.PropColumnRuleWidth, computed.PropRowRuleWidth},
	"rule-style":            {"column-rule-style", "row-rule-style"},
	"rule-color":            {"column-rule-color", "row-rule-color"},
	"rule-break":            {"column-rule-break", "row-rule-break"},
	"rule-visibility-items": {"column-rule-visibility-items", "row-rule-visibility-items"},
	computed.ShortStroke:    {"-webkit-text-stroke-width", "-webkit-text-stroke-color"},
	"grid": {"grid-template-rows", "grid-template-columns", "grid-template-areas", "grid-auto-rows", "grid-auto-columns",
		"grid-auto-flow"},
	computed.ShortBackgroundPosition: {computed.PropBackgroundPositionX, computed.PropBackgroundPositionY},
	"background": {
		"background-color", "background-image", computed.PropBackgroundRepeat, computed.PropBackgroundPositionX,
		computed.PropBackgroundPositionY, computed.PropBackgroundSize, computed.PropBackgroundAttachment,
		computed.PropBackgroundOrigin, computed.PropBackgroundClip,
	},
	computed.PropMaskPosition: {computed.PropMaskPositionX, computed.PropMaskPositionY},
	computed.ShortMaskBox: {
		computed.PropMaskBoxSource, computed.PropMaskBoxSlice, computed.PropMaskBoxWidth, computed.PropMaskBoxOutset,
		computed.PropMaskBoxRepeat,
	},
	"mask": {
		"mask-image", computed.PropMaskPositionX, computed.PropMaskPositionY, computed.PropMaskSize,
		computed.PropMaskRepeat, computed.PropMaskOrigin, computed.PropMaskClip, "mask-composite",
		computed.PropMaskMode,
	},
	"list-style": {"list-style-position", "list-style-image", computed.PropListStyleType},
	"scroll-padding": {"scroll-padding-top", "scroll-padding-right", "scroll-padding-bottom",
		"scroll-padding-left"},
	"scroll-margin": {
		"scroll-margin-top", "scroll-margin-right", "scroll-margin-bottom", "scroll-margin-left",
	},
	computed.ShortScrollPaddingInline: {"scroll-padding-left", "scroll-padding-right"},
	"scroll-padding-block":            {"scroll-padding-top", "scroll-padding-bottom"},
	computed.ShortScrollMarginInline:  {"scroll-margin-left", "scroll-margin-right"},
	"scroll-margin-block":             {"scroll-margin-top", "scroll-margin-bottom"},
	"overscroll-behavior":             {computed.PropOverscrollX, computed.PropOverscrollY},
	computed.ShortContainIntrinsic:    {computed.PropContainIntrinsicWidth, computed.PropContainIntrinsicHeight},
	"font": {
		"font-style", "font-weight", "font-stretch", "font-size", "line-height", "font-family", computed.PropCaps,
		computed.PropLigatures, computed.PropNumeric, computed.PropEastAsian, computed.PropAlternates,
		computed.PropPosition, computed.PropEmoji, computed.PropFeatures, computed.PropKerning, computed.PropOpticalSizing,
	},
	computed.ShortVariant: computed.VariantLonghands,
	"transition": {"transition-property", "transition-duration", "transition-timing-function", "transition-delay",
		"transition-behavior"},
	"animation": {"animation-duration", "animation-timing-function", "animation-delay", "animation-iteration-count",
		"animation-direction", "animation-fill-mode", "animation-play-state", "animation-name"},

	computed.ShortEmphasis: {computed.PropEmphasisStyle, computed.PropEmphasisColor},
	computed.ShortSynthesis: {
		computed.PropSynthWeight, computed.PropSynthStyle, computed.PropSynthSmallCaps, computed.PropSynthPosition,
	},
	"text-decoration": {"text-decoration-line", "text-decoration-style", "text-decoration-color",
		"text-decoration-thickness"},
}

// All sets every property but direction, unicode-bidi and the custom ones, to a keyword of
// the cascade alone. It is apart from Shorthands, whose others are written back from their
// longhands and split a value between them.
const All = "all"

// SetByAll reports whether all sets the longhand name, which a custom property's is not.
func SetByAll(name string) bool {
	if strings.HasPrefix(name, "--") {
		return false
	}

	return name != computed.PropDirection && name != "unicode-bidi" //nolint:goconst // the tables name it too
}

//nolint:gochecknoglobals // derived from the properties
var longhandsOfAll = func() []string {
	held := make([]string, 0, len(Order))
	for _, name := range Order {
		if SetByAll(name) {
			held = append(held, name)
		}
	}

	return held
}()

// SetAtOnce are the longhands of a shorthand, all among them; false for a longhand.
func SetAtOnce(name string) ([]string, bool) {
	if name == All {
		return longhandsOfAll, true
	}
	long, ok := Shorthands[name]

	return long, ok
}

// Longhands are the longhands name sets: a shorthand's, else name alone.
func Longhands(name string) []string {
	long, ok := SetAtOnce(name)
	if ok {
		return long
	}

	return []string{name}
}
