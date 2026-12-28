package css_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// filterDeclarations are the filters of an element and of what is behind it, by the text
// of each.
func filterDeclarations() map[string]style.Declaration {
	orange := style.RGB(241, 90, 43)
	shadow := style.DropShadow(style.Px(3), style.Em(-1), style.Px(2), orange)
	shadowOfText := style.DropShadow(style.Px(3), style.Px(0), style.Px(0), style.CurrentColor)

	return map[string]style.Declaration{
		"filter: none":                style.Filter(),
		"filter: blur(6px)":           style.Filter(style.Blur(style.Px(6))),
		"filter: blur(0.5em)":         style.Filter(style.Blur(style.Em(0.5))),
		"filter: brightness(1.5)":     style.Filter(style.Brightness(1.5)),
		"filter: contrast(0)":         style.Filter(style.Contrast(0)),
		"filter: grayscale(1)":        style.Filter(style.Grayscale(1)),
		"filter: hue-rotate(90deg)":   style.Filter(style.HueRotate(style.Turn(0.25))),
		"filter: hue-rotate(-450deg)": style.Filter(style.HueRotate(style.Deg(-450))),
		"filter: invert(0.25)":        style.Filter(style.Invert(0.25)),
		"filter: opacity(0.5)":        style.Filter(style.FilterOpacity(0.5)),
		"filter: saturate(3)":         style.Filter(style.Saturate(3)),
		"filter: sepia(0.8)":          style.Filter(style.Sepia(0.8)),

		"filter: drop-shadow(rgb(241, 90, 43) 3px -1em 2px)": style.Filter(shadow),
		"filter: drop-shadow(3px 0px 0px)":                   style.Filter(shadowOfText),
		"filter: grayscale(1) brightness(0.8)":               style.Filter(style.Grayscale(1), style.Brightness(0.8)),

		"backdrop-filter: none":                  style.BackdropFilter(),
		"backdrop-filter: blur(6px) saturate(2)": style.BackdropFilter(style.Blur(style.Px(6)), style.Saturate(2)),
	}
}

// clipDeclarations are the shapes an element is seen through, by the text of each.
func clipDeclarations() map[string]style.Declaration {
	zero := style.Px(0)
	half := style.Percent(50)
	emptied := style.InsetShape(style.Percent(30), zero, zero, zero)
	sides := style.InsetShape(style.Px(1), style.Px(2), style.Px(3), style.Px(4))
	past := style.InsetShape(style.Px(-1), style.Em(2), style.Px(-1), style.Em(2))
	circle := style.CircleShape(half, style.Centered, style.Centered)
	fromEnd := style.CircleShape(style.Px(10), style.FromEnd(style.Px(5)), style.AtStart)
	ellipse := style.EllipseShape(style.Px(10), half, style.FromStart(style.Px(4)), style.AtEnd)
	triangle := style.PolygonShape(
		style.PointAt(half, zero),
		style.PointAt(style.Percent(100), style.Percent(100)),
		style.PointAt(zero, style.Em(3)),
	)

	return map[string]style.Declaration{
		"clip-path: none":                                 style.ClipPath(style.ClipNone),
		"clip-path: inherit":                              style.ClipPath(style.Inherit),
		"clip-path: inset(30% 0px 0px)":                   style.ClipPath(emptied),
		"clip-path: inset(1px 2px 3px 4px)":               style.ClipPath(sides),
		"clip-path: inset(-1px 2em)":                      style.ClipPath(past),
		"clip-path: inset(0px)":                           style.ClipPath(style.InsetShape(zero, zero, zero, zero)),
		"clip-path: circle(50% at 50% 50%)":               style.ClipPath(circle),
		"clip-path: circle(10px at calc(100% - 5px) 0%)":  style.ClipPath(fromEnd),
		"clip-path: ellipse(10px 50% at 4px 100%)":        style.ClipPath(ellipse),
		"clip-path: polygon(50% 0px, 100% 100%, 0px 3em)": style.ClipPath(triangle),
	}
}

func TestAnEffectInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, filterDeclarations())
	saysAsWritten(t, clipDeclarations())
}

// refusedEffects are values the types let these properties be given that CSS has no text
// for, by a text CSS refuses in their place.
func refusedEffects() map[string]style.Declaration {
	zero := style.Px(0)
	auto := style.Auto
	ten := style.Percent(10)
	black := style.RGB(0, 0, 0)
	infinite := math.Inf(1)
	centre := style.Centered
	placedNowhere := style.CircleShape(style.Px(1), style.FromStart(auto), centre)
	tooFlat := style.EllipseShape(style.Px(1), style.Percent(-1), centre, centre)

	return map[string]style.Declaration{
		"filter: blur(-1px)":                      style.Filter(style.Blur(style.Px(-1))),
		"filter: blur(10%)":                       style.Filter(style.Blur(ten)),
		"filter: blur(auto)":                      style.Filter(style.Blur(auto)),
		"filter: brightness(-1)":                  style.Filter(style.Brightness(-1)),
		"filter: contrast(none)":                  style.Filter(style.Contrast(math.NaN())),
		"filter: grayscale(infinite)":             style.Filter(style.Grayscale(infinite)),
		"filter: hue-rotate(infinite)":            style.Filter(style.HueRotate(style.Deg(infinite))),
		"filter: sepia(1) invert(-0.1)":           style.Filter(style.Sepia(1), style.Invert(-0.1)),
		"filter: drop-shadow(10% 0px 0px black)":  style.Filter(style.DropShadow(ten, zero, zero, black)),
		"filter: drop-shadow(0px auto 0px black)": style.Filter(style.DropShadow(zero, auto, zero, black)),
		"filter: drop-shadow(0px 0px -1px black)": style.Filter(style.DropShadow(zero, zero, style.Px(-1), black)),
		"filter: drop-shadow()":                   style.Filter(style.FilterFunction{Kind: 9}),
		"filter: 40":                              style.Filter(style.FilterFunction{Kind: 40}),
		"backdrop-filter: opacity(-1)":            style.BackdropFilter(style.FilterOpacity(-1)),

		"clip-path: inset(auto 0px 0px)":         style.ClipPath(style.InsetShape(auto, zero, zero, zero)),
		"clip-path: circle(-1px at 50% 50%)":     style.ClipPath(style.CircleShape(style.Px(-1), centre, centre)),
		"clip-path: circle(auto at 50% 50%)":     style.ClipPath(style.CircleShape(auto, centre, centre)),
		"clip-path: circle(1px at auto 50%)":     style.ClipPath(placedNowhere),
		"clip-path: ellipse(1px -1% at 50% 50%)": style.ClipPath(tooFlat),
		"clip-path: polygon()":                   style.ClipPath(style.PolygonShape()),
		"clip-path: polygon(0px auto)":           style.ClipPath(style.PolygonShape(style.PointAt(zero, auto))),
	}
}

func TestASheetDropsFromGoTheEffectATextDoesNotTake(t *testing.T) {
	t.Parallel()

	for text, declaration := range refusedEffects() {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			assertKeptAsWritten(t, text, declaration)
		})
	}
}

// A blur never given a radius is CSS's blur(), of none.
func TestAFilterMadeWithoutAFunctionBlursNothing(t *testing.T) {
	t.Parallel()

	said, err := css.RuleText(style.Rule(selector.Any(), style.Filter(style.FilterFunction{})))

	require.NoError(t, err)
	assert.Equal(t, "* { filter: blur(); }", said)
}
