package css_test

import (
	"math"
	"testing"

	"github.com/lantervale/ember/ui/style"
)

// shapedGradientDeclarations are gradients going to a side or a corner, round or to
// an extent, round a centre, or mixed in a named space, by the text of each.
func shapedGradientDeclarations() map[string]style.Declaration {
	red, blue := style.RGB(255, 0, 0), style.RGB(0, 0, 255)
	stops := []style.ColorStop{style.Stop(red), style.Stop(blue)}
	linear := func(line style.GradientLine) style.Declaration {
		return style.BackgroundImage(style.LinearGradient(line, stops...))
	}
	radial := func(shape style.RadialShape) style.Declaration {
		return style.BackgroundImage(style.RadialGradient(shape, stops...))
	}
	conic := func(start style.ConicStart, stops ...style.AngleStop) style.Declaration {
		if len(stops) == 0 {
			stops = []style.AngleStop{style.ConicStop(red), style.ConicStop(blue)}
		}

		return style.BackgroundImage(style.ConicGradient(start, stops...))
	}
	colours := "rgb(255, 0, 0), rgb(0, 0, 255))"

	return map[string]style.Declaration{
		"background-image: linear-gradient(to top, " + colours:          linear(style.ToTop),
		"background-image: linear-gradient(to right, " + colours:        linear(style.ToRight),
		"background-image: linear-gradient(to left, " + colours:         linear(style.ToLeft),
		"background-image: linear-gradient(to left top, " + colours:     linear(style.ToTopLeft),
		"background-image: linear-gradient(to right top, " + colours:    linear(style.ToTopRight),
		"background-image: linear-gradient(to left bottom, " + colours:  linear(style.ToBottomLeft),
		"background-image: linear-gradient(to right bottom, " + colours: linear(style.ToBottomRight),
		"background-image: linear-gradient(90deg, " + colours:           linear(style.Along(style.Turn(0.25))),
		"background-image: linear-gradient(45deg, " + colours:           linear(style.Along(style.Grad(50))),
		"background-image: linear-gradient(180deg, " + colours:          linear(style.Along(style.Rad(math.Pi))),
		"background-image: linear-gradient(in srgb, " + colours:         linear(style.ToBottom.In(style.MixSRGB)),
		"background-image: linear-gradient(to top in display-p3, " + colours: linear(
			style.ToTop.In(style.MixDisplayP3),
		),
		"background-image: linear-gradient(45deg in oklch longer hue, " + colours: linear(
			style.Along(style.Deg(45)).InHue(style.MixOklch, style.HueLonger),
		),
		"background-image: radial-gradient(circle, " + colours: radial(style.Circle),
		"background-image: radial-gradient(20px, " + colours:   radial(style.CircleOf(style.Px(20))),
		"background-image: radial-gradient(2em 30%, " + colours: radial(
			style.EllipseOf(style.Em(2), style.Percent(30)),
		),
		"background-image: radial-gradient(20px 30px at 0% 50%, " + colours: radial(
			style.EllipseOf(style.Px(20), style.Px(30)).At(style.AtStart, style.Centered),
		),
		"background-image: linear-gradient(rgb(255, 0, 0), 20%, rgb(0, 0, 255))": style.BackgroundImage(
			style.LinearGradient(style.ToBottom, style.Stop(red), style.Hint(style.Percent(20)), style.Stop(blue)),
		),
		"background-image: linear-gradient(to right, rgb(255, 0, 0), 1em, rgb(0, 0, 255))": style.BackgroundImage(
			style.LinearGradient(style.ToRight, style.Stop(red), style.Hint(style.Em(1)), style.Stop(blue)),
		),
		"background-image: conic-gradient(rgb(255, 0, 0), 90deg, rgb(0, 0, 255))": conic(
			style.FromTop,
			style.ConicStop(red),
			style.ConicHint(style.Deg(90)),
			style.ConicStop(blue),
		),
		"background-image: radial-gradient(closest-side, " + colours:         radial(style.EllipseTo(style.ClosestSide)),
		"background-image: radial-gradient(circle farthest-side, " + colours: radial(style.CircleTo(style.FarthestSide)),
		"background-image: radial-gradient(closest-corner at 0% 50%, " + colours: radial(
			style.EllipseTo(style.ClosestCorner).At(style.AtStart, style.Centered),
		),
		"background-image: radial-gradient(at right 10px bottom 20%, " + colours: radial(
			style.Ellipse.At(style.FromEnd(style.Px(10)), style.FromEnd(style.Percent(20))),
		),
		"background-image: radial-gradient(circle at 100% 50% in hsl decreasing hue, " + colours: radial(
			style.Circle.At(style.AtEnd, style.Centered).InHue(style.MixHSL, style.HueDecreasing),
		),
		"background-image: conic-gradient(" + colours:             conic(style.FromTop),
		"background-image: conic-gradient(from 90deg, " + colours: conic(style.From(style.Deg(90))),
		"background-image: conic-gradient(at 20px 50%, " + colours: conic(
			style.FromTop.At(style.FromStart(style.Px(20)), style.Centered),
		),
		"background-image: conic-gradient(from 45deg at 50% 50% in oklab, " + colours: conic(
			style.From(style.Grad(50)).At(style.Centered, style.Centered).In(style.MixOklab),
		),
		"background-image: conic-gradient(rgb(255, 0, 0) 0deg, rgb(0, 0, 255) 180deg)": conic(
			style.FromTop,
			style.ConicStopAt(red, style.Deg(0)),
			style.ConicStopAt(blue, style.Turn(0.5)),
		),
		"mask-image: conic-gradient(from 90deg, " + colours: style.MaskImage(
			style.ConicGradient(style.From(style.Turn(0.25)), style.ConicStop(red), style.ConicStop(blue)),
		),
	}
}

func TestAShapedGradientWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, shapedGradientDeclarations())
}

// refusedShapedGradients are shaped gradients CSS has no value for, by what their
// text would be: a hue method in a space with no hue, and too few stops.
func refusedShapedGradients() map[string]style.Declaration {
	red := style.RGB(255, 0, 0)
	hueless := style.LinearGradient(style.ToTop.InHue(style.MixSRGB, style.HueLonger), style.Stop(red), style.Stop(red))
	alone := style.ConicGradient(style.FromTop, style.ConicStop(red))
	empty := style.RadialGradient(style.CircleTo(style.ClosestSide))

	hued := "background-image: linear-gradient(to top in srgb longer hue, rgb(255, 0, 0), rgb(255, 0, 0))"
	nowhere := style.LinearGradient(style.ToBottom.In(style.MixSpace("nowhere")), style.Stop(red), style.Stop(red))
	offTheBox := style.RadialGradient(style.Ellipse.At(style.FromStart(style.Auto), style.Centered),
		style.Stop(red), style.Stop(red))
	offTheTurn := style.ConicGradient(style.FromTop, style.ConicStopAt(red, style.Dim{}), style.ConicStop(red))
	widePercent := style.RadialGradient(style.CircleOf(style.Percent(0)), style.Stop(red), style.Stop(red))
	summedPercent := style.RadialGradient(style.CircleOf(style.Sum(style.Px(10), style.Percent(5))),
		style.Stop(red), style.Stop(red))
	belowNothing := style.RadialGradient(style.EllipseOf(style.Px(-20), style.Px(20)), style.Stop(red), style.Stop(red))
	hintFirst := style.LinearGradient(style.ToBottom, style.Hint(style.Percent(20)), style.Stop(red), style.Stop(red))
	hintsInARow := style.LinearGradient(style.ToBottom,
		style.Stop(red), style.Hint(style.Percent(20)), style.Hint(style.Percent(30)), style.Stop(red))

	return map[string]style.Declaration{
		hued: style.BackgroundImage(hueless),
		"background-image: conic-gradient(rgb(255, 0, 0))":       style.BackgroundImage(alone),
		"background-image: radial-gradient(circle closest-side)": style.BackgroundImage(empty),
		"background-image: linear-gradient(in nowhere, rgb(255, 0, 0), rgb(255, 0, 0))": style.BackgroundImage(
			nowhere,
		),
		"background-image: radial-gradient(at auto 50%, rgb(255, 0, 0), rgb(255, 0, 0))": style.BackgroundImage(
			offTheBox,
		),
		"background-image: conic-gradient(rgb(255, 0, 0) calc(0), rgb(255, 0, 0))": style.BackgroundImage(
			offTheTurn,
		),
		"background-image: radial-gradient(0%, rgb(255, 0, 0), rgb(255, 0, 0))": style.BackgroundImage(widePercent),
		"background-image: radial-gradient(calc(10px + 5%), rgb(255, 0, 0), rgb(255, 0, 0))": style.BackgroundImage(
			summedPercent,
		),
		"background-image: radial-gradient(-20px 20px, rgb(255, 0, 0), rgb(255, 0, 0))": style.BackgroundImage(
			belowNothing,
		),
		"background-image: linear-gradient(20%, rgb(255, 0, 0), rgb(255, 0, 0))": style.BackgroundImage(hintFirst),
		"background-image: linear-gradient(rgb(255, 0, 0), 20%, 30%, rgb(255, 0, 0))": style.BackgroundImage(
			hintsInARow,
		),
	}
}

func TestASheetDropsFromGoTheShapedGradientsATextDoesNotTake(t *testing.T) {
	t.Parallel()

	for text, declaration := range refusedShapedGradients() {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			assertKeptAsWritten(t, text, declaration)
		})
	}
}
