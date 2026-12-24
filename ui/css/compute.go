package css

import (
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/internal/values"
)

// leading are the longhands the others read, in the order they are
// applied before them: writing-mode and direction, the sides the logical
// ones stand on, color-scheme, which resolves the colours, the
// font's family, style and weight, which its own units measure, then
// font-size (em), line-height (lh) and color (currentcolor).
//
//nolint:gochecknoglobals,goconst // a fixed list
var leading = []string{
	propWritingMode, propDirection, propColorScheme, "font-family", "font-style", "font-weight", "font-stretch",
	propFontSize, "line-height", "color",
}

// colored are the longhands whose values take colours, where a system
// colour's name and light-dark() are resolved in the element's scheme: by
// the longhand itself where it is described (the colour longhands), by a
// rewrite of the value before it is set where it is not.
//
//nolint:gochecknoglobals,goconst // a fixed set
var colored = map[string]bool{
	"color": true, "background-color": true, "background-image": true, "border-top-color": true,
	"border-right-color": true, "border-bottom-color": true, "border-left-color": true, "border-image-source": true,
	"outline-color": true, "text-decoration-color": true, "column-rule-color": true, "row-rule-color": true,
	"accent-color": true, propEmphasisColor: true,
	"caret-color": true, "box-shadow": true, "text-shadow": true, "mask-image": true, "filter": true,
	"backdrop-filter": true, "-webkit-text-stroke-color": true, "-webkit-text-fill-color": true,
}

//nolint:gochecknoglobals // a fixed value every element shares
var canvasText = []Component{word("canvastext")}

// order puts the leading longhands first, then the rest.
//
//nolint:gochecknoglobals // derived from the properties
var order, orderIndex = func() ([]string, map[string]int) {
	names := make([]string, 0, len(properties))
	for n := range properties {
		if !slices.Contains(leading, n) {
			names = append(names, n)
		}
	}
	slices.Sort(names)
	names = append(slices.Clone(leading), names...)
	index := make(map[string]int, len(names))
	for i, n := range names {
		index[n] = i
	}
	return names, index
}()

// longhand is one of order's longhands with what every element's
// computation reads of it, looked up once: how it is set and inherited,
// whether it is inherited, and whether its initial value is currentcolor.
type longhand struct {
	name               string
	prop               prop
	inherited, current bool
	// initial is the initial value as the longhand reads it, for one that
	// computes to the element's own: currentcolor, or color's canvastext, which
	// is of the element's scheme. nil for the others.
	initial any
}

// longhands are order's, in its order.
//
//nolint:gochecknoglobals // derived from the properties
var longhands = func() []longhand {
	out := make([]longhand, len(order))
	for i, name := range order {
		p := properties[name]
		out[i] = longhand{
			name:      name,
			prop:      props[name],
			inherited: p.inherited,
			current:   p.initial == kwCurrentColor,
		}
		out[i].initial = initialOnElement(out[i])
	}
	return out
}()

// initialOnElement is the initial value l reads, for a longhand whose initial
// value the element decides; nil for the others.
func initialOnElement(l longhand) any {
	word := currentColor
	switch {
	case l.name == propColor:
		word = canvasText
	case !l.current:
		return nil
	}
	specified, _ := l.prop.read(word)

	return specified
}

//nolint:gochecknoglobals // a fixed value every element shares
var currentColor = []Component{word(kwCurrentColor)}

// clampOf is a line-clamp's count, 0 for none.
func clampOf(v []Component) int {
	if v[0].Kind == Number {
		return int(v[0].Num)
	}
	return 0
}

// prop is how one longhand is set from its value, copied when inherited,
// and animated.
type prop struct {
	inherit func(dst, src *computed.Computed)
	anim    anim
	// read is the specified value v reads as, behind an interface, and
	// whether it read; place resolves and stores a value read.
	read  func(v []Component) (any, bool)
	place func(x *ctx, s any)
	// write is a specified value as a declaration says it, "" for one with no
	// text; nil for a longhand that writes none.
	write func(specified any) string
	// late is the late value of a declaration read through variables, made
	// at parse (late.go), and settle what it settles to on the element: the
	// specified value to place, or the keyword of the cascade; false where
	// it is invalid there. Both are nil until the longhand settles late
	// values itself (lateProp).
	late   func(name, written string, v []Component) any
	settle func(x *ctx, late any) (any, rules.Keyword, bool)
}

// expansions are the longhands a shorthand's text gave, by the shorthand.
type expansions map[*Declaration]map[string][]Component

// readAndPlace computes the longhand from the tokens of a value, for one read
// on each element: it takes what they read as whether they read or not, since
// the grammar's check keeps a value that reads as nothing from the table.
func (p prop) readAndPlace(x *ctx, v []Component) {
	specified, _ := p.read(v)
	p.place(x, specified)
}

// painted has p interpolate in Shown alone.
func (p prop) painted() prop {
	p.anim.kind = painted
	return p
}

func keyword[T comparable](get func(*computed.Computed) *T, m map[string]T) prop {
	return describedKeyword(get).lateProp(keywords(m))
}

// lengthField is a length longhand of the table, settled late on the element
// where its value is read through variables (late.go), as width is.
func lengthField(get func(*computed.Computed) *computed.Length, how interp[computed.Length]) prop {
	return describedLength(get, how).lateProp(lengthLanguage())
}

// gapField is row-gap or column-gap: a length, or normal, which reads as auto.
func gapField(get func(*computed.Computed) *computed.Length) prop {
	return writtenBy(lengthField(get, sizeLength), gapDeclared)
}

// colorField is a colour longhand of the table, settled late on the element
// where its value is read through variables (late.go), as width is.
func colorField(get func(*computed.Computed) *color.Color, how interp[color.Color]) prop {
	return describedColor(get, how).lateProp(colourLanguage(false))
}

// currentField is a colour that may be currentColor, marked by f: two
// currentColors are the same value, whatever colour each stands for.
func currentField(f computed.CurrentColorFields, get func(*computed.Computed) *color.Color) prop {
	return describedCurrentColor(f, get).lateProp(colourLanguage(false))
}

