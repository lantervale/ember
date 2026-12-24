package css //nolint:testpackage // tests the unexported interpolation

import (
	"testing"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

func shapeOf(t *testing.T, value string) computed.ClipPath {
	t.Helper()
	d := el(dom.Div, "d")
	d.SetAttr("style", "clip-path: "+value)
	cascade.Compute(page(d), nil)
	return styleOf(d).ClipPath
}

func TestAControlOfAnOffsetIsFromItsStartUnlessItSays(t *testing.T) {
	const from = "shape(from 20px 40px, "
	for value, want := range map[string]string{
		"curve by 20px 20px with 10px 30px)":             "curve by 20px 20px with 10px 30px)",
		"curve by 20px 20px with 10px 30px from start)":  "curve by 20px 20px with 10px 30px)",
		"curve by 20px 20px with 10px 30px from origin)": "curve by 20px 20px with 10px 30px from origin)",
		"curve to 20px 20px with 10px 30px from origin)": "curve to 20px 20px with 10px 30px)",
	} {
		if got := ClipPathCSS(shapeOf(t, from+value)); got != from+want {
			t.Errorf("%s: %q, want %q", value, got, from+want)
		}
	}
}
