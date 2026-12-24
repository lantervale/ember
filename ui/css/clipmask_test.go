package css //nolint:testpackage // reads computed styles off dom with the package's test helpers

import (
	"testing"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
)

func TestAMaskPositionIsWrittenFromTheLeftAndTheTop(t *testing.T) {
	for in, want := range [][2]string{
		{"10px 20%", "10px 20%"},
		{"right 10px bottom 20%", "calc(100% - 10px) 80%"},
		{"center, left top", "50% 50%, 0% 0%"},
	} {
		d := el(dom.Div, "d")
		d.SetAttr("style", "mask-position: "+want[0])
		cascade.Compute(page(d), nil)
		s := styleOf(d)
		x := maskPositionXText(s)
		y := maskPositionYText(s)

		got := maskPositionText([]string{x, y})

		if got != want[1] {
			t.Errorf("%d %s: %q, want %q", in, want[0], got, want[1])
		}
	}
}

func TestAMaskPositionOfUnevenLayersIsNotWritten(t *testing.T) {
	got := maskPositionText([]string{"0px, 1px", "0px"})

	if got != "" {
		t.Errorf("%q, want nothing", got)
	}
}

func TestAClipIsWrittenAsItsRect(t *testing.T) {
	d := el(dom.Div, "d")
	d.SetAttr("style", "position: absolute; clip: rect(1px, auto, 3em, 4px); font-size: 10px")
	cascade.Compute(page(d), nil)

	got := clipText(styleOf(d))

	if got != "rect(1px, auto, 30px, 4px)" {
		t.Errorf("%q", got)
	}
}
