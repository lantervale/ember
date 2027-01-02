package cascade //nolint:testpackage // reads the computed style

import (
	"testing"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/properties"
)

func TestBoxDecorationBreakComputesAndFlips(t *testing.T) {
	for value, clones := range map[string]bool{"slice": false, "clone": true, "initial": false} {
		d := el(dom.Div, "d")
		d.SetAttr("style", "box-decoration-break: "+value)
		Compute(page(d), nil, nil)

		if got := styleOf(d).ClonesDecoration; got != clones {
			t.Errorf("%s: clones %v, want %v", value, got, clones)
		}
	}

	i := properties.Index["box-decoration-break"]
	if longhands[i].prop.anim.moves() {
		t.Error("box-decoration-break interpolates; it is discrete")
	}
}

func TestBoxDecorationBreakIsNotInherited(t *testing.T) {
	child := el(dom.Span, "child")
	d := el(dom.Div, "d")
	d.SetAttr("style", "box-decoration-break: clone")
	d.Append(child)
	Compute(page(d), nil, nil)

	if styleOf(child).ClonesDecoration {
		t.Error("a child took its parent's box-decoration-break")
	}
}