// currentColorMoving is how a colour that may be currentColor, marked by
// f, moves: interpolated, two currentColors equal.
func currentColorMoving(f computed.CurrentColorFields, get func(*computed.Computed) *color.Color) anim {
	return anim{kind: interpolated, current: f,
		lerp: func(dst, a, b *computed.Computed, t float32) bool {
			*get(dst) = lerpColor(*get(a), *get(b), t)
			dst.CurrentColor &^= f
			return true
		},
		equal: func(a, b *computed.Computed) bool {
			ca, cb := a.CurrentColor&f != 0, b.CurrentColor&f != 0
			return ca == cb && (ca || *get(a) == *get(b))
		},
		add: func(dst, a, b *computed.Computed, _ bool) bool {
			*get(dst) = addColor(*get(a), *get(b))
			dst.CurrentColor &^= f
			return true
		},
	}
}

//nolint:gochecknoglobals // lookup table
var appearances = func() map[string]computed.Appearance {
	m := map[string]computed.Appearance{}
	for a, name := range computed.AppearanceNames {
		m[name] = computed.Appearance(a)
	}
	return m
}()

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

//nolint:gochecknoglobals // lookup tables
var (
	directions   = map[string]computed.Direction{"ltr": computed.LTR, "rtl": computed.RTL}
	writingModes = map[string]computed.WritingMode{"horizontal-tb": computed.HorizontalTB,
		"vertical-rl": computed.VerticalRL,
		"vertical-lr": computed.VerticalLR, "sideways-rl": computed.SidewaysRL, "sideways-lr": computed.SidewaysLR,
		"lr": computed.HorizontalTB, "lr-tb": computed.HorizontalTB, "rl": computed.HorizontalTB,
		"rl-tb": computed.HorizontalTB,
		"tb":    computed.VerticalRL, "tb-rl": computed.VerticalRL}
	unicodeBidis = map[string]computed.UnicodeBidi{"normal": computed.BidiNormal, "embed": computed.BidiEmbed,
		"isolate": computed.BidiIsolate, "bidi-override": computed.BidiOverride,
		"isolate-override": computed.BidiIsolateOverride,
		"plaintext":        computed.BidiPlaintext}
)

// sidedWord is the keyword word of m, inline-start and inline-end the left or
// the right side as the element's direction has them.
func sidedWord[T any](x *ctx, word string, m map[string]T, left, right T) T {
	switch word {
	case "inline-start":
		if x.c.Dir == computed.RTL {
			return right
		}
		return left
	case "inline-end":
		if x.c.Dir == computed.RTL {
			return left
		}
		return right
	}
	return m[word]
}

func sideProps(prefix, suffix string, how interp[computed.Length],
	get func(*computed.Computed) *computed.Sides[computed.Length]) map[string]prop {
	return map[string]prop{
		prefix + kwTop + suffix:    lengthField(func(c *computed.Computed) *computed.Length { return &get(c).Top }, how),
		prefix + kwRight + suffix:  lengthField(func(c *computed.Computed) *computed.Length { return &get(c).Right }, how),
		prefix + kwBottom + suffix: lengthField(func(c *computed.Computed) *computed.Length { return &get(c).Bottom }, how),
		prefix + kwLeft + suffix:   lengthField(func(c *computed.Computed) *computed.Length { return &get(c).Left }, how),
	}
}

