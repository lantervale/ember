package css //nolint:testpackage // reads computed styles off dom with the package's test helpers

import (
	"testing"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
)

func TestATransformIsWrittenAsOneMatrix(t *testing.T) {
	for decl, want := range map[string]string{
		"none":                         "none",
		"translate(10px, 20px)":        "matrix(1, 0, 0, 1, 10, 20)",
		"scale(2) translate(10px)":     "matrix(2, 0, 0, 2, 20, 0)",
		"rotate(90deg)":                "matrix(0, 1, -1, 0, 0, 0)",
		"matrix(1, 2, 3, 4, 5, 6)":     "matrix(1, 2, 3, 4, 5, 6)",
		"translate(50%) rotate(10deg)": "",
		"translateX(1em) scaleY(3)":    "matrix(1, 0, 0, 3, 10, 0)",
	} {
		d := el(dom.Div, "d")
		d.SetAttr("style", "font-size: 10px; transform: "+decl)
		cascade.Compute(page(d), nil)

		got := transformText(styleOf(d))

		if got != want {
			t.Errorf("%s: %q, want %q", decl, got, want)
		}
	}
}

func TestA3DTransformIsWrittenAsOneMatrix3D(t *testing.T) {
	moved := "matrix3d(1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 5, 6, 7, 1)"
	for decl, want := range map[string]string{
		"rotateX(0deg)":              "matrix(1, 0, 0, 1, 0, 0)",
		"translateZ(10px)":           "matrix3d(1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 10, 1)",
		"translate3d(1px, 2px, 3em)": "matrix3d(1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 1, 2, 30, 1)",
		"scale3d(2, 3, 4)":           "matrix3d(2, 0, 0, 0, 0, 3, 0, 0, 0, 0, 4, 0, 0, 0, 0, 1)",
		"rotateX(90deg)":             "matrix3d(1, 0, 0, 0, 0, 0, 1, 0, 0, -1, 0, 0, 0, 0, 0, 1)",
		"rotate3d(0, 0, 1, 90deg)":   "matrix(0, 1, -1, 0, 0, 0)",
		"perspective(100px)":         "matrix3d(1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, -0.01, 0, 0, 0, 1)",
		"perspective(none)":          "matrix(1, 0, 0, 1, 0, 0)",
		moved:                        moved,
	} {
		d := el(dom.Div, "d")
		d.SetAttr("style", "font-size: 10px; transform: "+decl)
		if warns := cascade.Compute(page(d), nil); len(warns) > 0 {
			t.Fatalf("%s: %s", decl, warnings(warns))
		}

		got := transformText(styleOf(d))

		if got != want {
			t.Errorf("%s: %q, want %q", decl, got, want)
		}
	}
}

func TestA3DTransformInterpolatesFunctionByFunction(t *testing.T) {
	eighthAboutX := "matrix3d(1, 0, 0, 0, 0, 0.707107, 0.707107, 0, 0, -0.707107, 0.707107, 0, 0, 0, 0, 1)"
	for from, c := range map[string]struct{ to, half string }{
		"rotateX(0deg)":          {"rotateX(90deg)", eighthAboutX},
		"translateZ(0)":          {"translateZ(20px)", "matrix3d(1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 10, 1)"},
		"scale3d(1, 1, 1)":       {"scale3d(3, 3, 3)", "matrix3d(2, 0, 0, 0, 0, 2, 0, 0, 0, 0, 2, 0, 0, 0, 0, 1)"},
		"rotateX(0deg) scale(2)": {"translateZ(10px)", "matrix3d(1.5, 0, 0, 0, 0, 1.5, 0, 0, 0, 0, 1, 0, 0, 0, 5, 1)"},
	} {
		tr, root, b, sheets := transitionPage(t, "button { transform: "+from+"; transition: transform 1s linear } "+
			".on { transform: "+c.to+" }")
		b.AddClass("on")
		tr.Compute(root, sheets)
		tr.Step(0.5)

		got := transformText(shown(b))

		if got != c.half {
			t.Errorf("%s to %s, half way: %s, want %s", from, c.to, got, c.half)
		}
	}
}
