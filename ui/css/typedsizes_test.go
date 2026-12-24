package css_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/css"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func TestABoxSizeWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, map[string]style.Declaration{
		"padding-top: 4px":                 style.PaddingTop(style.Px(4)),
		"padding-right: 1.5em":             style.PaddingRight(style.Em(1.5)),
		"padding-bottom: 10%":              style.PaddingBottom(style.Percent(10)),
		"padding-left: inherit":            style.PaddingLeft(style.Inherit),
		"margin-top: -4px":                 style.MarginTop(style.Px(-4)),
		"margin-right: auto":               style.MarginRight(style.Auto),
		"margin-bottom: 2rem":              style.MarginBottom(style.Rem(2)),
		"margin-left: 0px":                 style.MarginLeft(style.Px(0)),
		"row-gap: 6px":                     style.RowGap(style.Px(6)),
		"column-gap: normal":               style.ColumnGap(style.Auto),
		"border-top-left-radius: 6px":      style.BorderTopLeftRadius(style.Px(6)),
		"border-top-right-radius: 50%":     style.BorderTopRightRadius(style.Percent(50)),
		"border-bottom-right-radius: 1em":  style.BorderBottomRightRadius(style.Em(1)),
		"border-bottom-left-radius: unset": style.BorderBottomLeftRadius(style.Unset),
		"height: 40px":                     style.Height(style.Px(40)),
		"min-width: 0px":                   style.MinWidth(style.Px(0)),
		"min-height: auto":                 style.MinHeight(style.Auto),
		"top: -4px":                        style.Top(style.Px(-4)),
		"right: 100%":                      style.Right(style.Percent(100)),
		"bottom: auto":                     style.Bottom(style.Auto),
		"left: 1em":                        style.Left(style.Em(1)),
		"flex-basis: 0px":                  style.FlexBasis(style.Px(0)),
		"flex-basis: min-content":          style.FlexBasis(style.MinContent),
	})
}

func TestAFontSizeWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, map[string]style.Declaration{
		"font-size: 13px":      style.FontSize(style.Px(13)),
		"font-size: 1.5em":     style.FontSize(style.Em(1.5)),
		"font-size: 2rem":      style.FontSize(style.Rem(2)),
		"font-size: 120%":      style.FontSize(style.Percent(120)),
		"font-size: xx-small":  style.FontSize(style.FontSizeXXSmall),
		"font-size: x-small":   style.FontSize(style.FontSizeXSmall),
		"font-size: small":     style.FontSize(style.FontSizeSmall),
		"font-size: medium":    style.FontSize(style.FontSizeMedium),
		"font-size: large":     style.FontSize(style.FontSizeLarge),
		"font-size: x-large":   style.FontSize(style.FontSizeXLarge),
		"font-size: xx-large":  style.FontSize(style.FontSizeXXLarge),
		"font-size: xxx-large": style.FontSize(style.FontSizeXXXLarge),
		"font-size: smaller":   style.FontSize(style.FontSizeSmaller),
		"font-size: larger":    style.FontSize(style.FontSizeLarger),
		"font-size: inherit":   style.FontSize(style.Inherit),
	})
}

func TestAFlexFactorWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, map[string]style.Declaration{
		"flex-grow: 1":      style.FlexGrow(1),
		"flex-grow: 0.5":    style.FlexGrow(0.5),
		"flex-grow: unset":  style.FlexGrow(style.Unset),
		"flex-shrink: 0":    style.FlexShrink(0),
		"flex-shrink: 2.25": style.FlexShrink(2.25),
	})
}

func TestASheetDropsAFlexFactorBelowZero(t *testing.T) {
	t.Parallel()

	for said, factor := range map[string]style.Declaration{
		"flex-grow does not take -1":     style.FlexGrow(-1),
		"flex-shrink does not take -0.5": style.FlexShrink(-0.5),
		"flex-grow does not take NaN":    style.FlexGrow(math.NaN()),
	} {
		t.Run(said, func(t *testing.T) {
			t.Parallel()
			sheet, warns := cascade.SheetOf("sheet", style.Rule(selector.Any(), factor))

			require.Len(t, warns, 1)
			assert.Equal(t, said, warns[0].Msg)
			assert.Empty(t, sheet.Rules[0].Declarations())
		})
	}
}