//nolint:gochecknoglobals,goconst // the longhands' table
var props = func() map[string]prop {
	m := map[string]prop{
		"display": displayProp(),
		propInitialLetter: plain(func(c *computed.Computed) *computed.InitialLetter { return &c.InitialLetter },
			initialLetterOf, flips[computed.InitialLetter]()),
		"float": writtenBy(
			onElement(
				func(c *computed.Computed) *computed.Float { return &c.Float },
				one(readSide[values.FloatSide]),
				(*ctx).resolveFloat,
				flips[computed.Float](),
			),
			sideDeclared[values.FloatSide],
		),
		"direction":     stillKeyword(func(c *computed.Computed) *computed.Direction { return &c.Dir }, directions),
		propWritingMode: stillKeyword(func(c *computed.Computed) *computed.WritingMode { return &c.Mode }, writingModes),
		"text-orientation": keyword(func(c *computed.Computed) *computed.TextOrientation { return &c.Orientation },
			map[string]computed.TextOrientation{"mixed": computed.OrientMixed, "upright": computed.OrientUpright,
				"sideways": computed.OrientSideways, "sideways-right": computed.OrientSideways}),
		"text-combine-upright": keyword(func(c *computed.Computed) *bool { return &c.Combine },
			map[string]bool{"none": false, "all": true}),
		"unicode-bidi":   stillKeyword(func(c *computed.Computed) *computed.UnicodeBidi { return &c.Bidi }, unicodeBidis),
		"vertical-align": writtenBy(describedVerticalAlign().lateProp(reads(one(readVerticalAlign))), verticalAlignDeclared),
		"clear": writtenBy(
			onElement(
				func(c *computed.Computed) *computed.Clear { return &c.Clear },
				one(readSide[values.ClearSide]),
				(*ctx).resolveClear,
				flips[computed.Clear](),
			),
			sideDeclared[values.ClearSide],
		),
		"container-type": describedContainerType().lateProp(reads(readContainerType)),
		"container-name": plain(func(c *computed.Computed) *[]string { return &c.ContainerNames },
			func(v []Component) []string {
				if isWord(v[0], kwNone) {
					return nil
				}
				names := make([]string, len(v))
				for i, c := range v {
					names[i] = c.Text
				}
				return names
			}, flips[[]string]()),
		"box-sizing": keyword(func(c *computed.Computed) *computed.BoxSizing { return &c.BoxSizing },
			map[string]computed.BoxSizing{"border-box": computed.BorderBox, "content-box": computed.ContentBox}),
		"position": keyword(func(c *computed.Computed) *computed.Position {
			return &c.Position
		}, map[string]computed.Position{
			"static": computed.Static, "relative": computed.Relative, "absolute": computed.Absolute,
			"fixed": computed.FixedPosition, "sticky": computed.Sticky,
		}),
		"width":         widthProp(),
		"height":        sizeProp(func(c *computed.Computed) *computed.Length { return &c.Size.Height }),
		"min-width":     sizeProp(func(c *computed.Computed) *computed.Length { return &c.MinSize.Width }),
		"min-height":    sizeProp(func(c *computed.Computed) *computed.Length { return &c.MinSize.Height }),
		"max-width":     sizeProp(func(c *computed.Computed) *computed.Length { return &c.MaxSize.Width }),
		"max-height":    sizeProp(func(c *computed.Computed) *computed.Length { return &c.MaxSize.Height }),
		propAspectRatio: aspectRatioProp(),
		"overflow-x":    keyword(func(c *computed.Computed) *computed.Overflow { return &c.Overflow.Width }, overflows),
		"overflow-y":    keyword(func(c *computed.Computed) *computed.Overflow { return &c.Overflow.Height }, overflows),
		propZIndex:      describedZIndex().lateProp(reads(one(readZIndex))),

		"flex-direction": keyword(func(c *computed.Computed) *computed.FlexDirection { return &c.OwnFlex().Direction },
			map[string]computed.FlexDirection{"row": computed.Row, "row-reverse": computed.RowReverse,
				"column": computed.Column, "column-reverse": computed.ColumnReverse}),
		propFlexWrap: plain(
			func(c *computed.Computed) *computed.FlexWrap { return &c.OwnFlex().Wrap }, flexWrapOf, flips[computed.FlexWrap]()),
		propFlexLineCount: onElement(func(c *computed.Computed) *int { return &c.OwnFlex().LineCount },
			one(readWhole), (*ctx).resolveLineCount, integers(1)),
		"flex-grow": onElement(func(c *computed.Computed) *float32 { return &c.OwnFlex().Grow },
			one(readNumber), (*ctx).resolveNumber, numbers(0, math.MaxFloat32)),
		"flex-shrink": onElement(func(c *computed.Computed) *float32 { return &c.OwnFlex().Shrink },
			one(readNumber), (*ctx).resolveNumber, numbers(0, math.MaxFloat32)),
		"flex-basis": sizeProp(func(c *computed.Computed) *computed.Length { return &c.OwnFlex().Basis }),
		"row-gap": gapField(func(c *computed.Computed) *computed.Length {
			return &c.OwnFlex().Gap.Height
		}),
		"column-gap": gapField(func(c *computed.Computed) *computed.Length {
			return &c.OwnFlex().Gap.Width
		}),
		propAlignItems:  selfAlignField(func(c *computed.Computed) *computed.Align { return &c.OwnFlex().AlignItems }),
		"align-self":    selfAlignField(func(c *computed.Computed) *computed.Align { return &c.OwnFlex().AlignSelf }),
		"align-content": alignField(func(c *computed.Computed) *computed.Align { return &c.OwnFlex().AlignContent }),
		propJustifyContent: justifyContentField(func(c *computed.Computed) *computed.Align {
			return &c.OwnFlex().JustifyContent
		}),
		"justify-items": selfAlignField(func(c *computed.Computed) *computed.Align { return &c.OwnFlex().JustifyItems }),
		"justify-self":  selfAlignField(func(c *computed.Computed) *computed.Align { return &c.OwnFlex().JustifySelf }),
		propOrder: onElement(func(c *computed.Computed) *int { return &c.OwnFlex().Order },
			one(readWhole), (*ctx).resolveWhole, integers(math.MinInt)),

		propColumnCount: onElement(func(c *computed.Computed) *int { return &c.ColumnCount },
			one(readCount), (*ctx).resolveCount, counts),
		"column-width": lengthField(func(c *computed.Computed) *computed.Length { return &c.ColumnWidth }, sizeLength),
		"column-height": lengthField(func(c *computed.Computed) *computed.Length { return &c.ColumnHeight },
			sizeLength),
		"column-wrap": keyword(func(c *computed.Computed) *computed.ColumnWrap { return &c.ColumnWrap }, columnWraps),
		"column-fill": plain(func(c *computed.Computed) *bool { return &c.ColumnFillAuto },
			func(v []Component) bool { return isWord(v[0], "auto") }, flips[bool]()),
		"column-span": plain(func(c *computed.Computed) *bool { return &c.ColumnSpanAll },
			func(v []Component) bool { return isWord(v[0], kwAll) }, flips[bool]()),
		propColumnRuleWidth: ruleWidthList(columnRuleWidth, columnRuleWidths),
		"column-rule-style": ruleStyle(func(c *computed.Computed) *computed.BorderStyle { return &c.ColumnRuleStyle }),
		"column-rule-color": ruleColourList(computed.ColumnRuleCurrent, columnRuleColor, columnRuleColors),
		propRowRuleWidth:    ruleWidthList(rowRuleWidth, rowRuleWidths),
		"row-rule-style":    ruleStyle(func(c *computed.Computed) *computed.BorderStyle { return &c.RowRuleStyle }),
		"row-rule-color":    ruleColourList(computed.RowRuleCurrent, rowRuleColor, rowRuleColors),
		"column-rule-break": keyword(func(c *computed.Computed) *computed.RuleBreak { return &c.ColumnRuleBreak },
			ruleBreaks),
		"row-rule-break": keyword(func(c *computed.Computed) *computed.RuleBreak { return &c.RowRuleBreak }, ruleBreaks),
		"column-rule-visibility-items": keyword(func(c *computed.Computed) *computed.RuleItems { return &c.ColumnRuleItems },
			ruleItems),
		"row-rule-visibility-items": keyword(func(c *computed.Computed) *computed.RuleItems { return &c.RowRuleItems },
			ruleItems),
		"rule-overlap": plain(func(c *computed.Computed) *bool { return &c.ColumnOverRow },
			func(v []Component) bool { return isWord(v[0], "column-over-row") }, flips[bool]()),
		"break-inside": plain(func(c *computed.Computed) *bool { return &c.BreakInsideAvoid },
			func(v []Component) bool { return isWord(v[0], "avoid", "avoid-column") }, flips[bool]()),
		"break-before": keyword(func(c *computed.Computed) *computed.Break { return &c.BreakBefore }, breaks),
		"break-after":  keyword(func(c *computed.Computed) *computed.Break { return &c.BreakAfter }, breaks),
		"line-clamp":   writtenBy(describedLineClamp().lateProp(reads(readLineClamp)), lineClampDeclared),
		"-webkit-line-clamp": plain(func(c *computed.Computed) *int { return &c.WebkitLineClamp }, clampOf,
			flips[int]()),
		"-webkit-box-orient": plain(func(c *computed.Computed) *bool { return &c.BoxVertical },
			func(v []Component) bool { return isWord(v[0], "vertical", "block-axis") }, flips[bool]()),
		"-webkit-box-pack": keyword(func(c *computed.Computed) *computed.Align { return &c.BoxPack },
			map[string]computed.Align{"start": computed.AlignFlexStart, "end": computed.AlignFlexEnd,
				"center": computed.AlignCenter, kwJustify: computed.AlignSpaceBetween}),
		"-webkit-box-align": keyword(func(c *computed.Computed) *computed.Align { return &c.BoxAlign },
			map[string]computed.Align{"start": computed.AlignFlexStart, "end": computed.AlignFlexEnd,
				"center": computed.AlignCenter, "baseline": computed.AlignBaseline, "stretch": computed.AlignStretch}),
		"-webkit-box-direction": plain(func(c *computed.Computed) *bool { return &c.BoxReverse },
			func(v []Component) bool { return isWord(v[0], "reverse") }, flips[bool]()),
		"-webkit-box-flex": onElement(func(c *computed.Computed) *float32 { return &c.BoxFlex },
			one(readNumber), (*ctx).resolveNumber, numbers(0, math.MaxFloat32)),
		"-webkit-box-ordinal-group": plain(func(c *computed.Computed) *int { return &c.BoxOrdinal },
			func(v []Component) int { return int(v[0].Num) }, integers(1)),
		propOrphans: onElement(func(c *computed.Computed) *int { return &c.Orphans },
			one(readWhole), (*ctx).resolveAtLeastOne, integers(1)),
		propWidows: onElement(func(c *computed.Computed) *int { return &c.Widows },
			one(readWhole), (*ctx).resolveAtLeastOne, integers(1)),

		"grid-template-columns": templateTracks(func(c *computed.Computed) (*[]computed.TrackRepeat, *bool) {
			return &c.OwnGrid().Columns, &c.OwnGrid().Subgrid.Width
		}),
		"grid-template-rows": templateTracks(func(c *computed.Computed) (*[]computed.TrackRepeat, *bool) {
			return &c.OwnGrid().Rows, &c.OwnGrid().Subgrid.Height
		}),
		"grid-template-areas": plain(func(c *computed.Computed) *[]computed.GridArea { return &c.OwnGrid().Areas },
			templateAreas, flips[[]computed.GridArea]()),
		"grid-auto-columns": onElement(
			func(c *computed.Computed) *[]computed.Track { return &c.OwnGrid().AutoColumns },
			readAutoTracks, (*ctx).resolveAutoTracks, flips[[]computed.Track]()),
		"grid-auto-rows": onElement(
			func(c *computed.Computed) *[]computed.Track { return &c.OwnGrid().AutoRows },
			readAutoTracks, (*ctx).resolveAutoTracks, flips[[]computed.Track]()),
		"grid-lanes-direction": plain(func(c *computed.Computed) *computed.LanesDirection { return &c.OwnGrid().Lanes },
			lanesDirectionOf, flips[computed.LanesDirection]()),
		"grid-lanes-pack": plain(func(c *computed.Computed) *bool { return &c.OwnGrid().LanesDense },
			func(v []Component) bool { return isWord(v[0], "dense") }, flips[bool]()),
		"fit-tolerance": onElement(func(c *computed.Computed) *computed.FitTolerance { return &c.OwnGrid().FitTolerance },
			one(readTolerance), (*ctx).resolveTolerance, tolerances),
		"grid-auto-flow": plain(
			func(c *computed.Computed) *computed.GridFlow { return &c.OwnGrid().Flow },
			func(v []Component) computed.GridFlow {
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
			}, flips[computed.GridFlow](),
		),
		"grid-column-start": onElement(func(c *computed.Computed) *computed.GridLine { return &c.OwnGrid().Column[0] },
			readGridLine, (*ctx).resolveGridLine, flips[computed.GridLine]()),
		"grid-column-end": onElement(func(c *computed.Computed) *computed.GridLine { return &c.OwnGrid().Column[1] },
			readGridLine, (*ctx).resolveGridLine, flips[computed.GridLine]()),
		"grid-row-start": onElement(func(c *computed.Computed) *computed.GridLine { return &c.OwnGrid().Row[0] },
			readGridLine, (*ctx).resolveGridLine, flips[computed.GridLine]()),
		"grid-row-end": onElement(func(c *computed.Computed) *computed.GridLine { return &c.OwnGrid().Row[1] },
			readGridLine, (*ctx).resolveGridLine, flips[computed.GridLine]()),

		"font-family": writtenBy(
			plain(
				func(c *computed.Computed) *[]string { return &c.Font.Family },
				familiesOf, flips[[]string](),
			),
			familiesDeclared,
		),
		"font-size": onElement(func(c *computed.Computed) *float32 { return &c.Font.Size },
			one(readFontSize), (*ctx).resolveFontSize, numbers(0, math.MaxFloat32)),
		"font-weight": onElement(func(c *computed.Computed) *float32 { return &c.Font.Weight },
			one(readWeight), (*ctx).resolveWeight, weights),
		propFontStyle: writtenBy(describedFontStyle().lateProp(reads(readFontStyle)), fontStyleDeclared),
		propFontPalette: plain(func(c *computed.Computed) *string { return &c.Font.Palette }, paletteOf,
			palettesMoving),
		"font-stretch": onElement(func(c *computed.Computed) *float32 { return &c.Font.Stretch },
			one(readStretch), (*ctx).resolveStretch, numbers(0, math.MaxFloat32)),
		propSynthWeight:    synthesisProp(propSynthWeight),
		propSynthStyle:     synthesisProp(propSynthStyle),
		propSynthSmallCaps: synthesisProp(propSynthSmallCaps),
		propSynthPosition:  synthesisProp(propSynthPosition),
		propFontVariations: plain(func(c *computed.Computed) *[]computed.FontVariation { return &c.Font.Variations },
			func(v []Component) []computed.FontVariation {
				out, _ := fontVariations(v)
				return out
			}, fontVariationsMoving),
		"line-height": onElement(func(c *computed.Computed) *computed.LineHeight { return &c.LineHeight },
			one(readLineHeight), (*ctx).resolveLineHeight, lineHeights),
		propCaps: keyword(func(c *computed.Computed) *computed.FontCaps { return &c.Font.Caps }, capsWords),
		propLigatures: variantProp(propLigatures,
			func(c *computed.Computed) *string { return &c.FontVariant.Ligatures }),
		propNumeric: variantProp(propNumeric,
			func(c *computed.Computed) *string { return &c.FontVariant.Numeric }),
		propEastAsian: variantProp(propEastAsian,
			func(c *computed.Computed) *string { return &c.FontVariant.EastAsian }),
		propAlternates: variantProp(propAlternates,
			func(c *computed.Computed) *string { return &c.FontVariant.Alternates }),
		propPosition: variantProp(propPosition,
			func(c *computed.Computed) *string { return &c.FontVariant.Position }),
		propFeatures: plain(func(c *computed.Computed) *string { return &c.FeatureSettings },
			featureSettings, flips[string]()),
		propOpticalSizing: keyword(func(c *computed.Computed) *bool { return &c.NoOpticalSizing },
			map[string]bool{kwAuto: false, kwNone: true}),
		propKerning: keyword(func(c *computed.Computed) *computed.FontKerning { return &c.Kerning }, kerningWords),
		propFontSizeAdjust: onElement(func(c *computed.Computed) *computed.FontSizeAdjust { return &c.SizeAdjust },
			readSizeAdjust, (*ctx).resolveSizeAdjust, sizeAdjusts),
		propHyphenateChars: onElement(func(c *computed.Computed) *computed.HyphenChars { return &c.Hyphenation.Chars },
			readHyphenChars, (*ctx).resolveHyphenChars, hyphenCharsMoving),
		propHyphenateLines: onElement(func(c *computed.Computed) *computed.HyphenLines { return &c.Hyphenation.Lines },
			one(readLines), (*ctx).resolveLines, hyphenLinesMoving),
		"letter-spacing": writtenBy(
			onElement(func(c *computed.Computed) *computed.Spacing { return &c.LetterSpacing },
				one(readLength), (*ctx).resolveSpacing, textSpacings),
			spacingDeclared,
		),
		"word-spacing": writtenBy(
			onElement(func(c *computed.Computed) *computed.Spacing { return &c.WordSpacing },
				one(readLength), (*ctx).resolveSpacing, textSpacings),
			spacingDeclared,
		),
		"color": describedTextColor().lateProp(colourLanguage(false)),
		propColorScheme: plain(func(c *computed.Computed) *computed.ColorScheme { return &c.ColorScheme },
			colorScheme, flips[computed.ColorScheme]()),
		"-webkit-font-smoothing": inWords(
			describedSmoothing().lateProp(reads(one(readFontSmoothing))),
			kwAuto,
			kwNone,
			"antialiased",
			"subpixel-antialiased",
		),
		"text-rendering": keyword(func(c *computed.Computed) *computed.TextRendering { return &c.TextRendering },
			map[string]computed.TextRendering{"auto": computed.TextRenderingAuto, "optimizespeed": computed.OptimizeSpeed,
				"optimizelegibility": computed.OptimizeLegibility, "geometricprecision": computed.GeometricPrecision}),
		propTextTransform: plain(func(c *computed.Computed) *computed.TextTransform { return &c.TextTransform },
			textTransformOf, flips[computed.TextTransform]()),
		propTextAlignLast: plain(func(c *computed.Computed) *string { return &c.AlignLast }, lowerKeyword,
			flips[string]()),
		propTextJustify: plain(func(c *computed.Computed) *string { return &c.Justify }, justifyOf, flips[string]()),
		propInteractivity: plain(func(c *computed.Computed) *string { return &c.Interactivity }, lowerKeyword,
			flips[string]()),
		propOverlay: onElement(overlayValue, one(readWord), (*ctx).resolveOverlay, flips[string]()),
		propAlignmentBaseline: plain(func(c *computed.Computed) *string { return &c.Baseline.Alignment }, lowerKeyword,
			flips[string]()),
		propDominantBaseline: plain(func(c *computed.Computed) *string { return &c.DominantBaseline }, lowerKeyword,
			flips[string]()),
		propBaselineSource: plain(func(c *computed.Computed) *string { return &c.Baseline.Source }, lowerKeyword,
			flips[string]()),
		propBaselineShift: onElement(func(c *computed.Computed) *computed.BaselineShift { return &c.Baseline.Shift },
			one(readBaselineShift), (*ctx).resolveBaselineShift, baselineShiftMoving),
		propWhiteSpaceTrim: writtenBy(
			plain(
				func(c *computed.Computed) *string { return &c.WhiteSpaceTrim },
				whiteSpaceTrimOf,
				flips[string](),
			),
			trimText,
		),
		"text-align": keyword(func(c *computed.Computed) *computed.TextAlign { return &c.TextAlign },
			map[string]computed.TextAlign{"start": computed.Start, "end": computed.End, "left": computed.Left,
				"right":  computed.Right,
				"center": computed.Center, "justify": computed.Justify, "-webkit-left": computed.BlockLeft,
				"-webkit-right": computed.BlockRight, "-webkit-center": computed.BlockCenter}),
		"text-indent": writtenBy(describedIndent().lateProp(reads(readIndent)), indentDeclared),
		"caption-side": keyword(func(c *computed.Computed) *computed.CaptionSide { return &c.CaptionSide },
			map[string]computed.CaptionSide{"top": computed.CaptionTop, "bottom": computed.CaptionBottom}),
		"empty-cells": plain(func(c *computed.Computed) *bool { return &c.EmptyCellsHide },
			func(v []Component) bool { return isWord(v[0], "hide") }, flips[bool]()),
		"border-collapse": inWords(
			plain(
				func(c *computed.Computed) *bool { return &c.BorderCollapse },
				alwaysWord("collapse"),
				flips[bool](),
			),
			"collapse",
			"separate",
		),
		"table-layout": keyword(func(c *computed.Computed) *computed.TableLayout { return &c.TableLayout },
			map[string]computed.TableLayout{"auto": computed.TableAuto, "fixed": computed.TableFixed}),
		"border-spacing": onElement(func(c *computed.Computed) *[2]float32 { return &c.BorderSpacing },
			readBorderSpacing, (*ctx).resolveBorderSpacing, spacings),
		"overflow-wrap": inWords(
			describedOverflowWrap().lateProp(reads(one(readOverflowWrap))),
			kwNormal,
			"break-word",
			"anywhere",
		),
		"text-decoration-skip-ink": keyword(func(c *computed.Computed) *computed.SkipInk { return &c.SkipInk },
			map[string]computed.SkipInk{"auto": computed.SkipInkAuto, "all": computed.SkipInkAll, "none": computed.SkipInkNone}),
		"tab-size": onElement(func(c *computed.Computed) *computed.TabSize { return &c.TabSize },
			one(readTabSize), (*ctx).resolveTabSize, tabSizes),
		"word-break": keyword(func(c *computed.Computed) *computed.WordBreak { return &c.WordBreak },
			map[string]computed.WordBreak{"normal": computed.WordBreakNormal, "break-all": computed.BreakAll,
				"keep-all": computed.KeepAll, "break-word": computed.WordBreakBreakWord}),
		"line-break": keyword(func(c *computed.Computed) *computed.LineBreak { return &c.LineBreak },
			map[string]computed.LineBreak{"auto": computed.LineBreakAuto, "loose": computed.LineBreakLoose,
				"normal": computed.LineBreakNormal, "strict": computed.LineBreakStrict, "anywhere": computed.LineBreakAnywhere}),
		"scrollbar-width":  scrollbarWidthProp(),
		"scrollbar-gutter": scrollbarGutterProp(),
		"scrollbar-color":  scrollbarColor(),
		"text-overflow": inWords(
			plain(
				func(c *computed.Computed) *bool { return &c.Ellipsis },
				func(v []Component) bool { return isWord(v[0], "ellipsis") },
				flips[bool](),
			),
			"clip", "ellipsis",
		),
		"list-style-image": listStyleImageProp(),
		"list-style-position": plain(func(c *computed.Computed) *bool { return &c.ListInside },
			func(v []Component) bool { return isWord(v[0], "inside") }, flips[bool]()),
		propListStyleType: listStyleTypeProp(),

		"visibility": describedVisibility().lateProp(reads(one(readVisibility))),
		"pointer-events": inWords(
			plain(
				func(c *computed.Computed) *bool { return &c.PointerNone },
				func(v []Component) bool { return isWord(v[0], kwNone) },
				flips[bool](),
			),
			kwAuto, kwNone,
		),
		"app-region": keyword(func(c *computed.Computed) *computed.AppRegion { return &c.AppRegion },
			map[string]computed.AppRegion{"drag": computed.AppRegionDrag, "no-drag": computed.AppRegionNoDrag,
				"none": computed.AppRegionNoDrag}),
		"user-select": inWords(plain(func(c *computed.Computed) *computed.UserSelect { return &c.UserSelect },
			func(v []Component) computed.UserSelect {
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
			}, flips[computed.UserSelect]()), "text", kwNone, kwAll),
		"cursor": inWords(plain(func(c *computed.Computed) *computed.Cursor {
			return &c.Cursor
		}, func(v []Component) computed.Cursor {
			// the keyword ends the list; its images ui does not draw
			keyword := v[len(v)-1]
			if isWord(keyword, "auto") {
				return ""
			}
			return computed.Cursor(strings.ToLower(keyword.Text))
		}, flips[computed.Cursor]()), cursorWords...),

		"background-color": colorField(func(c *computed.Computed) *color.Color { return &c.Background }, colors).painted(),
		"background-image": backgroundImageProp(),
		"mask-image":       maskImageProp(),
		"clip-path": onElement(func(c *computed.Computed) *computed.ClipPath { return &c.OwnRare().ClipPath },
			readClipPath, (*ctx).resolveShape, clipPaths).painted(),
		"border-shape": onElement(func(c *computed.Computed) *computed.BorderShape { return &c.OwnRare().BorderShape },
			readBorderShapeValue, (*ctx).resolveBorderShape, borderShapes),
		"shape-outside": onElement(func(c *computed.Computed) *computed.ClipPath { return &c.OwnRare().ShapeOutside },
			readShapeOutsideValue, (*ctx).resolveShape, clipPaths),
		"shape-margin": lengthField(func(c *computed.Computed) *computed.Length {
			return &c.OwnRare().ShapeMargin
		}, sizeLength),
		"offset-path": onElement(func(c *computed.Computed) *computed.OffsetPath { return &c.OwnRare().OffsetPath },
			readOffsetPathValue, (*ctx).resolveOffsetPath, offsetPaths),
		"offset-distance": lengthField(
			func(c *computed.Computed) *computed.Length { return &c.OwnRare().OffsetDistance }, anyLength),
		"offset-position": onElement(func(c *computed.Computed) *computed.OffsetPlace { return &c.OwnRare().OffsetPosition },
			readOffsetPlace, (*ctx).resolveOffsetPlace, offsetPlaces),
		"offset-anchor": onElement(func(c *computed.Computed) *computed.OffsetPlace { return &c.OwnRare().OffsetAnchor },
			readOffsetPlace, (*ctx).resolveOffsetPlace, offsetPlaces),
		"offset-rotate": onElement(func(c *computed.Computed) *computed.OffsetRotation { return &c.OwnRare().OffsetRotate },
			readOffsetRotateValue, (*ctx).resolveOffsetRotate, offsetRotations),
		"shape-image-threshold": onElement(func(c *computed.Computed) *float32 { return &c.OwnRare().ShapeImageThreshold },
			one(readNumber), (*ctx).resolveFraction, numbers(0, 1)),
		"clip": onElement(func(c *computed.Computed) *computed.ClipRect { return &c.OwnRare().Clip },
			readClipRectValue, (*ctx).resolveClipRect, clipRects).painted(),
		"text-shadow": onElement(func(c *computed.Computed) *[]computed.Shadow { return &c.TextShadows },
			readShadows, (*ctx).resolveShadows, shadows),
		// thin, medium and thick are drawn 1, 3 and 5 pixels wide, as a
		// border's are, though Chrome's getComputedStyle writes them as
		// 48ths of the font size
		"-webkit-text-stroke-width": onElement(func(c *computed.Computed) *float32 { return &c.TextStroke.Width },
			one(readWidth), (*ctx).resolveWidth, flips[float32]()),
		"-webkit-text-stroke-color": currentField(computed.StrokeCurrent,
			func(c *computed.Computed) *color.Color { return &c.TextStroke.Color }).painted(),
		"text-decoration-line": plain(func(c *computed.Computed) *computed.DecorationLine { return &c.TextDecoration.Line },
			decorationLine, flips[computed.DecorationLine]()),
		"text-decoration-style": keyword(func(c *computed.Computed) *computed.DecorationStyle {
			return &c.TextDecoration.Style
		},
			decorationStyles),
		"text-decoration-color": currentField(computed.DecorationCurrent,
			func(c *computed.Computed) *color.Color { return &c.TextDecoration.Color }),
		propEmphasisColor: currentField(computed.EmphasisCurrent,
			func(c *computed.Computed) *color.Color { return &c.EmphasisColor }),
		propEmphasisStyle: onElement(func(c *computed.Computed) *string { return &c.EmphasisStyle },
			readEmphasis, (*ctx).resolveEmphasis, flips[string]()),
		propEmphasisPosition: plain(func(c *computed.Computed) *string { return &c.EmphasisPosition },
			emphasisPositionOf, flips[string]()),
		"text-decoration-thickness": onElement(
			func(c *computed.Computed) *computed.Length { return &c.TextDecoration.Thickness },
			one(readThickness), (*ctx).resolveThickness, anyLength),
		"text-underline-offset": lengthField(func(c *computed.Computed) *computed.Length { return &c.UnderlineOffset },
			anyLength),
		"text-underline-position": plain(
			func(c *computed.Computed) *computed.UnderlinePosition { return &c.UnderlinePosition }, underlinePosition,
			flips[computed.UnderlinePosition]()),
		"image-orientation": keyword(func(c *computed.Computed) *computed.ImageOrientation { return &c.ImageOrientation },
			map[string]computed.ImageOrientation{"from-image": computed.OrientFromImage, "none": computed.OrientNone}),
		"image-rendering": keyword(func(c *computed.Computed) *computed.ImageRendering { return &c.ImageRendering },
			map[string]computed.ImageRendering{"auto": computed.RenderAuto, "pixelated": computed.RenderPixelated}),
		"accent-color": autoColor(
			computed.AccentCurrent,
			func(c *computed.Computed) (*color.Color, *bool) { return &c.AccentColor, &c.AccentAuto },
		),
		"caret-color": autoColor(
			computed.CaretCurrent,
			func(c *computed.Computed) (*color.Color, *bool) { return &c.CaretColor, &c.CaretAuto },
		),

		"-webkit-text-fill-color": describedTextFill().lateProp(reads(one(readColourValue(false)))),

		"object-position": onElement(func(c *computed.Computed) *computed.BackgroundPosition { return &c.ObjectPosition },
			readPosition, (*ctx).resolvePosition, positions),
		"object-view-box": onElement(func(c *computed.Computed) *computed.ObjectViewBox { return &c.OwnRare().ObjectViewBox },
			readViewBoxValue, (*ctx).resolveViewBox, viewBoxes),
		"object-fit": keyword(func(c *computed.Computed) *computed.ObjectFit { return &c.ObjectFit },
			map[string]computed.ObjectFit{kwFill: computed.FitFill, "contain": computed.FitContain, "cover": computed.FitCover,
				"none": computed.FitNone, "scale-down": computed.FitScaleDown}),
		"box-shadow": onElement(func(c *computed.Computed) *[]computed.Shadow { return &c.Shadows },
			readShadows, (*ctx).resolveShadows, shadows).painted(),
		propOutlineWidth: onElement(func(c *computed.Computed) *float32 { return &c.OutlineWidth },
			one(readWidth), (*ctx).resolveWidth, widths),
		"outline-style": keyword(func(c *computed.Computed) *computed.BorderStyle { return &c.OutlineStyle }, outlineStyles),
		"outline-color": currentField(computed.OutlineCurrent,
			func(c *computed.Computed) *color.Color { return &c.OutlineColor }).painted(),
		"outline-offset": onElement(func(c *computed.Computed) *float32 { return &c.OutlineOffset },
			one(readLength), (*ctx).resolvePixels, numbers(-math.MaxFloat32, math.MaxFloat32)),
		propOpacity: onElement(func(c *computed.Computed) *float32 { return &c.Opacity },
			one(readNumber), (*ctx).resolveFraction, numbers(0, 1)).painted(),
		"transform": onElement(func(c *computed.Computed) *[]computed.TransformOp { return &c.Transform },
			readTransforms, (*ctx).resolveTransforms, transforms).painted(),
		"filter": onElement(func(c *computed.Computed) *[]computed.Filter { return &c.Filters },
			readFilters, (*ctx).resolveFilters, filters).painted(),
		"backdrop-filter": onElement(func(c *computed.Computed) *[]computed.Filter { return &c.BackdropFilters },
			readFilters, (*ctx).resolveFilters, filters).painted(),
		"mix-blend-mode": keyword(func(c *computed.Computed) *computed.BlendMode { return &c.BlendMode }, blendModes),
		"isolation": keyword(func(c *computed.Computed) *bool { return &c.Isolate },
			map[string]bool{"auto": false, "isolate": true}),
		"backface-visibility": keyword(func(c *computed.Computed) *bool { return &c.BackfaceHidden },
			map[string]bool{"visible": false, "hidden": true}),
		"transform-origin": describedOrigin().lateProp(reads(readOrigin)),
		"perspective":      lengthField(func(c *computed.Computed) *computed.Length { return &c.Perspective }, sizeLength),
		"perspective-origin": onElement(
			func(c *computed.Computed) *computed.Size[computed.Length] { return &c.PerspectiveOrigin },
			readPosition, (*ctx).resolvePerspectiveOrigin, pairs(anyLength)),
		"translate": onElement(func(c *computed.Computed) *computed.Translation { return &c.Translate },
			readTranslation, (*ctx).resolveTranslation, translations).painted(),
		"rotate": onElement(func(c *computed.Computed) *computed.Rotation { return &c.Rotate },
			readRotation, (*ctx).resolveRotation, rotations).painted(),
		"scale": onElement(func(c *computed.Computed) *computed.Scaling { return &c.Scale },
			readScaling, (*ctx).resolveScaling, scalings).painted(),
		"appearance": keyword(func(c *computed.Computed) *computed.Appearance { return &c.Appearance }, appearances),
		"resize": keyword(func(c *computed.Computed) *computed.Resize { return &c.Resize },
			map[string]computed.Resize{"none": computed.ResizeNone, "both": computed.ResizeBoth,
				"horizontal": computed.ResizeHorizontal, "vertical": computed.ResizeVertical, "block": computed.ResizeBlock,
				"inline": computed.ResizeInline,
				// Chrome computes auto as both, on any box
				"auto": computed.ResizeBoth}),

		"border-top-left-radius": onElement(
			func(c *computed.Computed) *computed.Size[computed.Length] { return &c.Radius.TopLeft },
			readCorner, (*ctx).resolveCorner, pairs(sizeLength)),
		"border-top-right-radius": onElement(
			func(c *computed.Computed) *computed.Size[computed.Length] { return &c.Radius.TopRight },
			readCorner, (*ctx).resolveCorner, pairs(sizeLength)),
		"border-bottom-right-radius": onElement(
			func(c *computed.Computed) *computed.Size[computed.Length] { return &c.Radius.BottomRight },
			readCorner, (*ctx).resolveCorner, pairs(sizeLength)),
		"border-bottom-left-radius": onElement(
			func(c *computed.Computed) *computed.Size[computed.Length] { return &c.Radius.BottomLeft },
			readCorner, (*ctx).resolveCorner, pairs(sizeLength)),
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
		m["border-"+side+"-color"] = currentField(computed.BorderTopCurrent<<i,
			func(c *computed.Computed) *color.Color { return sideOf(&c.BorderColor, i) }).painted()
	}
	maps.Copy(m, borderImageProps())
	maps.Copy(m, contentProps())
	maps.Copy(m, anchorProps())
	maps.Copy(m, layerProps())
	m[propContain] = containProp()
	m[propClipMargin] = clipMarginProp()
	m[propContentVisibility] = contentVisibilityProp()
	maps.Copy(m, containIntrinsicProps())
	maps.Copy(m, snapProps())
	maps.Copy(m, textWrapProps())
	maps.Copy(m, timesProps())
	for name, get := range insetLonghands {
		m[name] = ruleInsetField(get)
	}
	maps.Copy(m, cornerShapeProps())
	return m
}()

