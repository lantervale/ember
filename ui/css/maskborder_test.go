package css //nolint:testpackage // reads computed styles off dom with the package's test helpers

import (
	"testing"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func TestMaskBorderIsWrittenAsItComputes(t *testing.T) {
	for _, tc := range []struct {
		property, in, want string
		write              func(*computed.Computed) string
	}{
		{"mask-border-slice", "10 20 10 20 fill", "10 20 fill", maskBorderSliceText},
		{"mask-border-slice", "0", "0", maskBorderSliceText},
		{"mask-border-width", "10px auto auto 20", "10px auto auto 20", maskBorderWidthText},
		{"mask-border-width", "1em 1em", "10px", maskBorderWidthText},
		{"mask-border-width", "auto", "auto", maskBorderWidthText},
		{"mask-border-outset", "1 2px 1", "1 2px", maskBorderOutsetText},
		{"mask-border-repeat", "round round", "round", maskBorderRepeatText},
		{"mask-border-repeat", "repeat space", "repeat space", maskBorderRepeatText},
		{"mask-border-mode", "luminance", "luminance", maskBorderModeText},
	} {
		d := el(dom.Div, "d")
		d.SetAttr("style", "font-size: 10px; "+tc.property+": "+tc.in)
		if warns := cascade.Compute(page(d), nil); len(warns) > 0 {
			t.Fatalf("%s: %s: %s", tc.property, tc.in, warnings(warns))
		}

		got := tc.write(styleOf(d))

		if got != tc.want {
			t.Errorf("%s: %s: %q, want %q", tc.property, tc.in, got, tc.want)
		}
	}
}

func TestMaskBorderStartsAsSpecified(t *testing.T) {
	d := el(dom.Div, "d")
	cascade.Compute(page(d), nil)
	s := styleOf(d)

	got := [4]string{maskBorderSliceText(s), maskBorderWidthText(s), maskBorderOutsetText(s), maskBorderRepeatText(s)}

	if want := [4]string{"0", "auto", "0", "stretch"}; got != want {
		t.Errorf("%q, want %q", got, want)
	}
}

func TestMaskBorderWidthMovesSideBySide(t *testing.T) {
	sheet := "button { mask-border-width: 10px 1; transition: mask-border-width 1s linear } " +
		".on { mask-border-width: 20px 3 }"
	tr, root, b, sheets := transitionPage(t, sheet)
	b.AddClass("on")
	tr.Compute(root, sheets)
	tr.Step(0.5)
	tr.Compute(root, sheets)

	if got := maskBorderWidthText(shown(b)); got != "15px 2" {
		t.Errorf("half way: %s, want 15px 2", got)
	}
}
