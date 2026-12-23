package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/css"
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
		})
	}
}

func TestADisplayWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, map[string]style.Declaration{
		"display: inline":       style.Display(style.DisplayInline),
		"display: block":        style.Display(style.DisplayBlock),
		"display: inline-block": style.Display(style.DisplayInlineBlock),
		"display: flex":         style.Display(style.DisplayFlex),
		"display: inline-flex":  style.Display(style.DisplayInlineFlex),
		"display: grid":         style.Display(style.DisplayGrid),
		"display: inline-grid":  style.Display(style.DisplayInlineGrid),
		"display: contents":     style.Display(style.DisplayContents),
		"display: none":         style.Display(style.DisplayNone),
		"display: list-item":    style.Display(style.DisplayListItem),
		"display: flow-root":    style.Display(style.DisplayFlowRoot),
		"display: inherit":      style.Display(style.Inherit),
		"display: revert-layer": style.Display(style.RevertLayer),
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

// A property takes in Go what it takes in a text: the sheet drops the rest, each
// with its warning, and keeps what the rule says beside it.
func TestASheetDropsAnAlignmentItsPropertyDoesNotTake(t *testing.T) {
	t.Parallel()
	alignments := map[string]style.Alignment{
		"normal": style.AlignNormal, "stretch": style.AlignStretch, "start": style.AlignStart,
		"end": style.AlignEnd, "flex-start": style.AlignFlexStart, "flex-end": style.AlignFlexEnd,
		"center": style.AlignCenter, "baseline": style.AlignBaseline, "space-between": style.AlignSpaceBetween,
		"space-around": style.AlignSpaceAround, "space-evenly": style.AlignSpaceEvenly,
	}
	properties := map[string]func(style.Alignment) style.Declaration{
		"align-items":     style.AlignItems[style.Alignment],
		"justify-content": style.JustifyContent[style.Alignment],
	}

	for name, property := range properties {
		for word, alignment := range alignments {
			t.Run(name+": "+word, func(t *testing.T) {
				t.Parallel()
				_, refused := css.ParseInline(name + ": " + word)
				width := style.Width(style.Px(3))

				sheet, warns := css.SheetOf("sheet", style.Rule(selector.Any(), property(alignment), width))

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
