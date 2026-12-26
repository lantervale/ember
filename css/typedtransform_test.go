package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// transformDeclarations are the transforms Go writes, by the text of each.
func transformDeclarations() map[string]style.Declaration {
	quarter, back := style.Deg(90), style.Deg(-22.5)
	near, half := style.Px(12.5), style.Percent(50)
	one := style.Transform[style.TransformFunction]

	return map[string]style.Declaration{
		"transform: rotate(90deg)":                  one(style.RotateZ(quarter)),
		"transform: rotateX(90deg)":                 one(style.RotateX(quarter)),
		"transform: rotateY(-22.5deg)":              one(style.RotateY(back)),
		"transform: rotate3d(1, 0.5, -2, 90deg)":    one(style.Rotate3D(1, 0.5, -2, quarter)),
		"transform: translateX(12.5px)":             one(style.TranslateX(near)),
		"transform: translateX(-1px)":               one(style.TranslateX(style.Px(-1))),
		"transform: translateY(50%)":                one(style.TranslateY(half)),
		"transform: translateY(0%)":                 one(style.TranslateY(style.Percent(0))),
		"transform: translate(50%, 2em)":            one(style.TranslateXY(half, style.Em(2))),
		"transform: translateZ(1rem)":               one(style.TranslateZ(style.Rem(1))),
		"transform: translate3d(12.5px, 50%, 0px)":  one(style.Translate3D(near, half, style.Px(0))),
		"transform: scaleX(-1)":                     one(style.ScaleX(-1)),
		"transform: scaleY(0.5)":                    one(style.ScaleY(0.5)),
		"transform: scale(2, 0.1)":                  one(style.ScaleXY(2, 0.1)),
		"transform: scaleZ(3)":                      one(style.ScaleZ(3)),
		"transform: scale3d(1, 2, 3)":               one(style.Scale3D(1, 2, 3)),
		"transform: skew(30deg, -22.5deg)":          one(style.Skew(style.Deg(30), back)),
		"transform: skewX(-22.5deg)":                one(style.SkewX(back)),
		"transform: skewY(-22.5deg)":                one(style.SkewY(back)),
		"transform: matrix(1, 0.2, 0, 1, 12.5, -4)": one(style.Matrix(1, 0.2, 0, 1, 12.5, -4)),
		"transform: matrix3d(1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 10, 20, 30, 1)": one(
			style.Matrix3D([16]float64{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 10, 20, 30, 1}),
		),
		"transform: rotate(90deg) translateX(12.5px)": style.Transform(style.Transforms(
			style.RotateZ(quarter),
			style.TranslateX(near),
		)),
		"transform: translateX(calc(100% - 4px))": one(
			style.TranslateX(style.Sum(style.Percent(100), style.Px(-4))),
		),
		"transform: none":    style.Transform(style.TransformNone),
		"transform: inherit": style.Transform(style.Inherit),

		"translate: 12.5px 50%":     style.Translate(style.TranslateBy(near, half)),
		"translate: 12.5px 50% 1em": style.Translate(style.TranslateBy3D(near, half, style.Em(1))),
		"translate: none":           style.Translate(style.TranslateNone),
		"translate: unset":          style.Translate(style.Unset),

		"rotate: 90deg":          style.Rotate(style.RotateBy(quarter)),
		"rotate: x 90deg":        style.Rotate(style.RotateAbout(1, 0, 0, quarter)),
		"rotate: y -22.5deg":     style.Rotate(style.RotateAbout(0, 1, 0, back)),
		"rotate: 1 0.1 -2 90deg": style.Rotate(style.RotateAbout(1, 0.1, -2, quarter)),
		"rotate: none":           style.Rotate(style.RotateNone),
		"rotate: inherit":        style.Rotate(style.Inherit),
		"scale: 2 0.1":           style.Scale(style.ScaleBy(2, 0.1)),
		"scale: 2 0.1 -1":        style.Scale(style.ScaleBy3D(2, 0.1, -1)),
		"scale: none":            style.Scale(style.ScaleNone),
		"scale: initial":         style.Scale(style.Initial),

		"transform-origin: 0% 100%": style.TransformOrigin(style.AtStart, style.AtEnd),
		"transform-origin: 12.5px 50%": style.TransformOrigin(
			style.FromStart(near),
			style.Centered,
		),
		"transform-origin: calc(100% - 12.5px) 80%": style.TransformOrigin(
			style.FromEnd(near),
			style.FromEnd(style.Percent(20)),
		),
	}
}

func TestATransformWrittenInGoSaysWhatItsTextDoes(t *testing.T) {
	t.Parallel()

	saysAsWritten(t, transformDeclarations())
}

// What a text gives stands on an element given its declaration alone, a turn by a plain
// 0 too, which Go does not write.
func TestATransformReadFromATextAndGivenAloneIsKept(t *testing.T) {
	t.Parallel()
	declared, warns := css.ParseInline("transform: translateX(3px) rotate(0)")
	require.Empty(t, warns)
	box := html.Div(ui.Styled(declared[0]))
	doc := usual.Document()
	doc.Body().Append(box)
	doc.Layout(geom.V2(400, 300))

	drawn, _ := css.ComputedValue(doc, box, "transform")

	assert.Equal(t, "matrix(1, 0, 0, 1, 3, 0)", drawn)
	assert.Empty(t, doc.Warnings())
}

// positionsDeclarations are where a background's pictures stand, by the text of the
// shorthand.
func positionsDeclarations() map[string]style.Group {
	corner := style.PlaceOf(style.FromStart(style.Px(0)), style.FromStart(style.Px(0)))
	nudged := style.PlaceOf(style.FromStart(style.Px(8)), style.FromStart(style.Px(6)))
	far := style.PlaceOf(style.FromEnd(style.Px(4)), style.AtStart)

	return map[string]style.Group{
		"0 0, 8px 6px":     style.BackgroundPositions(corner, nudged),
		"8px 6px":          style.BackgroundPositions(nudged),
		"right 4px top 0%": style.BackgroundPositions(far),
		"0% 0%":            style.BackgroundPositions(),
	}
}

func TestBackgroundPositionsWrittenInGoAreThoseOfTheirText(t *testing.T) {
	t.Parallel()

	for text, group := range positionsDeclarations() {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			inText, warns := css.Parse("item", "p { background-position: "+text+" }")
			require.Empty(t, warns)

			inGo, refused := cascade.SheetOf("item", style.Rule(selector.Tag("p"), group))

			require.Empty(t, refused)
			for _, name := range []string{"background-position-x", "background-position-y"} {
				assert.Equal(t, computedUnder(inText, name), computedUnder(inGo, name), name)
			}
		})
	}
}