// followColor gives the shadows given as currentColor the element's colour c, in a copy
// when one changes: inherited shadows are the parent's slice.
func followColor(shadows []computed.Shadow, c color.Color) []computed.Shadow {
	var out []computed.Shadow
	for i, sh := range shadows {
		if sh.CurrentColor && sh.Color != c {
			if out == nil {
				out = slices.Clone(shadows)
			}
			out[i].Color = c
		}
	}
	if out == nil {
		return shadows
	}
	return out
}

// followFilterColor gives the drop shadows given as currentColor the
// element's colour c, in a copy when one changes.
func followFilterColor(filters []computed.Filter, c color.Color) []computed.Filter {
	var out []computed.Filter
	for i, f := range filters {
		if f.Kind == computed.DropShadow && f.Shadow.CurrentColor && f.Shadow.Color != c {
			if out == nil {
				out = slices.Clone(filters)
			}
			out[i].Shadow.Color = c
		}
	}
	if out == nil {
		return filters
	}
	return out
}

// scrollbarColor is scrollbar-color: the thumb's colour and the track's,
// or none set for auto. It changes at once, as Chrome's discrete one.
func scrollbarColor() prop {
	return describedScrollbarColour().lateProp(reads(readScrollbarColour))
}

// autoColor is a colour whose auto and currentColor, marked by f, follow
// the element's own color, each inherited as the keyword; currentColor
// interpolates, auto doesn't.
func autoColor(f computed.CurrentColorFields, get func(*computed.Computed) (*color.Color, *bool)) prop {
	return describedAutoColor(f, get).lateProp(colourLanguage(true))
}

