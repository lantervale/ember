package css

import (
	"testing"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
)

// TestAWholeRestyleIsNamedByItsCause has Compute name each restyle of the
// whole tree by what asked for it, media turning a rule on beyond what
// its keys reach (a keyed rule restyles its reach alone, #768), a property
// registered, the first cause when several ask before one Compute, and
// hands them over once; the first styling of a tree is no restyle.
func TestAWholeRestyleIsNamedByItsCause(t *testing.T) {
	p := el(dom.P, "p")
	root := page(p)
	sheets := []*Sheet{sheet(t, `@media (min-width: 500px) { * { position: relative } }`)}
	tr := cascade.NewTransitions()
	tr.SetMedia(Media{Width: 400, Height: 300})
	tr.Compute(root, sheets)
	if wholes := tr.WholeRestyles(); wholes != nil {
		t.Fatalf("the first styling is no restyle: %v", wholes)
	}

	tr.SetMedia(Media{Width: 600, Height: 300})
	tr.Compute(root, sheets)
	tr.Compute(root, sheets)
	if wholes := tr.WholeRestyles(); len(wholes) != 1 || wholes[0] != cascade.WholeMedia {
		t.Errorf("a rule beyond its keys going on with the media: %v", wholes)
	}
	if wholes := tr.WholeRestyles(); wholes != nil {
		t.Errorf("taken once: %v", wholes)
	}

	err := DefineProperty(tr, PropertyDefinition{Name: "--gap", Syntax: "<length>", Initial: "0px"})
	if err != nil {
		t.Fatal(err)
	}
	tr.SetMedia(Media{Width: 400, Height: 300})
	tr.Compute(root, sheets)
	if wholes := tr.WholeRestyles(); len(wholes) != 1 || wholes[0] != cascade.WholeProperty {
		t.Errorf("the first cause names a restyle asked twice: %v", wholes)
	}
}
