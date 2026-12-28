package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

func TestAComputedValueIsTheTransitionsValueWhileItRuns(t *testing.T) {
	box := html.Div(css.Style("width: 100px"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	css.SetStyle(box, "width: 200px; transition: width 100s linear -50s")
	value, _ := css.ComputedValue(d, box, "width")

	assert.Equal(t, "150px", value, "halfway from 100px to 200px")
}

func TestAComputedValueIsTheAnimationsValueWhileItRuns(t *testing.T) {
	sheet := "@keyframes grow { from { text-indent: 10px } to { text-indent: 30% } }\n" +
		"div { animation: grow 100s linear -25s }"
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "text-indent")

	assert.Equal(t, "calc(7.5% + 7.5px)", value, "a quarter of the way from 10px to 30%")
}

func TestAComputedClipPathIsTheShapeWhileItMoves(t *testing.T) {
	box := html.Div(css.Style("clip-path: circle(10px at 25px 75%)"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	css.SetStyle(box, "clip-path: circle(50px at 50px center); transition: clip-path 100s linear -30s")
	value, _ := css.ComputedValue(d, box, "clip-path")

	assert.Equal(t, "circle(22px at 32.5px 67.5%)", value, "30% of the way")
}

func TestAComputedClipPathIsWrittenAsItMovesWhenStill(t *testing.T) {
	box := html.Div(css.Style("clip-path: ellipse(closest-side farthest-side at 50px center)"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "clip-path")

	assert.Equal(t, "ellipse(closest-side farthest-side at 50px 50%)", value)
}

func TestAComputedValueIsTheDeclaredOneOnceNothingMovesIt(t *testing.T) {
	box := html.Div(css.Style("width: 10em; font-size: 10px"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "width")

	assert.Equal(t, "100px", value)
}

func TestAFlexItemsNumbersAreTheTransitionsValuesWhileItRuns(t *testing.T) {
	box := html.Div(css.Style("flex-grow: 1; flex-shrink: 1; order: 10"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	css.SetStyle(box, "flex-grow: 2; flex-shrink: 3; order: 20; transition: all 100s linear -30s")
	grow, _ := css.ComputedValue(d, box, "flex-grow")
	shrink, _ := css.ComputedValue(d, box, "flex-shrink")
	order, _ := css.ComputedValue(d, box, "order")

	assert.Equal(t, "1.3", grow, "30% of the way from 1 to 2")
	assert.Equal(t, "1.6", shrink, "30% of the way from 1 to 3")
	assert.Equal(t, "13", order, "30% of the way from 10 to 20")
}

func TestAColumnCountAndRuleWidthAreTheAnimationsValuesWhileItRuns(t *testing.T) {
	sheet := "@keyframes more { from { column-count: 2; column-rule-width: 10px } " +
		"to { column-count: 6; column-rule-width: 20px } }\n" +
		"div { column-rule-style: solid; animation: more 100s linear -50s }"
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	count, _ := css.ComputedValue(d, box, "column-count")
	width, _ := css.ComputedValue(d, box, "column-rule-width")

	assert.Equal(t, "4", count, "halfway from 2 to 6")
	assert.Equal(t, "15px", width, "halfway from 10px to 20px")
}

func TestAStillColumnCountIsWrittenAsDeclared(t *testing.T) {
	box := html.Div(css.Style("column-count: auto"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "column-count")

	assert.Equal(t, "auto", value)
}

func TestARuleInsetIsTheTransitionsValueWhileItRuns(t *testing.T) {
	box := html.Div(css.Style("column-rule-inset-cap-start: 10px"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	css.SetStyle(box, "column-rule-inset-cap-start: 50%; transition: all 100s linear -50s")
	value, _ := css.ComputedValue(d, box, "column-rule-inset-cap-start")

	assert.Equal(t, "calc(25% + 5px)", value, "halfway from 10px to 50%")
}

func TestAComputedColourIsTheTransitionsColourWhileItRuns(t *testing.T) {
	longhands := []string{
		"color",
		"background-color",
		"border-top-color",
		"border-right-color",
		"border-bottom-color",
		"border-left-color",
		"outline-color",
		"text-decoration-color",
		"column-rule-color",
		"row-rule-color",
		"caret-color",
		"accent-color",
		"-webkit-text-stroke-color",
		"-webkit-text-fill-color",
	}
	for _, name := range longhands {
		box := html.Div(css.Style(name + ": red"))
		d := usual.Document()
		d.Body().Append(box)
		d.Layout(geom.V2(800, 600))

		css.SetStyle(box, name+": blue; transition: "+name+" 100s linear -50s")
		value, _ := css.ComputedValue(d, box, name)

		assert.Equal(t, "#800080", value, name+" halfway from red to blue")
	}
}

func TestAFitToleranceIsTheTransitionsValueWhileItRuns(t *testing.T) {
	box := html.Div(css.Style("fit-tolerance: 10px"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	css.SetStyle(box, "fit-tolerance: 50px; transition: all 100s linear -25s")
	value, _ := css.ComputedValue(d, box, "fit-tolerance")

	assert.Equal(t, "20px", value, "a quarter of the way from 10px to 50px")
}

// A box that is no grid container reads its template; a grid reads its
// tracks as laid out.
func TestGridTracksAreTheTransitionsValuesWhileItRuns(t *testing.T) {
	box := html.Div(css.Style("grid-template-columns: [a] 10px repeat(2, [b] 1fr minmax(10px, 2fr))"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	css.SetStyle(box, "grid-template-columns: [a] 30px repeat(2, [b] 3fr minmax(30px, 4fr)); "+
		"grid-template-rows: 10px; transition: all 100s linear -50s")
	columns, _ := css.ComputedValue(d, box, "grid-template-columns")

	assert.Equal(t, "[a] 20px repeat(2, [b] 2fr minmax(20px, 3fr))", columns, "halfway, names flipping")
}

func TestAStillGridTemplateIsWrittenAsDeclared(t *testing.T) {
	box := html.Div(css.Style("grid-template-rows: [x] 1fr [y]"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	rows, _ := css.ComputedValue(d, box, "grid-template-rows")

	assert.Equal(t, "[x] 1fr [y]", rows)
}

func TestAnOutlinesWidthAndOffsetAreTheTransitionsValuesWhileItRuns(t *testing.T) {
	box := html.Div(css.Style("outline: solid 0px; outline-offset: -5px"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	css.SetStyle(box, "outline: solid 10px; outline-offset: 15px; transition: all 100s linear -30s")
	width, _ := css.ComputedValue(d, box, "outline-width")
	offset, _ := css.ComputedValue(d, box, "outline-offset")

	assert.Equal(t, "3px", width, "30% of the way from 0px to 10px")
	assert.Equal(t, "1px", offset, "30% of the way from -5px to 15px")
}

func TestABordersWidthsAndRadiiAreTheTransitionsValuesWhileItRuns(t *testing.T) {
	box := html.Div(css.Style("border: solid 0px; border-radius: 0px"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	css.SetStyle(box, "border: solid 10px; border-left-width: 20px; "+
		"border-radius: 10px 20px; transition: all 100s linear -30s")
	top, _ := css.ComputedValue(d, box, "border-top-width")
	left, _ := css.ComputedValue(d, box, "border-left-width")
	corner, _ := css.ComputedValue(d, box, "border-top-left-radius")
	other, _ := css.ComputedValue(d, box, "border-top-right-radius")

	assert.Equal(t, "3px", top, "30% of the way from 0px to 10px")
	assert.Equal(t, "6px", left, "30% of the way from 0px to 20px")
	assert.Equal(t, "3px", corner, "30% of the way from 0px to 10px, one radius for both")
	assert.Equal(t, "6px", other, "30% of the way from 0px to 20px")
}

func TestABorderWidthAnimationAddsToTheUnderlyingWidth(t *testing.T) {
	sheet := "@keyframes widen { from { border-top-width: 100px } to { border-top-width: 200px } }\n" +
		"div { border-top-width: 50px; animation: widen 100s linear -50s; animation-composition: add }"
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "border-top-width")

	assert.Equal(t, "200px", value, "50px added to halfway from 100px to 200px, with no border-style")
}

func TestACaretOrAccentColourMovingFromAutoIsReadAuto(t *testing.T) {
	box := html.Div(css.Style("caret-color: auto; accent-color: auto"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	css.SetStyle(box, "caret-color: green; accent-color: green; transition: all 100s linear -30s allow-discrete")
	caret, _ := css.ComputedValue(d, box, "caret-color")
	accent, _ := css.ComputedValue(d, box, "accent-color")

	assert.Equal(t, "auto", caret, "auto flips to green halfway")
	assert.Equal(t, "auto", accent, "auto flips to green halfway")
}

func TestACaretColourAnimationAddsToTheUnderlyingColour(t *testing.T) {
	sheet := "@keyframes tint { from { caret-color: rgb(100, 100, 100) } to { caret-color: rgb(200, 200, 200) } }\n" +
		"div { caret-color: rgb(50, 50, 50); animation: tint 100s linear -50s; animation-composition: add }"
	box := html.Div()
	d := usual.Document(css.CSS(sheet))
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "caret-color")

	assert.Equal(t, "#c8c8c8", value, "50 added to halfway from 100 to 200")
}

func TestACaretColourMovesFromCurrentColor(t *testing.T) {
	box := html.Div(css.Style("color: black; caret-color: currentColor"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	css.SetStyle(box, "color: black; caret-color: rgb(0, 100, 0); transition: caret-color 100s linear -30s")
	value, _ := css.ComputedValue(d, box, "caret-color")

	assert.Equal(t, "#001e00", value, "30% of the way from black to rgb(0, 100, 0)")
}

func TestALaidOutTransformResolvesItsPercentagesAgainstItsBox(t *testing.T) {
	box := html.Div(css.Style("width: 200px; height: 100px; transform: translate(50%, 10%) rotate(0deg)"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "transform")

	assert.Equal(t, "matrix(1, 0, 0, 1, 100, 10)", value)
}

func TestAMovingTransformResolvesItsPercentagesAgainstItsBox(t *testing.T) {
	box := html.Div(css.Style("width: 100px; height: 100px; transform: translateY(70%)"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	css.SetStyle(box, "width: 100px; height: 100px; transform: translateY(90%); transition: transform 100s linear -25s")
	value, _ := css.ComputedValue(d, box, "transform")

	assert.Equal(t, "matrix(1, 0, 0, 1, 0, 75)", value, "a quarter of the way from 70% to 90% of 100px")
}

func TestABorderImageWidthIsTheTransitionsValueWhileItRuns(t *testing.T) {
	box := html.Div(css.Style("border-image-width: 10px 2"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	css.SetStyle(box, "border-image-width: 20px 4; transition: border-image-width 100s linear -50s")
	value, _ := css.ComputedValue(d, box, "border-image-width")

	assert.Equal(t, "15px 3", value, "halfway from 10px 2 to 20px 4")
}

func TestABorderImageRepeatIsWrittenAsFewAsSayIt(t *testing.T) {
	box := html.Div(css.Style("border-image-repeat: round round"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "border-image-repeat")

	assert.Equal(t, "round", value)
}

func TestAStillBorderImageWidthKeepsItsPercentage(t *testing.T) {
	box := html.Div(css.Style("border-image-width: calc(20% + 10px)"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "border-image-width")

	assert.Equal(t, "calc(20% + 10px)", value)
}

func TestALaidOutOriginIsInPixelsOfItsBox(t *testing.T) {
	origins := "transform-origin: right 40% 6px; perspective-origin: right 10% bottom 20px"
	box := html.Div(css.Style("width: 200px; height: 300px; " + origins))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	transform, _ := css.ComputedValue(d, box, "transform-origin")
	perspective, _ := css.ComputedValue(d, box, "perspective-origin")

	assert.Equal(t, "200px 120px 6px", transform)
	assert.Equal(t, "180px 280px", perspective)
}

func TestPerspectiveIsNoneOrADistance(t *testing.T) {
	near := html.Div(css.Style("perspective: 1em; font-size: 10px"))
	flat := html.Div()
	d := usual.Document()
	d.Body().Append(near, flat)
	d.Layout(geom.V2(800, 600))

	distance, _ := css.ComputedValue(d, near, "perspective")
	none, _ := css.ComputedValue(d, flat, "perspective")

	assert.Equal(t, "10px", distance)
	assert.Equal(t, "none", none)
}

func TestAComputedGradientWritesItsMethodAndPositionAsChromeDoes(t *testing.T) {
	box := html.Div(
		css.Style("font-size: 16px; background-image: conic-gradient(in lab at left 10px top 50em, red, blue)"),
	)
	d := usual.Document(ui.BrowserSheets())
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "background-image")

	assert.Equal(t, "conic-gradient(at 10px 800px in lab, #ff0000, #0000ff)", value)
}

func TestABorderImageSliceKeepsItsPercentages(t *testing.T) {
	cases := []struct{ declaration, want string }{
		{"border-image-slice: 50% 10 fill", "50% 10 fill"},
		{"border-image-slice: 100%", "100%"},
		{"border-image-slice: 0", "0"},
		{"border-style: solid", "100%"},
	}
	for _, c := range cases {
		box := html.Div(css.Style(c.declaration))
		d := usual.Document()
		d.Body().Append(box)
		d.Layout(geom.V2(800, 600))

		value, _ := css.ComputedValue(d, box, "border-image-slice")

		assert.Equal(t, c.want, value, c.declaration)
	}
}

func TestABorderImageSliceIsTheTransitionsValueWhileItRuns(t *testing.T) {
	cases := []struct{ from, to, want string }{
		{"10%", "30%", "20%"},
		{"0", "10", "5"},
	}
	for _, c := range cases {
		box := html.Div(css.Style("border-image-slice: " + c.from))
		d := usual.Document()
		d.Body().Append(box)
		d.Layout(geom.V2(800, 600))

		css.SetStyle(box, "border-image-slice: "+c.to+"; transition: border-image-slice 100s linear -50s")
		value, _ := css.ComputedValue(d, box, "border-image-slice")

		assert.Equal(t, c.want, value, c.from+" to "+c.to)
	}
}

func TestABorderImageOutsetIsTheTransitionsValueWhileItRuns(t *testing.T) {
	cases := []struct{ from, to, want string }{
		{"0", "4", "2"},
		{"10px 2", "20px 4", "15px 3"},
	}
	for _, c := range cases {
		box := html.Div(css.Style("border-image-outset: " + c.from))
		d := usual.Document()
		d.Body().Append(box)
		d.Layout(geom.V2(800, 600))

		css.SetStyle(box, "border-image-outset: "+c.to+"; transition: border-image-outset 100s linear -50s")
		value, _ := css.ComputedValue(d, box, "border-image-outset")

		assert.Equal(t, c.want, value, c.from+" to "+c.to)
	}
}

func TestAStillBorderImageOutsetIsItsLengthsAndNumbers(t *testing.T) {
	box := html.Div(css.Style("border-image-outset: 1em 2 2"))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "border-image-outset")

	assert.Equal(t, "16px 2 2", value)
}
