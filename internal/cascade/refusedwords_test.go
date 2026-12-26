package cascade_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// A sheet drops from Go what CSS has no such value for, and says so.
func TestASheetDropsAPlaceOnALineAndASchemeThatAreNone(t *testing.T) {
	t.Parallel()

	for said, declaration := range map[string]style.Declaration{
		"vertical-align does not take none":        style.VerticalAlign(style.RaisedBy(style.NoLimit)),
		"vertical-align does not take auto":        style.VerticalAlign(style.RaisedBy(style.Auto)),
		"vertical-align does not take min-content": style.VerticalAlign(style.RaisedBy(style.MinContent)),
		"text-indent does not take auto":           style.TextIndent(style.Auto),
		"word-spacing does not take max-content":   style.WordSpacing(style.MaxContent),
		"border-image-slice does not take -1":      style.BorderImageSlice(style.SlicePixels(-1)),
		"border-image-slice does not take NaN":     style.BorderImageSlice(style.SlicePixels(math.NaN())),
		"border-image-slice does not take +Inf":    style.BorderImageSlice(style.SlicePixels(math.Inf(1))),
		"position-area does not take top bottom":   style.PositionArea(style.AreaTop, style.AreaBottom),
		"transform does not take rotate(calc(0))":  style.Transform(style.RotateZ(style.Dim{})),
		"background-image does not take linear-gradient(transparent)": style.BackgroundImage(
			style.LinearGradient(style.ToBottom, style.Stop(style.Transparent)),
		),
		"background-image does not take linear-gradient(calc(0), transparent, transparent)": style.BackgroundImage(
			style.LinearGradient(style.Along(style.Dim{}), style.Stop(style.Transparent), style.Stop(style.Transparent)),
		),
		"font-stretch does not take -10%":     style.FontStretch(style.FontStretchPercent(-10)),
		"border-image-width does not take -1": style.BorderImageWidth(style.BorderImageWidthTimes(-1)),
		"border-image-width does not take 1 calc(NaN * 1px) 1 1": style.BorderImageWidth([4]style.BorderImageWidthSide{
			style.BorderImageWidthTimes(1),
			style.BorderImageWidthOf(style.Px(math.NaN())),
			style.BorderImageWidthTimes(1),
			style.BorderImageWidthTimes(1),
		}),
		"color-scheme does not take only": style.ColorScheme(style.ColorSchemeOnly),
	} {
		t.Run(said, func(t *testing.T) {
			t.Parallel()
			sheet, warns := cascade.SheetOf("sheet", style.Rule(selector.Any(), declaration))

			require.Len(t, warns, 1)
			assert.Equal(t, said, warns[0].Msg)
			assert.Empty(t, sheet.Rules[0].Declarations())
		})
	}
}
