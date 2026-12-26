package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func TestABackgroundRepeatWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, map[string]style.Declaration{
		"background-repeat: repeat":            style.BackgroundRepeat(style.RepeatBoth),
		"background-repeat: no-repeat":         style.BackgroundRepeat(style.NoRepeat),
		"background-repeat: repeat no-repeat":  style.BackgroundRepeat(style.RepeatX),
		"background-repeat: no-repeat repeat":  style.BackgroundRepeat(style.RepeatY),
		"background-repeat: space":             style.BackgroundRepeat(style.RepeatSpace),
		"background-repeat: round":             style.BackgroundRepeat(style.RepeatRound),
		"background-repeat: space round":       style.BackgroundRepeat(style.RepeatXY(style.TileSpace, style.TileRound)),
		"background-repeat: repeat, no-repeat": style.BackgroundRepeat(style.Layered(style.RepeatBoth, style.NoRepeat)),
		"background-repeat: inherit":           style.BackgroundRepeat(style.Inherit),
	})
}

func TestABackgroundSizeWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, map[string]style.Declaration{
		"background-size: 8px 4px":   style.BackgroundSize(style.SizeOf(style.Px(8), style.Px(4))),
		"background-size: 8px auto":  style.BackgroundSize(style.SizeOf(style.Px(8), style.Auto)),
		"background-size: auto auto": style.BackgroundSize(style.SizeOf(style.Auto, style.Auto)),
		"background-size: cover":     style.BackgroundSize(style.SizeCover),
		"background-size: contain":   style.BackgroundSize(style.SizeContain),
		"background-size: 50% auto":  style.BackgroundSize(style.SizeOf(style.Percent(50), style.Auto)),
		"background-size: cover, 1em auto": style.BackgroundSize(style.Layered(
			style.SizeCover,
			style.SizeOf(style.Em(1), style.Auto),
		)),
		"background-size: revert-layer": style.BackgroundSize(style.RevertLayer),
	})
}

func TestABackgroundPositionWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()
	leftTop := style.BackgroundPosition(style.AtStart, style.AtStart)
	leftByCenter := style.BackgroundPosition(style.FromStart(style.Px(6)), style.Centered)
	rightByCenter := style.BackgroundPosition(style.FromEnd(style.Px(9)), style.Centered)

	saysAsWritten(t, map[string]style.Declaration{
		"background-position-x: 0%":        leftTop[0],
		"background-position-y: 0%":        leftTop[1],
		"background-position-x: 6px":       leftByCenter[0],
		"background-position-y: center":    leftByCenter[1],
		"background-position-x: right 9px": rightByCenter[0],
	})
}

func TestAnObjectPositionWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, map[string]style.Declaration{
		"object-position: 0% 0%":              style.ObjectPosition(style.AtStart, style.AtStart),
		"object-position: 50% 50%":            style.ObjectPosition(style.Centered, style.Centered),
		"object-position: right 4px top 100%": style.ObjectPosition(style.FromEnd(style.Px(4)), style.AtEnd),
		"object-position: left 1em bottom 2px": style.ObjectPosition(
			style.FromStart(style.Em(1)),
			style.FromEnd(style.Px(2)),
		),
	})
}

func TestASheetDropsALayerSizeOrAPositionCSSRefuses(t *testing.T) {
	t.Parallel()
	cursor := style.Cursor(style.CursorPointer)

	for said, declaration := range map[string]style.Declaration{
		"background-size does not take -1px auto": style.BackgroundSize(style.SizeOf(style.Px(-1), style.Auto)),
		"background-size does not take 8px 4px, 2px -3px": style.BackgroundSize(style.Layered(
			style.SizeOf(style.Px(8), style.Px(4)),
			style.SizeOf(style.Px(2), style.Px(-3)),
		)),
		"background-position-x does not take auto": style.BackgroundPosition(
			style.FromStart(style.Auto),
			style.Centered,
		)[0],
		"background-position-y does not take bottom auto": style.BackgroundPosition(
			style.Centered,
			style.FromEnd(style.Auto),
		)[1],
		"object-position does not take auto 0%": style.ObjectPosition(style.FromStart(style.Auto), style.AtStart),
	} {
		t.Run(said, func(t *testing.T) {
			t.Parallel()
			sheet, warns := cascade.SheetOf("sheet", style.Rule(selector.Any(), declaration, cursor))

			require.Len(t, warns, 1)
			assert.Equal(t, said, warns[0].Msg)
			assert.Equal(t, []style.Declaration{cursor}, sheet.Rules[0].Declarations())
		})
	}
}

func TestASheetKeepsANegativeOffsetOfAPosition(t *testing.T) {
	t.Parallel()
	group := style.BackgroundPosition(style.FromStart(style.Px(-6)), style.FromEnd(style.Px(-2)))

	object := style.ObjectPosition(style.FromEnd(style.Px(-4)), style.AtStart)

	sheet, warns := cascade.SheetOf("sheet", style.Rule(selector.Any(), group, object))

	assert.Empty(t, warns, "an offset may be negative, as CSS's is")
	assert.Len(t, sheet.Rules[0].Declarations(), 3)
}
