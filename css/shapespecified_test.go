package css //nolint:testpackage // tests the unexported form

import "testing"

func TestAShapeIsSpecifiedInItsCanonicalForm(t *testing.T) {
	const from = "shape(from 20px 40px, "
	for value, want := range map[string]string{
		"shape(from 0 0, line to 100% 100%)":      "shape(from 0px 0px, line to 100% 100%)",
		"shape(nonzero from 0px 0px, close)":      "shape(from 0px 0px, close)",
		"shape(evenodd from top left, close)":     "shape(evenodd from left top, close)",
		"shape(from center, smooth to top right)": "shape(from center center, smooth to right top)",
		from + "curve to left with center right / bottom center)": from +
			"curve to left center with right center / center bottom)",
		from + "curve to 1px 2px with 10px 30px from origin/12px 32px from start)": from +
			"curve to 1px 2px with 10px 30px / 12px 32px from start)",
		from + "curve by 1px 2px with 10px 30px from start / 12px 32px from origin)": from +
			"curve by 1px 2px with 10px 30px / 12px 32px from origin)",
		from + "arc by 20px 20px of 10% 0 small ccw rotate 0deg)": from + "arc by 20px 20px of 10% 0px)",
		from + "hline to left, vline to center, hline by 0)":      from + "hline to left, vline to center, hline by 0px)",
		from + "arc by 20px 20px of 10% 20% large rotate 12deg cw)": from +
			"arc by 20px 20px of 10% 20% cw large rotate 12deg)",
	} {
		declarations, _ := ParseInline("clip-path: " + value)
		if len(declarations) != 1 {
			t.Fatalf("%s: %d declarations", value, len(declarations))
		}

		if got := SpecifiedOf(declarations[0]); got != want {
			t.Errorf("%s:\n got %q\nwant %q", value, got, want)
		}
	}
}

func TestAValueWithoutAShapeIsSpecifiedAsWritten(t *testing.T) {
	const value = "polygon(evenodd, 1px 2px, 3em 4em)"
	declarations, _ := ParseInline("clip-path: " + value)
	if len(declarations) != 1 {
		t.Fatalf("%d declarations", len(declarations))
	}

	if got := SpecifiedOf(declarations[0]); got != value {
		t.Errorf("%q, want %q", got, value)
	}
}

func TestACircleAnEllipseAndAnInsetAreSpecifiedInTheirCanonicalForm(t *testing.T) {
	for value, want := range map[string]string{
		"circle(at 50cm)":                         "circle(at 50cm center)",
		"circle(10px at top 50% left 50cm)":       "circle(10px at left 50cm top 50%)",
		"ellipse(1px 2px at bottom 7% right 8cm)": "ellipse(1px 2px at right 8cm bottom 7%)",
		"circle(at left 5px top 5px)":             "circle(at left 5px top 5px)",
		"inset(10cm round 10cm 20cm / 10cm 20cm)": "inset(10cm round 10cm 20cm)",
		"inset(10cm round 10cm 20cm / 10cm 30cm)": "inset(10cm round 10cm 20cm / 10cm 30cm)",
	} {
		declarations, _ := ParseInline("shape-outside: " + value)
		if len(declarations) != 1 {
			t.Fatalf("%s: %d declarations", value, len(declarations))
		}

		if got := SpecifiedOf(declarations[0]); got != want {
			t.Errorf("%s:\n got %q\nwant %q", value, got, want)
		}
	}
}
