package css_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

const belowZeroPage = `
	body { margin: 0; width: 400px }
	.box {
		border: 0 solid;
		column-rule-style: solid;
		outline-style: solid;
		row-rule-style: solid;
	}`

// belowZeroBox is a box of two lines under rule, laid out in a body 400 px
// wide.
func belowZeroBox(rule string) (*ui.Document, *ui.Node) {
	box := html.Div(
		ui.Class("box"),
		html.Div(ui.Text("one")),
		html.Div(ui.Text("two")),
	)
	doc := usual.Document(css.CSS(belowZeroPage + ".box { " + rule + " }"))
	doc.Body().Append(box)
	doc.Layout(geom.V2(400, 300))

	return doc, box
}

func TestACalculationBelowZeroComputesToZeroWhereNoNegativeIsTaken(t *testing.T) {
	const below = "calc(10px - 40px)"

	cases := []struct{ property, value, want string }{
		{"width", below, "0px"},
		{"height", below, "0px"},
		{"min-width", below, "0px"},
		{"min-height", below, "0px"},
		{"max-width", below, "0px"},
		{"max-height", below, "0px"},
		{"padding-top", below, "0px"},
		{"padding-right", below, "0px"},
		{"padding-bottom", below, "0px"},
		{"padding-left", below, "0px"},
		{"padding-left", "calc(5% - 10%)", "0px"},
		{"padding-left", "calc(5% - 40px)", "0px"},
		{"padding-left", "min(5% - 40px, 10px)", "0px"},
		{"scroll-padding-top", below, "0px"},
		{"border-top-width", below, "0px"},
		{"border-right-width", below, "0px"},
		{"border-bottom-width", below, "0px"},
		{"border-left-width", below, "0px"},
		{"outline-width", below, "0px"},
		{"column-rule-width", below, "0px"},
		{"row-rule-width", below, "0px"},
		{"-webkit-text-stroke-width", below, "0px"},
		{"border-top-left-radius", below, "0px"},
		{"border-top-right-radius", "calc(5% - 10%)", "0%"},
		{"border-spacing", below, "0px"},
		{"row-gap", below, "0px"},
		{"column-gap", below, "0px"},
		{"flex-basis", below, "0px"},
		{"column-width", below, "0px"},
		{"column-height", below, "0px"},
		{"background-size", below + " 5px", "0px 5px"},
		{"fit-tolerance", below, "0px"},
		{"box-shadow", "red 1px 2px " + below, "#ff0000 1px 2px 0px 0px"},
		{"text-shadow", "red 1px 2px " + below, "#ff0000 1px 2px 0px"},
		{"filter", "blur(" + below + ")", "blur(0px)"},
		{"filter", "brightness(calc(1 - 3))", "brightness(0)"},
		{"filter", "drop-shadow(red 1px 2px " + below + ")", "drop-shadow(#ff0000 1px 2px 0px)"},
		{"backdrop-filter", "blur(" + below + ")", "blur(0px)"},
		{"perspective", below, "0px"},
		{"tab-size", below, "0px"},
		{"line-height", below, "0px"},
		{"font-size", below, "0px"},
		{"font-size", "calc(5% - 10%)", "0px"},
		{"border-image-width", below, "0px"},
		{"border-image-outset", below, "0px"},
		{"mask-border-width", below, "0px"},
		{"mask-border-outset", below, "0px"},
		{"contain-intrinsic-width", below, "0px"},
		{"shape-margin", below, "0px"},
		{"clip-path", "circle(" + below + ")", "circle(0px)"},
		{"clip-path", "inset(1px round " + below + ")", "inset(1px)"},
		{"grid-auto-columns", below, "0px"},
	}
	for _, c := range cases {
		t.Run(c.property+" "+c.value, func(t *testing.T) {
			doc, box := belowZeroBox(c.property + ": " + c.value)

			got, _ := css.ComputedValue(doc, box, c.property)
			if got != c.want {
				t.Errorf("%s: %s computes to %q, want %q", c.property, c.value, got, c.want)
			}
		})
	}
}