// autoColorMoving is how a colour that may be auto or currentColor, marked
// by f, moves: interpolated between two colours, not from or to auto.
func autoColorMoving(f computed.CurrentColorFields, get func(*computed.Computed) (*color.Color, *bool)) anim {
	return anim{kind: interpolated, current: f,
		lerp: func(dst, a, b *computed.Computed, t float32) bool {
			ca, aa := get(a)
			cb, ab := get(b)
			if *aa || *ab {
				return false
			}
			dc, da := get(dst)
			*dc, *da = lerpColor(*ca, *cb, t), false
			dst.CurrentColor &^= f
			return true
		},
		equal: func(a, b *computed.Computed) bool {
			ca, aa := get(a)
			cb, ab := get(b)
			currentA := a.CurrentColor&f != 0
			currentB := b.CurrentColor&f != 0
			if *aa != *ab || currentA != currentB {
				return false
			}
			return *aa || currentA || *ca == *cb
		},
		add: func(dst, a, b *computed.Computed, _ bool) bool {
			ca, aa := get(a)
			cb, ab := get(b)
			if *aa || *ab {
				return false
			}
			dc, da := get(dst)
			*dc, *da = addColor(*ca, *cb), false
			dst.CurrentColor &^= f
			return true
		},
	}
}

// filled is p, how the slices of get's image move, with the fill word beside
// them, which flips with them.
func filled(get func(*computed.Computed) *computed.Image, p prop) prop {
	p.anim.lerp = withFill(get, p.anim.lerp)
	if p.anim.add != nil {
		add := p.anim.add
		p.anim.add = func(dst, a, b *computed.Computed, accumulate bool) bool {
			keep := func(dst, a, b *computed.Computed, _ float32) bool { return add(dst, a, b, accumulate) }
			return withFill(get, keep)(dst, a, b, 0)
		}
	}
	return p
}

