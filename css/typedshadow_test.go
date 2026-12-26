package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func TestAShadowWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()
	dark := style.RGBA(0, 0, 0, 0.5)
	glow := style.Shadow{Blur: style.Px(24), Color: dark}
	drop := style.Shadow{X: style.Px(1), Y: style.Px(1.5), Color: dark}
	ring := style.Shadow{Spread: style.Px(3), Color: style.CurrentColor, Inset: true}

	saysAsWritten(t, map[string]style.Declaration{
		"text-shadow: none":                           style.TextShadow(style.NoShadow),
		"text-shadow: rgba(0, 0, 0, 0.5) 1px 1.5px":   style.TextShadow(drop),
		"text-shadow: inherit":                        style.TextShadow(style.Inherit),
		"box-shadow: none":                            style.BoxShadow(style.NoShadow),
		"box-shadow: rgba(0, 0, 0, 0.5) 0px 0px 24px": style.BoxShadow(glow),
		"box-shadow: 0px 0px 0px 3px inset":           style.BoxShadow(ring),
		"box-shadow: rgba(0, 0, 0, 0.5) 1px 1.5px, rgba(0, 0, 0, 0.5) 0px 0px 24px": style.BoxShadow(
			[]style.Shadow{drop, glow},
		),
	})
}

func TestAColourWrittenInGoKeepsEveryDigitOfItsAlpha(t *testing.T) {
	t.Parallel()
	seenThrough := style.Hex("#ff000080")
	glow := style.Shadow{Blur: style.Px(4), Color: seenThrough}

	saysAsWritten(t, map[string]style.Declaration{
		"color: rgba(255, 0, 0, 0.5019607843137255)":                  style.Color(seenThrough),
		"background-color: rgba(255, 0, 0, 0.5019607843137255)":       style.BackgroundColor(seenThrough),
		"background-color: rgba(255, 0, 0, 0.12345)":                  style.BackgroundColor(style.RGBA(255, 0, 0, 0.12345)),
		"background-color: rgba(255, 0, 0, 0.5)":                      style.BackgroundColor(style.RGBA(255, 0, 0, 0.5)),
		"box-shadow: rgba(255, 0, 0, 0.5019607843137255) 0px 0px 4px": style.BoxShadow(glow),
	})
}

func TestASheetDropsAShadowItsPropertyDoesNotTake(t *testing.T) {
	t.Parallel()
	dark := style.RGB(0, 0, 0)

	for said, shadow := range map[string]style.Declaration{
		"text-shadow does not take rgb(0, 0, 0) 0px 0px inset": style.TextShadow(
			style.Shadow{Color: dark, Inset: true},
		),
		"text-shadow does not take rgb(0, 0, 0) 0px 0px 0px 2px": style.TextShadow(
			style.Shadow{Spread: style.Px(2), Color: dark},
		),
		"box-shadow does not take rgb(0, 0, 0) 10% 0px": style.BoxShadow(
			style.Shadow{X: style.Percent(10), Color: dark},
		),
		"box-shadow does not take rgb(0, 0, 0) 0px 0px min-content": style.BoxShadow(
			style.Shadow{Blur: style.MinContent, Color: dark},
		),
	} {
		t.Run(said, func(t *testing.T) {
			t.Parallel()
			sheet, warns := cascade.SheetOf("sheet", style.Rule(selector.Any(), shadow))

			require.Len(t, warns, 1)
			assert.Equal(t, said, warns[0].Msg)
			assert.Empty(t, sheet.Rules[0].Declarations())
		})
	}
}
