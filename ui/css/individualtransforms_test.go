package css //nolint:testpackage // uses the unexported test helpers (el, page, warnings)

import (
	"strings"
	"testing"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func TestIndividualTransformsCompute(t *testing.T) {
	d := el(dom.Div, "d")
	d.SetAttr("style", "font-size: 10px; translate: 50% 2em; rotate: 0 0 -3 0.25turn; scale: 150%")
	if warns := cascade.Compute(page(d), nil); len(warns) > 0 {
		t.Fatal(warnings(warns))
	}
	s := styleOf(d)
	if want := (computed.Translation{X: computed.Percent(50), Y: computed.Px(20),
		Set: true}); s.Translate.X.Percent != 50 ||
		s.Translate.Y != want.Y || !s.Translate.Set {
		t.Errorf("translate: %+v, want %+v", s.Translate, want)
	}
	if s.Rotate != (computed.Rotation{Deg: 90, Axis: [3]float32{0, 0, -3}, Set: true}) {
		t.Errorf("rotate: %+v", s.Rotate)
	}
	if s.Scale != (computed.Scaling{X: 1.5, Y: 1.5, Z: 1, Set: true}) {
		t.Errorf("scale: %+v", s.Scale)
	}
	if !s.Transformed() || len(s.Transform) > 0 {
		t.Errorf("transformed %v, transform %v", s.Transformed(), s.Transform)
	}
}

// TestWhatIsNoIndividualTransformIsRefused has a value that is no
// translate, rotate or scale refused, the one before it standing.
func TestWhatIsNoIndividualTransformIsRefused(t *testing.T) {
	for decl, refused := range map[string]string{
		"rotate: 0":              "angle",
		"rotate: 10deg 10deg":    "axis",
		"rotate: w 10deg":        "axis",
		"translate: 1px 2px 3%":  "percentage",
		"scale: 1px":             "number",
		"translate: 1px 2px 0 0": "three",
	} {
		d := el(dom.Div, "d")
		d.SetAttr("style", "translate: 4px; rotate: 4deg; scale: 4; "+decl)

		got := warnings(cascade.Compute(page(d), nil))

		if !strings.Contains(got, refused) {
			t.Errorf("%s: warnings %q, want one saying %q", decl, got, refused)
		}
		s := styleOf(d)
		if s.Translate.X != computed.Px(4) || s.Rotate.Deg != 4 || s.Scale.X != 4 {
			t.Errorf("%s: %+v %+v %+v, want the values before it", decl, s.Translate, s.Rotate, s.Scale)
		}
	}
}

// TestThreeDIndividualTransformsAreKept keeps a z and an axis out of the
// page as values, which compute and write as Chrome's.
func TestThreeDIndividualTransformsAreKept(t *testing.T) {
	for decl, want := range map[string][3]string{
		"translate: 1px 2px 3px; rotate: x 10deg; scale: 1 1 2":           {"1px 2px 3px", "x 10deg", "1 1 2"},
		"translate: 1px 0 1em; rotate: 0 -1 0 10deg; scale: 2 2 50%":      {"1px 0px 10px", "y -10deg", "2 2 0.5"},
		"translate: 1px 2px 0; rotate: 100 200 300 400grad; scale: 2 3 1": {"1px 2px", "100 200 300 360deg", "2 3"},
		"translate: 0 0 0; rotate: 0 0 0 10deg; scale: 2 2 100%":          {"0px", "0 0 0 10deg", "2"},
	} {
		d := el(dom.Div, "d")
		d.SetAttr("style", "font-size: 10px; "+decl)
		if warns := cascade.Compute(page(d), nil); len(warns) > 0 {
			t.Fatalf("%s: %s", decl, warnings(warns))
		}
		s := styleOf(d)

		got := [3]string{translateText(s), rotateText(s), scaleText(s)}

		if got != want {
			t.Errorf("%s: %q, want %q", decl, got, want)
		}
	}
}

func TestIndividualTransformsAreWrittenAsChromeWritesThem(t *testing.T) {
	for decl, want := range map[string][3]string{
		"translate: none; rotate: none; scale: none":                {"none", "none", "none"},
		"translate: 10px; rotate: 0.25turn; scale: 2":               {"10px", "90deg", "2"},
		"translate: 10px 0; rotate: -45deg; scale: 2 2":             {"10px", "-45deg", "2"},
		"translate: 50% 2em; rotate: 0 0 -3 10deg; scale: 150% 0.5": {"50% 20px", "-10deg", "1.5 0.5"},
	} {
		d := el(dom.Div, "d")
		d.SetAttr("style", "font-size: 10px; "+decl)
		cascade.Compute(page(d), nil)
		s := styleOf(d)

		got := [3]string{translateText(s), rotateText(s), scaleText(s)}

		if got != want {
			t.Errorf("%s: %q, want %q", decl, got, want)
		}
	}
}