// withFill is lerp for a slice that is fill or not: two of one fill
// move, keeping it, and two that differ flip whole.
func withFill(
	get func(*computed.Computed) *computed.Image,
	lerp func(dst, a, b *computed.Computed, t float32) bool,
) func(dst, a, b *computed.Computed, t float32) bool {
	return func(dst, a, b *computed.Computed, t float32) bool {
		fill := get(a).Fill
		if fill != get(b).Fill || !lerp(dst, a, b, t) {
			return false
		}
		get(dst).Fill = fill
		return true
	}
}

func sideOf[T any](s *computed.Sides[T], i int) *T {
	switch i {
	case 0:
		return &s.Top
	case 1:
		return &s.Right
	case 2:
		return &s.Bottom
	}
	return &s.Left
}

// fontKeywords are font-size's keywords, Font.Keyword counting from 1,
// and their sizes: a browser's for text in its default monospace font
// (decision 0259) and for the rest.
//
//nolint:gochecknoglobals,goconst // lookup tables
var (
	fontKeywords   = []string{"xx-small", "x-small", "small", "medium", "large", "x-large", "xx-large", "xxx-large"}
	fontSizes      = [...]float32{9, 10, 13, 16, 18, 24, 32, 48}
	monospaceSizes = [...]float32{9, 10, 12, 13, 16, 20, 26, 39}
)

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
	"hue-rotate": computed.HueRotate, "invert": computed.Invert, propOpacity: computed.OpacityFilter,
	"saturate": computed.Saturate,
	"sepia":    computed.Sepia, "drop-shadow": computed.DropShadow,
}
