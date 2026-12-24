package css //nolint:testpackage // reads computed styles off dom with the package's test helpers

import (
	"testing"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func TestAShapeIsWrittenAsChromeWritesIt(t *testing.T) {
	for in, want := range map[string]string{
		"shape(from 0 0, line to 100% 100%)": "shape(from 0px 0px, line to 100% 100%)",
		"shape(from 20px 40px, move to 20px 30px, hline to left, hline to center, hline to right)": "shape(from 20px 40px, " +
			"move to 20px 30px, hline to 0%, hline to 50%, hline to 100%)",
		"shape(from 20px 40px, move to 20px 30px, vline to y-start, vline by 2em)": "shape(from 20px 40px, " +
			"move to 20px 30px, vline to 0%, vline by 20px)",
		"shape(from center, curve to center bottom with top right / bottom right)": "shape(from 50% 50%, " +
			"curve to 50% 100% with 100% 0% / 100% 100%)",
		"shape(from center, curve by 20px 20px with 10px 30px from end / 12px 32px from start)": "shape(from 50% 50%, " +
			"curve by 20px 20px with 10px 30px from end / 12px 32px)",
		"shape(from 20px 40px, curve to top right with 10px 30px from origin / 12px 32px from origin)": "shape(" +
			"from 20px 40px, curve to 100% 0% with 10px 30px / 12px 32px)",
		"shape(from 20px 40px, smooth by 20px 20px)":       "shape(from 20px 40px, smooth by 20px 20px)",
		"shape(from 20px 40px, arc by 20px 20px of 10% 0)": "shape(from 20px 40px, arc by 20px 20px of 10% 0px)",
		"shape(from 20px 40px, arc by 20px 20px of 10% 20% rotate 12deg large)": "shape(from 20px 40px, " +
			"arc by 20px 20px of 10% 20% large rotate 12deg)",
		"shape(evenodd from 1px 2px, line by 3px 4px, close)": "shape(evenodd from 1px 2px, line by 3px 4px, close)",
	} {
		d := el(dom.Div, "d")
		d.SetAttr("style", "font-size: 10px; clip-path: "+in)
		if warns := cascade.Compute(page(d), nil); len(warns) > 0 {
			t.Fatalf("%s: %s", in, warnings(warns))
		}

		got := ClipPathCSS(styleOf(d).ClipPath)

		if got != want {
			t.Errorf("%s:\n %q, want\n %q", in, got, want)
		}
	}
}

func TestAShapeRefusesWhatChromeDoes(t *testing.T) {
	for _, in := range []string{
		"shape(from 0 0)", "shape(line to 1px 2px)", "shape(from 0 0, curve to 1px 2px)",
		"shape(from 0 0, arc to 1px 2px)", "shape(from 0 0, jump to 1px 2px)", "shape(from 0 0, close 1px)",
		"shape(from 0 0, smooth to 1px 1px with 1px 1px / 2px 2px)", "shape(from 0 0, line to 1px 1px,)",
		"shape(from 0 0,, close)", "shape(from 0 0, curve to 1px 1px with)", "shape(from 0 0, arc to 1px 1px of)",
		"shape(from 0 0, curve by 1px 1px with 1px 1px from)", "shape(from)", "shape()",
	} {
		_, warns := Parse("t.css", "div { clip-path: "+in+" }")
		if len(warns) != 1 {
			t.Errorf("%s: warnings %v, want one", in, warns)
		}
	}
}

func TestAShapeMovesCommandByCommand(t *testing.T) {
	tr, root, b, sheets := transitionPage(t, "button { clip-path: shape(from 5% 5px, hline to 5%, vline to -5px, close); "+
		"transition: clip-path 1s linear } .on { clip-path: shape(from 15% 15px, hline to 25%, vline to -15px, close) }")
	b.AddClass("on")
	tr.Compute(root, sheets)
	tr.Step(0.5)

	got := ClipPathCSS(shown(b).ClipPath)

	if want := "shape(from 10% 10px, hline to 15%, vline to -10px, close)"; got != want {
		t.Errorf("half way: %s, want %s", got, want)
	}
}

func TestAShapeIsDrawnAsPathData(t *testing.T) {
	d := el(dom.Div, "d")
	d.SetAttr("style", "clip-path: shape(from 10% 0px, line by 10px 20px, hline to 50%, curve to 0px 0px "+
		"with 1px 2px / 3px 4px from end, smooth by 5px 5px, arc to 0px 10px of 5px cw, close)")
	cascade.Compute(page(d), nil)
	c := styleOf(d).ClipPath

	got := c.ShapeData(200, 100)

	want := "M 20 0 L 30 20 H 100 C 1 2 3 4 0 0 T 5 5 A 5 5 0 0 1 0 10 Z"
	if got != want {
		t.Errorf("%q, want %q", got, want)
	}
	if c.Shape != computed.ShapeShape {
		t.Errorf("shape %v", c.Shape)
	}
}

// TestAShapeCutAnywhereIsRefusedOrRead reads every prefix of a long
// shape(), closed, as a sheet: none may panic.
func TestAShapeCutAnywhereIsRefusedOrRead(_ *testing.T) {
	whole := "shape(evenodd from 10% 0px, move by 1px 2px, line to center, hline by 5%, vline to bottom, " +
		"curve to 1px 2px with 3px 4px from end / top left, smooth by 1px 1px with 2px 2px from origin, " +
		"arc to 1px 2px of 3px 4px cw large rotate 10deg, close)"
	for cut := range len(whole) {
		value := whole[:cut] + ")"
		Parse("t.css", "div { clip-path: "+value+"; offset-path: "+value+"; shape-outside: "+value+" }")
	}
}
