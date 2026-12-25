package css //nolint:testpackage // reads computed styles off dom with the package's test helpers

import (
	"testing"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
)

func TestAFilterListIsWrittenAsChromeWritesIt(t *testing.T) {
	for in, want := range map[string]string{
		"none":                                     "none",
		"blur(1em) brightness(50%)":                "blur(10px) brightness(0.5)",
		"hue-rotate(0.25turn) opacity(1)":          "hue-rotate(90deg) opacity(1)",
		"hue-rotate(calc(sign(1em - 1px) * 2deg))": "hue-rotate(2deg)",
		"drop-shadow(1px 2px)":                     "drop-shadow(#000000 1px 2px 0px)",
		"drop-shadow(red 1px 2px 3px)":             "drop-shadow(#ff0000 1px 2px 3px)",
		"sepia(0.3) grayscale(1) invert(0)":        "sepia(0.3) grayscale(1) invert(0)",
		"url(#f) blur(2px)":                        "",
	} {
		d := el(dom.Div, "d")
		d.SetAttr("style", "font-size: 10px; filter: "+in+"; backdrop-filter: "+in)
		cascade.Compute(page(d), nil)
		s := styleOf(d)

		got := filterText(s)
		behind := backdropFilterText(s)

		if got != want || behind != want {
			t.Errorf("%s: %q and %q, want %q", in, got, behind, want)
		}
	}
}

func TestAFilterIsWrittenAsItMoves(t *testing.T) {
	tr, root, b, sheets := transitionPage(t, "button { filter: blur(0px); transition: filter 1s linear } "+
		".on { filter: blur(10px) }")
	b.AddClass("on")
	tr.Compute(root, sheets)
	tr.Step(0.5)

	if got := filterText(shown(b)); got != "blur(5px)" {
		t.Errorf("half way: %s, want blur(5px)", got)
	}
}
