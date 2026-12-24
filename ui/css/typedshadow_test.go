package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/css"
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
		"text-shadow: 1px 1.5px rgba(0, 0, 0, 0.5)":   style.TextShadow(drop),
		"text-shadow: inherit":                        style.TextShadow(style.Inherit),
		"box-shadow: none":                            style.BoxShadow(style.NoShadow),
		"box-shadow: 0px 0px 24px rgba(0, 0, 0, 0.5)": style.BoxShadow(glow),
		"box-shadow: inset 0px 0px 0px 3px":           style.BoxShadow(ring),
		"box-shadow: 1px 1.5px rgba(0, 0, 0, 0.5), 0px 0px 24px rgba(0, 0, 0, 0.5)": style.BoxShadow(
			[]style.Shadow{drop, glow},
		),
	})
}

func TestASheetDropsAShadowItsPropertyDoesNotTake(t *testing.T) {
	t.Parallel()
	dark := style.RGB(0, 0, 0)

	for said, shadow := range map[string]style.Declaration{
		"text-shadow does not take inset 0px 0px rgb(0, 0, 0)": style.TextShadow(
			style.Shadow{Color: dark, Inset: true},
		),
		"text-shadow does not take 0px 0px 0px 2px rgb(0, 0, 0)": style.TextShadow(
			style.Shadow{Spread: style.Px(2), Color: dark},
		),
		"box-shadow does not take 10% 0px rgb(0, 0, 0)": style.BoxShadow(
			style.Shadow{X: style.Percent(10), Color: dark},
		),
		"box-shadow does not take 0px 0px min-content rgb(0, 0, 0)": style.BoxShadow(
			style.Shadow{Blur: style.MinContent, Color: dark},
		),
	} {
		t.Run(said, func(t *testing.T) {
			t.Parallel()
			sheet, warns := css.SheetOf("sheet", style.Rule(selector.Any(), shadow))

			require.Len(t, warns, 1)
			assert.Equal(t, said, warns[0].Msg)
			assert.Empty(t, sheet.Rules[0].Declarations())
		})
	}
}
