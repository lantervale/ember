package css //nolint:testpackage // reads computed styles off dom with the package's test helpers

import (
	"testing"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func TestOffsetPropertiesAreWrittenAsChromeWritesThem(t *testing.T) {
	for _, tc := range []struct {
		property, in, want string
		write              func(*computed.Computed) string
	}{
		{"offset-path", "ray(0rad closest-side)", "ray(0deg)", offsetPathText},
		{"offset-path", "ray(0.25turn closest-corner contain)", "ray(90deg closest-corner contain)", offsetPathText},
		{"offset-path", "ray(at 10px 10px 0deg contain)", "ray(0deg contain at 10px 10px)", offsetPathText},
		{"offset-path", "ray(0deg) stroke-box", "ray(0deg) stroke-box", offsetPathText},
		{"offset-path", "ray(0deg) border-box", "ray(0deg)", offsetPathText},
		{"offset-path", "inset(10% 20% 30% 40%) border-box", "inset(10% 20% 30% 40%)", offsetPathText},
		{"offset-path", "fill-box ellipse(at 50% 60%)", "ellipse(at 50% 60%) fill-box", offsetPathText},
		{"offset-path", `path("m 20 0 h -100")`, `path("M 20 0 H -80")`, offsetPathText},
		{"offset-path", "none", "none", offsetPathText},
		{"offset-position", "right 10% bottom 2em", "90% calc(100% - 20px)", offsetPositionText},
		{"offset-position", "normal", "normal", offsetPositionText},
		{"offset-anchor", "left bottom", "0% 100%", offsetAnchorText},
		{"offset-anchor", "auto", "auto", offsetAnchorText},
		{"offset-rotate", "reverse -50grad", "auto 135deg", offsetRotateText},
		{"offset-rotate", "auto", "auto 0deg", offsetRotateText},
		{"offset-rotate", "-30deg", "-30deg", offsetRotateText},
	} {
		d := el(dom.Div, "d")
		d.SetStyle("font-size: 10px; " + tc.property + ": " + tc.in)
		if warns := Compute(page(d), nil); len(warns) > 0 {
			t.Fatalf("%s: %s: %s", tc.property, tc.in, warnings(warns))
		}

		got := tc.write(styleOf(d))

		if got != tc.want {
			t.Errorf("%s: %s: %q, want %q", tc.property, tc.in, got, tc.want)
		}
	}
}

func TestOffsetPropertiesRefuseWhatChromeDoes(t *testing.T) {
	for _, decl := range []string{
		"offset-path: ray(0deg 1px)", "offset-path: ray(closest-side)", "offset-path: ray(0deg) ray(1deg)",
		"offset-path: url(#p)", "offset-position: 1px 2px 3px", "offset-anchor: normal",
		"offset-rotate: auto reverse", "offset-rotate: 10px",
		`offset-path: path(nonzero, "M 0 0 H 100")`, `offset-path: path(evenodd, "M 0 0 H 100")`,
	} {
		_, warns := Parse("t.css", "div { "+decl+" }")
		if len(warns) != 1 {
			t.Errorf("%s: warnings %v, want one", decl, warns)
		}
	}
}

func TestPathDataInterpolatesCommandByCommand(t *testing.T) {
	for _, tc := range []struct {
		from, to, want string
		ok             bool
	}{
		{"M 100 200 L 120 270", "M 100 200 L 200 230", "M 100 200 L 130 265", true},
		{"M 0 0 A 10 20 30 0 1 40 50", "M 0 0 A 30 40 50 1 0 60 70", "M 0 0 A 12.5 22.5 32.5 0 1 42.5 52.5", true},
		{"M 0 0 H 1 H 2", "M 0 0 H 3", "", false},
		{"M 10 0 H 11", "M 20 0 V 2", "", false},
	} {
		got, ok := lerpPathData(tc.from, tc.to, 0.125)

		if ok != tc.ok || got != tc.want {
			t.Errorf("%s to %s: %q %v, want %q %v", tc.from, tc.to, got, ok, tc.want, tc.ok)
		}
	}
}

func TestOffsetPathMovesARayOfOneSize(t *testing.T) {
	from := computed.OffsetPath{IsRay: true, Ray: computed.Ray{Deg: 0, Size: computed.RaySides}}
	to := computed.OffsetPath{IsRay: true, Ray: computed.Ray{Deg: 80, Size: computed.RaySides}}
	other := computed.OffsetPath{IsRay: true, Ray: computed.Ray{Deg: 80}}

	moved, okMoved := lerpOffsetPath(from, to, 0.25)
	_, okOther := lerpOffsetPath(from, other, 0.25)

	if !okMoved || moved.Ray.Deg != 20 {
		t.Errorf("a ray of one size: %+v %v, want 20deg", moved.Ray, okMoved)
	}
	if okOther {
		t.Error("rays of two sizes interpolate, want a flip")
	}
}
