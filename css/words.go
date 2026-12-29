package css

import (
	"maps"

	"github.com/lantervale/ember/internal/computed"
)

// The words of the language and the values they stand for: the tables the
// readers, the writers and the property table look a keyword up in.

// colored are the longhands whose values take colours, where a system
// colour's name and light-dark() are resolved in the element's scheme: by
// the longhand itself where it is described (the colour longhands), by a
// rewrite of the value before it is set where it is not.
//
//nolint:gochecknoglobals,goconst // a fixed set
var colored = map[string]bool{
	"color": true, "background-color": true, "background-image": true, "border-top-color": true,
	"border-right-color": true, "border-bottom-color": true, "border-left-color": true, "border-image-source": true,
	"outline-color": true, "text-decoration-color": true, computed.PropColumnRuleColor: true,
	computed.PropRowRuleColor: true,
	"accent-color":            true, computed.PropEmphasisColor: true,
	"caret-color": true, "box-shadow": true, "text-shadow": true, "mask-image": true, "filter": true,
	computed.PropFill: true, computed.PropStroke: true,
	"backdrop-filter": true, "-webkit-text-stroke-color": true, "-webkit-text-fill-color": true,
}

// clampOf is a line-clamp's count, 0 for none.
func clampOf(v []Component) int {
	if v[0].Kind == Number {
		return int(v[0].Num)
	}
	return 0
}

//nolint:gochecknoglobals // lookup table
var appearances = func() map[string]computed.Appearance {
	m := map[string]computed.Appearance{}
	for a, name := range computed.AppearanceNames {
		m[name] = computed.Appearance(a)
	}
	return m
}()

//nolint:gochecknoglobals,goconst // lookup table
var resizes = map[string]computed.Resize{
	"none":       computed.ResizeNone,
	kwBoth:       computed.ResizeBoth,
	"horizontal": computed.ResizeHorizontal,
	"vertical":   computed.ResizeVertical,
	"block":      computed.ResizeBlock,
	"inline":     computed.ResizeInline,
	// Chrome computes auto as both, on any box
	"auto": computed.ResizeBoth,
}

var _ = writes("resize", func(s *computed.Computed) string { return resizeDeclared(s.Resize) }, always)

// resizeDeclared writes a resize as declared: both, not the auto that is the same.
func resizeDeclared(resize computed.Resize) string {
	if resize == computed.ResizeBoth {
		return kwBoth
	}

	return keywordWriter(resizes)(resize)
}

//nolint:gochecknoglobals // lookup table
var verticalAligns = map[string]computed.VerticalAlign{
	kwBaseline: computed.AlignBaselineText, kwSub: computed.AlignSub, kwSuper: computed.AlignSuper,
	"text-top": computed.AlignTextTop, "text-bottom": computed.AlignTextBottom, kwMiddle: computed.AlignMiddle,
	kwTop: computed.AlignTop, kwBottom: computed.AlignBottom, "-webkit-baseline-middle": computed.AlignBaselineMiddle,
}

//nolint:gochecknoglobals,goconst // lookup tables
var (
	alignWords4 = map[string]computed.Align{
		"normal": computed.AlignNormal, "auto": computed.AlignAuto, "stretch": computed.AlignStretch,
		"start": computed.AlignStart, "end": computed.AlignEnd, "flex-start": computed.AlignFlexStart,
		"flex-end": computed.AlignFlexEnd, "flow-start": computed.AlignFlexStart, "flow-end": computed.AlignFlexEnd,
		"center": computed.AlignCenter, "baseline": computed.AlignBaseline,
		"space-between": computed.AlignSpaceBetween, "space-around": computed.AlignSpaceAround,
		"space-evenly": computed.AlignSpaceEvenly, "self-start": computed.AlignStart, "self-end": computed.AlignEnd,
		"left": computed.AlignStart, "right": computed.AlignEnd, "legacy": computed.AlignNormal,
		"anchor-center": computed.AlignAnchorCenter,
	}
	borderStyles = map[string]computed.BorderStyle{
		"none": computed.BorderNone, "hidden": computed.BorderNone, "solid": computed.BorderSolid,
		"dashed": computed.BorderDashed, "dotted": computed.BorderDotted,
		"inset": computed.BorderInset, "outset": computed.BorderOutset,
		"groove": computed.BorderGroove, "ridge": computed.BorderRidge, "double": computed.BorderDouble,
	}
	outlineStyles = func() map[string]computed.BorderStyle {
		m := maps.Clone(borderStyles)
		m["auto"] = computed.BorderAuto
		delete(m, kwHidden)
		return m
	}()
	overflows = map[string]computed.Overflow{
		"visible": computed.Visible, "hidden": computed.Hidden, "clip": computed.Clip,
		"scroll": computed.Scroll, "auto": computed.OverflowAuto,
	}
)

