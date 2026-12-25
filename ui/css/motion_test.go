package css //nolint:testpackage // reads computed styles off dom with the package's test helpers

import (
	"testing"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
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
