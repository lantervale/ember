package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/css"
	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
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
	})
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
	} {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			written, warns := css.Parse("item.css", ".item { border: 1px solid; display: flex; "+text+" }")
			require.Empty(t, warns)
			unset, warns := css.Parse("item.css", ".item { border: 1px solid; display: flex }")
			require.Empty(t, warns)
			item, warns := css.SheetOf("item", style.Rule(selector.Class("item"), typed))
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
	css.Compute(item, sheets)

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
	}
	properties := map[string]func(style.Size) style.Declaration{
		"width":                      style.Width[style.Size],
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

				sheet, warns := css.SheetOf("sheet", style.Rule(selector.Any(), property(size), cursor))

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