func TestACalculationBelowZeroStaysNegativeWhereOneIsTaken(t *testing.T) {
	for _, property := range []string{
		"margin-left",
		"outline-offset",
		"overflow-clip-margin",
		"letter-spacing",
		"scroll-margin-top",
		"text-indent",
		"text-decoration-thickness",
	} {
		t.Run(property, func(t *testing.T) {
			doc, box := belowZeroBox(property + ": calc(10px - 40px)")

			got, _ := css.ComputedValue(doc, box, property)
			if got != "-30px" {
				t.Errorf("%s computes to %q, want -30px", property, got)
			}
		})
	}
}

func TestACalculationBelowZeroLaysOutAsZero(t *testing.T) {
	const wholeWidth, twoLines, line = 400, 36, 18

	first := geom.Rect{W: wholeWidth, H: line}
	cases := []struct {
		rule       string
		box, first geom.Rect
	}{
		{"padding-top: calc(10px - 40px)", geom.Rect{W: wholeWidth, H: twoLines}, first},
		{"padding-left: calc(5% - 40px)", geom.Rect{W: wholeWidth, H: twoLines}, first},
		{"padding-left: min(5% - 40px, 10px)", geom.Rect{W: wholeWidth, H: twoLines}, first},
		{"border-width: calc(10px - 40px)", geom.Rect{W: wholeWidth, H: twoLines}, first},
		{"width: calc(5% - 40px)", geom.Rect{H: twoLines}, geom.Rect{H: line}},
	}
	for _, c := range cases {
		t.Run(c.rule, func(t *testing.T) {
			_, box := belowZeroBox(c.rule)
			firstLine := box.Children()[0]

			if dom.BorderBoxOf(box) != c.box {
				t.Errorf("the box is %v, want %v", dom.BorderBoxOf(box), c.box)
			}
			if dom.BorderBoxOf(firstLine) != c.first {
				t.Errorf("its first line is %v, want %v", dom.BorderBoxOf(firstLine), c.first)
			}
		})
	}
}

func TestAGridColumnBelowZeroTakesNoWidth(t *testing.T) {
	for _, column := range []string{"calc(10px - 40px)", "calc(5% - 40px)", "minmax(calc(10px - 40px), calc(5px - 9px))"} {
		t.Run(column, func(t *testing.T) {
			_, box := belowZeroBox("display: grid; grid-template-columns: " + column + " 1fr")

			second := dom.BorderBoxOf(box.Children()[1])
			if second.X != 0 || second.W != 400 {
				t.Errorf("the second column starts at %v and is %v wide, want 0 and 400", second.X, second.W)
			}
		})
	}
}

func TestAPaddingBelowZeroThroughAVariableLaysOutAsZero(t *testing.T) {
	_, box := belowZeroBox("--gap: 10px; padding-left: calc(var(--gap) - 40px)")

	first := dom.BorderBoxOf(box.Children()[0])
	if first.X != 0 || first.W != 400 {
		t.Errorf("the first line starts at %v and is %v wide, want 0 and 400", first.X, first.W)
	}
}

func TestACalcSizeTakesALengthOffTheSizeOfItsContent(t *testing.T) {
	cases := []struct {
		width string
		want  float32
	}{
		{"calc-size(fit-content, size - 40px)", 60},
		{"calc-size(fit-content, size * 2 - 10%)", 160},
		{"calc-size(max-content, size - 40px)", 60},
		{"calc-size(fit-content, size - 140px)", 0},
		{"calc-size(100px, size - 140px)", 0},
	}
	for _, c := range cases {
		t.Run(c.width, func(t *testing.T) {
			content := html.Div(css.Style("width: 100px; height: 10px"))
			box := html.Div(ui.Class("box"), content)
			doc := usual.Document(css.CSS(belowZeroPage + ".box { width: " + c.width + " }"))
			doc.Body().Append(box)
			doc.Layout(geom.V2(400, 300))

			if got := doc.BorderBox(box).W; got != c.want {
				t.Errorf("the box is %v wide, want %v", got, c.want)
			}
		})
	}
}
