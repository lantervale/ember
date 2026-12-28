package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// saysAsWritten holds each declaration written in Go to the name, the value and
// the keyword of the cascade its text is read as, and to be written back as that
// text.
func saysAsWritten(t *testing.T, typed map[string]style.Declaration) {
	t.Helper()
	for text, declaration := range typed {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			written, warns := css.ParseInline(text)
			require.Empty(t, warns)
			require.Len(t, written, 1)

			value, read := declaration.Specified()
			writtenValue, writtenRead := written[0].Specified()

			assert.Equal(t, written[0].Name(), declaration.Name())
			assert.Equal(t, writtenRead, read)
			assert.Equal(t, writtenValue, value)
			assert.Equal(t, written[0].Keyword(), declaration.Keyword())
			assert.Equal(t, written[0].MayInherit(), declaration.MayInherit())

			said, err := css.RuleText(style.Rule(selector.Any(), declaration))
			require.NoError(t, err)
			assert.Equal(t, "* { "+text+"; }", said)

			inGo, _ := cascade.SheetOf("item", style.Rule(selector.Tag("p"), declaration))
			inText, _ := css.Parse("item", "p { "+text+"; }")
			name := declaration.Name()
			assert.Equal(t, computedUnder(inText, name), computedUnder(inGo, name))
		})
	}
}

// computedUnder is what a page's script reads of the property name on a paragraph
// under sheet.
func computedUnder(sheet *css.Sheet, name string) string {
	paragraph := dom.NewElement(dom.P)
	body := dom.NewElement(dom.Body)
	body.Append(paragraph)
	root := dom.NewElement(dom.HTML)
	root.Append(body)

	transitions := css.NewTransitions()
	transitions.Compute(root, []*css.Sheet{sheet})
	value, _ := css.Inspected(transitions.Element(paragraph)).ComputedValue(name)

	return value
}

func TestADisplayWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, map[string]style.Declaration{
		"display: inline":             style.Display(style.DisplayInline),
		"display: block":              style.Display(style.DisplayBlock),
		"display: inline-block":       style.Display(style.DisplayInlineBlock),
		"display: flex":               style.Display(style.DisplayFlex),
		"display: inline-flex":        style.Display(style.DisplayInlineFlex),
		"display: grid":               style.Display(style.DisplayGrid),
		"display: inline-grid":        style.Display(style.DisplayInlineGrid),
		"display: contents":           style.Display(style.DisplayContents),
		"display: none":               style.Display(style.DisplayNone),
		"display: list-item":          style.Display(style.DisplayListItem),
		"display: flow-root":          style.Display(style.DisplayFlowRoot),
		"display: table":              style.Display(style.DisplayTable),
		"display: table-row":          style.Display(style.DisplayTableRow),
		"display: table-cell":         style.Display(style.DisplayTableCell),
		"display: table-row-group":    style.Display(style.DisplayTableRowGroup),
		"display: table-header-group": style.Display(style.DisplayTableHeaderGroup),
		"display: table-footer-group": style.Display(style.DisplayTableFooterGroup),
		"display: table-caption":      style.Display(style.DisplayTableCaption),
		"display: inherit":            style.Display(style.Inherit),
		"display: revert-layer":       style.Display(style.RevertLayer),
	})
}

func TestACursorWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()
	shapes := []style.CursorShape{
		style.CursorDefault, style.CursorNone, style.CursorContextMenu, style.CursorHelp, style.CursorPointer,
		style.CursorProgress, style.CursorWait, style.CursorCell, style.CursorCrosshair, style.CursorText,
		style.CursorVerticalText, style.CursorAlias, style.CursorCopy, style.CursorMove, style.CursorNoDrop,
		style.CursorNotAllowed, style.CursorGrab, style.CursorGrabbing, style.CursorEResize, style.CursorNResize,
		style.CursorNEResize, style.CursorNWResize, style.CursorSResize, style.CursorSEResize, style.CursorSWResize,
		style.CursorWResize, style.CursorEWResize, style.CursorNSResize, style.CursorNESWResize,
		style.CursorNWSEResize, style.CursorColResize, style.CursorRowResize, style.CursorAllScroll,
		style.CursorZoomIn, style.CursorZoomOut,
	}

	typed := map[string]style.Declaration{
		"cursor: auto":    style.Cursor(style.CursorAuto),
		"cursor: inherit": style.Cursor(style.Inherit),
	}
	for _, shape := range shapes {
		typed["cursor: "+string(shape)] = style.Cursor(shape)
	}

	saysAsWritten(t, typed)
}

func TestAPositionWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, map[string]style.Declaration{
		"position: static":   style.Position(style.PositionStatic),
		"position: relative": style.Position(style.PositionRelative),
		"position: absolute": style.Position(style.PositionAbsolute),
		"position: fixed":    style.Position(style.PositionFixed),
		"position: sticky":   style.Position(style.PositionSticky),
		"position: initial":  style.Position(style.Initial),
	})
}

func TestATextAlignmentWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, map[string]style.Declaration{
		"text-align: start":   style.TextAlign(style.TextAlignStart),
		"text-align: end":     style.TextAlign(style.TextAlignEnd),
		"text-align: left":    style.TextAlign(style.TextAlignLeft),
		"text-align: right":   style.TextAlign(style.TextAlignRight),
		"text-align: center":  style.TextAlign(style.TextAlignCenter),
		"text-align: justify": style.TextAlign(style.TextAlignJustify),
		"text-align: unset":   style.TextAlign(style.Unset),
	})
}

func TestAnAlignmentWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, map[string]style.Declaration{
		"align-items: normal":            style.AlignItems(style.AlignNormal),
		"align-items: stretch":           style.AlignItems(style.AlignStretch),
		"align-items: start":             style.AlignItems(style.AlignStart),
		"align-items: end":               style.AlignItems(style.AlignEnd),
		"align-items: flex-start":        style.AlignItems(style.AlignFlexStart),
		"align-items: flex-end":          style.AlignItems(style.AlignFlexEnd),
		"align-items: center":            style.AlignItems(style.AlignCenter),
		"align-items: baseline":          style.AlignItems(style.AlignBaseline),
		"align-items: inherit":           style.AlignItems(style.Inherit),
		"justify-content: normal":        style.JustifyContent(style.AlignNormal),
		"justify-content: stretch":       style.JustifyContent(style.AlignStretch),
		"justify-content: start":         style.JustifyContent(style.AlignStart),
		"justify-content: end":           style.JustifyContent(style.AlignEnd),
		"justify-content: flex-start":    style.JustifyContent(style.AlignFlexStart),
		"justify-content: flex-end":      style.JustifyContent(style.AlignFlexEnd),
		"justify-content: center":        style.JustifyContent(style.AlignCenter),
		"justify-content: space-between": style.JustifyContent(style.AlignSpaceBetween),
		"justify-content: space-around":  style.JustifyContent(style.AlignSpaceAround),
		"justify-content: space-evenly":  style.JustifyContent(style.AlignSpaceEvenly),
		"justify-content: inherit":       style.JustifyContent(style.Inherit),
	})
}

func TestAnItemsOwnAlignmentWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, map[string]style.Declaration{
		"align-self: auto":      style.AlignSelf(style.AlignAuto),
		"align-self: center":    style.AlignSelf(style.AlignCenter),
		"align-self: stretch":   style.AlignSelf(style.AlignStretch),
		"align-self: baseline":  style.AlignSelf(style.AlignBaseline),
		"justify-self: auto":    style.JustifySelf(style.AlignAuto),
		"justify-self: start":   style.JustifySelf(style.AlignStart),
		"justify-self: stretch": style.JustifySelf(style.AlignStretch),
		"justify-self: unset":   style.JustifySelf(style.Unset),
	})
}

func TestADirectionOrAFitWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, map[string]style.Declaration{
		"flex-direction: row":            style.FlexDirection(style.FlexRow),
		"flex-direction: row-reverse":    style.FlexDirection(style.FlexRowReverse),
		"flex-direction: column":         style.FlexDirection(style.FlexColumn),
		"flex-direction: column-reverse": style.FlexDirection(style.FlexColumnReverse),
		"object-fit: fill":               style.ObjectFit(style.FitFill),
		"object-fit: contain":            style.ObjectFit(style.FitContain),
		"object-fit: cover":              style.ObjectFit(style.FitCover),
		"object-fit: none":               style.ObjectFit(style.FitNone),
		"object-fit: scale-down":         style.ObjectFit(style.FitScaleDown),
		"object-fit: inherit":            style.ObjectFit(style.Inherit),
	})
}

func TestAWeightOrAnAccentWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, map[string]style.Declaration{
		"font-weight: normal":              style.FontWeight(style.WeightNormal),
		"font-weight: bold":                style.FontWeight(style.WeightBold),
		"font-weight: bolder":              style.FontWeight(style.WeightBolder),
		"font-weight: lighter":             style.FontWeight(style.WeightLighter),
		"font-weight: 600":                 style.FontWeight(style.Weight(600)),
		"font-weight: inherit":             style.FontWeight(style.Inherit),
		"accent-color: rgb(255, 206, 118)": style.AccentColor(style.Hex("#ffce76")),
		"accent-color: initial":            style.AccentColor(style.Initial),
	})
}

