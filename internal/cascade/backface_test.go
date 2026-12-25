package cascade //nolint:testpackage // reads the computed style

import (
	"testing"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
)

func TestBackfaceVisibilityComputesAndFlips(t *testing.T) {
	for value, hidden := range map[string]bool{"visible": false, "hidden": true, "inherit": false} {
		d := el(dom.Div, "d")
		d.SetAttr("style", "backface-visibility: "+value)
		Compute(page(d), nil, nil)

		if got := styleOf(d).BackfaceHidden; got != hidden {
			t.Errorf("%s: hidden %v, want %v", value, got, hidden)
		}
	}

	i := properties.Index["backface-visibility"]
	if longhands[i].prop.anim.moves() {
		t.Error("backface-visibility interpolates; it is discrete")
	}
}
