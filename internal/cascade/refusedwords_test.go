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
		"vertical-align does not take none":           style.VerticalAlign(style.RaisedBy(style.NoLimit)),
		"vertical-align does not take auto":           style.VerticalAlign(style.RaisedBy(style.Auto)),
		"vertical-align does not take min-content":    style.VerticalAlign(style.RaisedBy(style.MinContent)),
		"text-indent does not take auto":              style.TextIndent(style.Auto),
		"word-spacing does not take max-content":      style.WordSpacing(style.MaxContent),
		"border-image-slice does not take -1":         style.BorderImageSlice(style.SlicePixels(-1)),
		"border-image-slice does not take NaN":        style.BorderImageSlice(style.SlicePixels(math.NaN())),
		"border-image-slice does not take +Inf":       style.BorderImageSlice(style.SlicePixels(math.Inf(1))),
		"position-area does not take top bottom":      style.PositionArea(style.AreaTop, style.AreaBottom),
		"transform does not take rotate(calc(0))":     style.Transform(style.RotateZ(style.Dim{})),
		"transform does not take translateX(calc(0))": style.Transform(style.TranslateX(style.Auto)),
		"transform does not take translate(1px, calc(0))": style.Transform(
			style.TranslateXY(style.Px(1), style.MaxContent),
		),
		"transform does not take translateZ(calc(50% + 1px))": style.Transform(
			style.TranslateZ(style.Sum(style.Percent(50), style.Px(1))),
		),
		"transform does not take translateZ(50%)": style.Transform(style.TranslateZ(style.Percent(50))),
		"transform does not take translate3d(50%, 1px, 50%)": style.Transform(
			style.Translate3D(style.Percent(50), style.Px(1), style.Percent(50)),
		),
		"transform does not take scaleX(NaN)": style.Transform(style.ScaleX(math.NaN())),
		"transform does not take matrix(1, 0, 0, 1, infinity, 0)": style.Transform(
			style.Matrix(1, 0, 0, 1, math.Inf(1), 0),
		),
		"translate does not take auto 1px": style.Translate(style.TranslateBy(style.Auto, style.Px(1))),
		"translate does not take 1px 1px 50%": style.Translate(
			style.TranslateBy3D(style.Px(1), style.Px(1), style.Percent(50)),
		),
		"rotate does not take calc(0)":            style.Rotate(style.RotateBy(style.Dim{})),
		"rotate does not take NaN 0 0 90deg":      style.Rotate(style.RotateAbout(math.NaN(), 0, 0, style.Deg(90))),
		"scale does not take 1 -infinity":         style.Scale(style.ScaleBy(1, math.Inf(-1))),
		"transform-origin does not take auto 50%": style.TransformOrigin(style.FromEnd(style.Auto), style.Centered),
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