// A shorthand from Go gives an element what its text does.
func TestAShorthandWrittenInGoIsTheOneOfItsText(t *testing.T) {
	t.Parallel()

	for text, typed := range map[string]style.Group{
		"padding: 8px":       style.Padding(style.Px(8)),
		"padding: 4px 8px":   style.PaddingXY(style.Px(8), style.Px(4)),
		"margin: 1em":        style.Margin(style.Em(1)),
		"margin: 0px auto":   style.MarginXY(style.Auto, style.Px(0)),
		"gap: 6px":           style.Gap(style.Px(6)),
		"border-radius: 50%": style.BorderRadius(style.Percent(50)),
		"inset: 5px":         style.Inset(style.Px(5)),
		"flex: none":         style.Flex(0, 0, style.Auto),
		"flex: 1":            style.Flex(1, 1, style.Percent(0)),
		"flex: 2 0.5 40px":   style.Flex(2, 0.5, style.Px(40)),
		"overflow: hidden":   style.Overflow(style.OverflowHidden),
	} {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			written, warns := css.Parse("item.css", ".item { border: 1px solid; display: flex; "+text+" }")
			require.Empty(t, warns)
			unset, warns := css.Parse("item.css", ".item { border: 1px solid; display: flex }")
			require.Empty(t, warns)
			item, warns := cascade.SheetOf("item", style.Rule(selector.Class("item"), typed))
			require.Empty(t, warns)

			assert.Equal(t, boxUnder(t, written), boxUnder(t, unset, item))
			assert.NotEqual(t, boxUnder(t, unset), boxUnder(t, unset, item))
		})
	}
}

// boxUnder is the computed style of a div of class item under sheets.
func boxUnder(t *testing.T, sheets ...*css.Sheet) *computed.Computed {
	t.Helper()
	item := dom.NewElement(dom.Div)
	item.AddClass("item")
	cascade.Compute(item, sheets)

	return dom.Data(item).Style
}

// Each property takes from Go the sizes it takes in a text, and the sheet drops the
// others with a warning.
func TestASheetDropsASizeItsPropertyDoesNotTake(t *testing.T) {
	t.Parallel()
	sizes := map[string]style.Size{
		"auto": style.Auto, "min-content": style.MinContent, "max-content": style.MaxContent,
		"fit-content": style.FitContent, "stretch": style.Stretch, "3px": style.Px(3), "0px": style.Px(0),
		"-3px": style.Px(-3), "-1em": style.Em(-1), "-1rem": style.Rem(-1), "-5%": style.Percent(-5),
		"10%": style.Percent(10), "none": style.NoLimit,
	}
	properties := map[string]func(style.Size) style.Declaration{
		"width":                      style.Width[style.Size],
		"height":                     style.Height[style.Size],
		"min-width":                  style.MinWidth[style.Size],
		"min-height":                 style.MinHeight[style.Size],
		"max-width":                  style.MaxWidth[style.Size],
		"max-height":                 style.MaxHeight[style.Size],
		"top":                        style.Top[style.Size],
		"right":                      style.Right[style.Size],
		"bottom":                     style.Bottom[style.Size],
		"left":                       style.Left[style.Size],
		"flex-basis":                 style.FlexBasis[style.Size],
		"font-size":                  style.FontSize[style.Size],
		"padding-top":                style.PaddingTop[style.Size],
		"padding-right":              style.PaddingRight[style.Size],
		"padding-bottom":             style.PaddingBottom[style.Size],
		"padding-left":               style.PaddingLeft[style.Size],
		"margin-top":                 style.MarginTop[style.Size],
		"margin-right":               style.MarginRight[style.Size],
		"margin-bottom":              style.MarginBottom[style.Size],
		"margin-left":                style.MarginLeft[style.Size],
		"row-gap":                    style.RowGap[style.Size],
		"column-gap":                 style.ColumnGap[style.Size],
		"border-top-left-radius":     style.BorderTopLeftRadius[style.Size],
		"border-top-right-radius":    style.BorderTopRightRadius[style.Size],
		"border-bottom-right-radius": style.BorderBottomRightRadius[style.Size],
		"border-bottom-left-radius":  style.BorderBottomLeftRadius[style.Size],
		"border-top-width":           style.BorderTopWidth[style.Size],
		"border-right-width":         style.BorderRightWidth[style.Size],
		"border-bottom-width":        style.BorderBottomWidth[style.Size],
		"border-left-width":          style.BorderLeftWidth[style.Size],
		"border-spacing":             style.BorderSpacing[style.Size],
		"outline-width":              style.OutlineWidth[style.Size],
		"outline-offset":             style.OutlineOffset[style.Size],
	}
	gaps := map[string]bool{"row-gap": true, "column-gap": true}

	for name, property := range properties {
		for word, size := range sizes {
			t.Run(name+": "+word, func(t *testing.T) {
				t.Parallel()
				text := name + ": " + word
				if gaps[name] && word == "auto" {
					text = name + ": normal"
				}
				_, refused := css.ParseInline(text)
				cursor := style.Cursor(style.CursorPointer)

				sheet, warns := cascade.SheetOf("sheet", style.Rule(selector.Any(), property(size), cursor))

				kept := sheet.Rules[0].Declarations()
				if len(refused) == 0 {
					assert.Empty(t, warns)
					assert.Len(t, kept, 2)
					return
				}
				require.Len(t, warns, 1)
				assert.Equal(t, name+" does not take "+word, warns[0].Msg)
				assert.Equal(t, []style.Declaration{cursor}, kept)
			})
		}
	}
}
