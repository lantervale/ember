package css //nolint:testpackage // tests the unexported interpolation

import (
	"testing"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

func polygonOf(t *testing.T, value string) (computed.ClipPath, bool) {
	t.Helper()
	d := el(dom.Div, "d")
	d.SetStyle("clip-path: " + value)
	Compute(page(d), nil)
	c := styleOf(d).ClipPath
	return c, c.Shape == computed.ShapePolygon
}

func TestAPolygonIsRoundedByALength(t *testing.T) {
	for value, want := range map[string]string{
		"polygon(round 1em, 1px 2px, 3em 4em)":             "polygon(round 16px, 1px 2px, 48px 64px)",
		"polygon(evenodd round 6pt, 1px 2px, 6pt 6%)":      "polygon(evenodd round 8px, 1px 2px, 8px 6%)",
		"polygon(round 0px, 1px 2px, 3px 4px)":             "polygon(1px 2px, 3px 4px)",
		"polygon(round calc(1em + 2px), 1px 2px, 3px 4px)": "polygon(round 18px, 1px 2px, 3px 4px)",
	} {
		c, ok := polygonOf(t, value)

		if got := ClipPathCSS(c); !ok || got != want {
			t.Errorf("%s: %q, want %q", value, got, want)
		}
	}
}

func TestAPolygonRoundedAmissIsRefused(t *testing.T) {
	for _, value := range []string{
		"polygon(round, 1px 2px)",
		"polygon(round 1, 1px 2px)",
		"polygon(round -1px, 1px 2px)",
		"polygon(round 1%, 1px 2px)",
		"polygon(round 1px 1px 2px)",
		"polygon(1px 2px, round 1px)",
		"polygon(round 1px round 2px, 1px 2px)",
		"polygon(round 1px nonzero, 1px 2px)",
	} {
		if _, ok := polygonOf(t, value); ok {
			t.Errorf("%s was taken", value)
		}
	}
}

func TestAPolygonsRoundingMoves(t *testing.T) {
	from, _ := polygonOf(t, "polygon(0px 0px, 100px 0px, 100px 100px)")
	to, _ := polygonOf(t, "polygon(round 20px, 0px 0px, 100px 0px, 100px 100px)")

	got, ok := clipPaths.lerp(from, to, 0.5)

	want := "polygon(round 10px, 0px 0px, 100px 0px, 100px 100px)"
	if text := ClipPathCSS(got); !ok || text != want {
		t.Errorf("%q %v, want %q", text, ok, want)
	}
}
