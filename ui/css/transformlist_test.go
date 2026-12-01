package css //nolint:testpackage // reads computed styles off dom with the package's test helpers

import (
	"testing"

	"github.com/lantervale/ember/ui/internal/dom"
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
		d.SetStyle("font-size: 10px; transform: " + decl)
		Compute(page(d), nil)

		got := transformText(styleOf(d))

		if got != want {
			t.Errorf("%s: %q, want %q", decl, got, want)
		}
	}
}
