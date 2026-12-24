package css //nolint:testpackage // reads computed styles off dom with the package's test helpers

import (
	"testing"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func TestShapeOutsideIsWrittenAsChromeWritesIt(t *testing.T) {
	for in, want := range map[string]string{
		"circle() margin-box":                              "circle()",
		"circle() border-box":                              "circle() border-box",
		"content-box ellipse(60% closest-side at 50% 50%)": "ellipse(60% closest-side at 50% 50%) content-box",
		"margin-box":                                       "margin-box",
		"padding-box":                                      "padding-box",
		"rect(0px 3em 2% 1px)":                             "inset(0px calc(100% - 30px) 98% 1px)",
		"polygon(evenodd, 1px 2px, 3px 4px, 5px 6px) margin-box": "polygon(evenodd, 1px 2px, 3px 4px, 5px 6px)",
	} {
		d := el(dom.Div, "d")
		d.SetAttr("style", "font-size: 10px; shape-outside: "+in)
		if warns := cascade.Compute(page(d), nil); len(warns) > 0 {
			t.Fatalf("%s: %s", in, warnings(warns))
		}

		got := shapeOutsideText(styleOf(d))

		if got != want {
			t.Errorf("%s: %q, want %q", in, got, want)
		}
	}
}

func TestShapeOutsideRefusesWhatChromeDoes(t *testing.T) {
	for _, in := range []string{"fill-box", "circle() circle()", "margin-box border-box", "nonsense", "circle(-5px)"} {
		_, warns := Parse("t.css", "div { shape-outside: "+in+" }")
		if len(warns) != 1 {
			t.Errorf("%s: warnings %v, want one", in, warns)
		}
	}
}

func TestShapeOutsideTakesAnImageAsNoShape(t *testing.T) {
	d := el(dom.Div, "d")
	d.SetAttr("style", "shape-outside: linear-gradient(red, blue)")
	if warns := cascade.Compute(page(d), nil); len(warns) > 0 {
		t.Fatal(warnings(warns))
	}

	if s := styleOf(d); !s.ShapeOutside.None() {
		t.Errorf("an image: %+v, want no shape", s.ShapeOutside)
	}
}

func TestShapeMarginAndThresholdCompute(t *testing.T) {
	d := el(dom.Div, "d")
	d.SetAttr("style", "font-size: 10px; shape-margin: 2em; shape-image-threshold: 300%")
	cascade.Compute(page(d), nil)
	s := styleOf(d)

	if s.ShapeMargin != computed.Px(20) {
		t.Errorf("shape-margin: %+v, want 20px", s.ShapeMargin)
	}
	if got := shapeImageThresholdText(s); got != "1" {
		t.Errorf("shape-image-threshold: %s, want 1", got)
	}
}