// breaks has every word the grammar accepts: the page words break nothing
// here, where columns are the only fragmentation, and read as auto.
//
//nolint:gochecknoglobals,goconst // a keyword table
var breaks = map[string]computed.Break{
	"avoid": computed.BreakAvoid, "avoid-column": computed.BreakAvoid, "column": computed.BreakColumn,
	"auto": computed.BreakAuto, "avoid-page": computed.BreakAuto, "page": computed.BreakAuto,
	"left": computed.BreakAuto, "right": computed.BreakAuto, "always": computed.BreakAuto,
}

//nolint:gochecknoglobals // lookup table
var unicodeBidis = map[string]computed.UnicodeBidi{"normal": computed.BidiNormal, "embed": computed.BidiEmbed,
	"isolate": computed.BidiIsolate, "bidi-override": computed.BidiOverride,
	"isolate-override": computed.BidiIsolateOverride,
	"plaintext":        computed.BidiPlaintext}

// fontKeywords are font-size's keywords, Font.Keyword counting from 1; the
// engine has their sizes (fontSizes).
//
//nolint:gochecknoglobals // lookup table
var fontKeywords = []string{"xx-small", "x-small", "small", "medium", "large", "x-large", "xx-large", "xxx-large"}

//nolint:gochecknoglobals // lookup table
var blendModes = map[string]computed.BlendMode{
	"normal": computed.BlendNormal, "multiply": computed.BlendMultiply, "screen": computed.BlendScreen,
	"overlay": computed.BlendOverlay, "darken": computed.BlendDarken, "lighten": computed.BlendLighten,
	"color-dodge": computed.BlendColorDodge, "color-burn": computed.BlendColorBurn, "hard-light": computed.BlendHardLight,
	"soft-light": computed.BlendSoftLight, "difference": computed.BlendDifference, "exclusion": computed.BlendExclusion,
	"hue": computed.BlendHue, "saturation": computed.BlendSaturation, "color": computed.BlendColor,
	"luminosity": computed.BlendLuminosity, "plus-lighter": computed.BlendPlusLighter,
}

//nolint:gochecknoglobals // lookup table
var filterKinds = map[string]computed.FilterKind{
	"blur": computed.Blur, "brightness": computed.Brightness, "contrast": computed.Contrast,
	"grayscale":  computed.Grayscale,
	"hue-rotate": computed.HueRotate, "invert": computed.Invert, computed.PropOpacity: computed.OpacityFilter,
	"saturate": computed.Saturate,
	"sepia":    computed.Sepia, "drop-shadow": computed.DropShadow,
}

//nolint:gochecknoglobals // lookup tables
var (
	directions   = map[string]computed.Direction{"ltr": computed.LTR, "rtl": computed.RTL}
	writingModes = map[string]computed.WritingMode{"horizontal-tb": computed.HorizontalTB,
		"vertical-rl": computed.VerticalRL,
		"vertical-lr": computed.VerticalLR, "sideways-rl": computed.SidewaysRL, "sideways-lr": computed.SidewaysLR,
		"lr": computed.HorizontalTB, "lr-tb": computed.HorizontalTB, "rl": computed.HorizontalTB,
		"rl-tb": computed.HorizontalTB,
		"tb":    computed.VerticalRL, "tb-rl": computed.VerticalRL}
)
