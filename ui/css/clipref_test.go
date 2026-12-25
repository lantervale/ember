package css //nolint:testpackage // reads the computed style

import (
	"testing"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func clippedBy(t *testing.T, clip, markup string) computed.ClipPath {
	t.Helper()
	d := el(dom.Div, "d")
	d.SetAttr("style", "clip-path: "+clip)
	svg := el(dom.Svg, "s")
	svg.SetMarkup(markup)
	cascade.Compute(page(d, svg), nil)
	return styleOf(d).ClipPath
}

func TestAURLClipsByTheShapesOfItsClipPath(t *testing.T) {
	const markup = `<defs><clipPath id="clip">` +
		`<path clip-rule="evenodd" d="M10,10h80v80h-80zM25,25h50v50h-50z"/></clipPath></defs>`

	c := clippedBy(t, `url("#clip")`, markup)

	if c.Shape != computed.ShapePath || !c.EvenOdd || c.Path == "" {
		t.Errorf("clipped by %+v", c)
	}
	if got := ClipPathCSS(c); got != `url("#clip")` {
		t.Errorf("written %q", got)
	}
}

func TestAClipPathsRectCircleAndPolygonAreItsPath(t *testing.T) {
	const markup = `<clipPath id="c"><rect x="1" y="2" width="3" height="4"/><circle cx="5" cy="5" r="2"/>` +
		`<polygon points="0,0 1,0 1,1"/></clipPath>`

	c := clippedBy(t, `url(#c)`, markup)

	if c.Shape != computed.ShapePath || c.EvenOdd {
		t.Fatalf("clipped by %+v", c)
	}
	for _, command := range []string{"M 1 2", "A 2 2", "M 0 0"} {
		if !containsCommand(c.Path, command) {
			t.Errorf("%q lacks %q", c.Path, command)
		}
	}
}

func TestAURLToNothingClipsNothing(t *testing.T) {
	c := clippedBy(t, `url(#missing)`, `<clipPath id="c"><rect width="3" height="4"/></clipPath>`)

	if c.Shape != computed.ShapeNone || c.Ref != "#missing" {
		t.Errorf("clipped by %+v", c)
	}
}

func containsCommand(path, command string) bool {
	for i := 0; i+len(command) <= len(path); i++ {
		if path[i:i+len(command)] == command {
			return true
		}
	}
	return false
}

func TestAClipPathOfBoundingBoxUnitsClipsNothing(t *testing.T) {
	const markup = `<clipPath id="c" clipPathUnits="objectBoundingBox"><circle cx="0.5" cy="0.5" r="0.25"/></clipPath>`

	c := clippedBy(t, `url(#c)`, markup)

	if c.Shape != computed.ShapeNone || c.Ref != "#c" {
		t.Errorf("clipped by %+v", c)
	}
}