func TestASheetDropsAWeightOutOfItsRange(t *testing.T) {
	t.Parallel()

	for said, number := range map[string]int{
		"font-weight does not take 0":    0,
		"font-weight does not take -1":   -1,
		"font-weight does not take 1001": 1001,
	} {
		t.Run(said, func(t *testing.T) {
			t.Parallel()
			weight := style.FontWeight(style.Weight(number))
			sheet, warns := cascade.SheetOf("sheet", style.Rule(selector.Any(), weight))

			require.Len(t, warns, 1)
			assert.Equal(t, said, warns[0].Msg)
			assert.Empty(t, sheet.Rules[0].Declarations())
		})
	}
}

// Each kind of white space sets the longhands its word does.
func TestAWhiteSpaceWrittenInGoIsTheOneOfItsText(t *testing.T) {
	t.Parallel()

	for word, given := range map[string]style.Group{
		"normal":       style.WhiteSpace(style.WhiteSpaceNormal),
		"nowrap":       style.WhiteSpace(style.WhiteSpaceNoWrap),
		"pre":          style.WhiteSpace(style.WhiteSpacePre),
		"pre-wrap":     style.WhiteSpace(style.WhiteSpacePreWrap),
		"pre-line":     style.WhiteSpace(style.WhiteSpacePreLine),
		"break-spaces": style.WhiteSpace(style.WhiteSpaceBreakSpaces),
	} {
		t.Run(word, func(t *testing.T) {
			t.Parallel()
			written, warns := css.ParseInline("white-space: " + word)
			require.Empty(t, warns)
			require.Len(t, written, 1)
			require.Len(t, given, len(css.LonghandsOf("white-space")))

			for _, setting := range given {
				longhand := setting.Settings()[0]
				want, read := written[0].SpecifiedFor(longhand.Name())
				require.True(t, read, longhand.Name())

				value, _ := longhand.Specified()
				assert.Equal(t, want, value, longhand.Name())
			}

			text, err := css.RuleText(style.Rule(selector.Any(), given))
			require.NoError(t, err)
			again, warns := css.Parse("again.css", text)
			require.Empty(t, warns, text)
			for i, longhand := range again.Rules[0].Declarations() {
				value, _ := longhand.Specified()
				want, _ := given[i].Settings()[0].Specified()
				assert.Equal(t, want, value, longhand.Name())
			}
		})
	}
}

// A property takes in Go what it takes in a text: the sheet drops the rest, each
// with its warning, and keeps what the rule says beside it.
func TestASheetDropsAnAlignmentItsPropertyDoesNotTake(t *testing.T) {
	t.Parallel()
	alignments := map[string]style.Alignment{
		"auto":   style.AlignAuto,
		"normal": style.AlignNormal, "stretch": style.AlignStretch, "start": style.AlignStart,
		"end": style.AlignEnd, "flex-start": style.AlignFlexStart, "flex-end": style.AlignFlexEnd,
		"center": style.AlignCenter, "baseline": style.AlignBaseline, "space-between": style.AlignSpaceBetween,
		"space-around": style.AlignSpaceAround, "space-evenly": style.AlignSpaceEvenly,
	}
	properties := map[string]func(style.Alignment) style.Declaration{
		"align-items":     style.AlignItems[style.Alignment],
		"justify-content": style.JustifyContent[style.Alignment],
		"align-self":      style.AlignSelf[style.Alignment],
		"justify-self":    style.JustifySelf[style.Alignment],
	}

	for name, property := range properties {
		for word, alignment := range alignments {
			t.Run(name+": "+word, func(t *testing.T) {
				t.Parallel()
				_, refused := css.ParseInline(name + ": " + word)
				width := style.Width(style.Px(3))

				sheet, warns := cascade.SheetOf("sheet", style.Rule(selector.Any(), property(alignment), width))

				kept := sheet.Rules[0].Declarations()
				if len(refused) == 0 {
					assert.Empty(t, warns)
					assert.Len(t, kept, 2)
					return
				}
				require.Len(t, warns, 1)
				assert.Equal(t, name+" does not take "+word, warns[0].Msg)
				assert.Equal(t, []style.Declaration{width}, kept)
			})
		}
	}
}
