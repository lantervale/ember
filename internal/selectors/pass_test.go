package selectors //nolint:testpackage // reaches the restyle pass's memory

import (
	"testing"

	"github.com/lantervale/ember/internal/dom"
)

// An element's place among many siblings is found once for them all
// through a restyle pass, and afresh outside one, where the tree moves.
func TestASiblingsPlaceIsRememberedThroughAPass(t *testing.T) {
	parent := dom.NewElement(dom.Div)
	for range 12 {
		parent.Append(dom.NewElement(dom.Span))
	}
	kids := parent.Children()
	places := func(when string) {
		for want, kid := range kids {
			if got := childIndex(kid); got != want+1 {
				t.Errorf("%s: the child %d is placed %d", when, want+1, got)
			}
		}
	}

	places("outside a pass")
	BeginPass()
	places("in a pass")
	EndPass()

	parent.Remove(kids[3])
	kids = parent.Children()
	places("after a change outside the pass")
	if pass.places != nil {
		t.Error("the pass's memory outlives it")
	}
}

// askedOfAMenu is a row in a menu, and what a :has() of the menu answers: whether it holds
// an element of the class on.
func askedOfAMenu() (*dom.Node, func() bool) {
	menu, row := dom.NewElement(dom.Div), dom.NewElement(dom.Div)
	menu.Append(row)
	on := []Selector{Relative(Descendant, Class("on"))}

	return row, func() bool { return hasOnce(on, menu) }
}

func TestARestyleAnswersAfreshInsideAPass(t *testing.T) {
	row, asked := askedOfAMenu()
	BeginPass()
	defer EndPass()
	if asked() {
		t.Fatal("it has one before the class is set")
	}
	row.AddClass("on")

	end := BeginRestyle()
	defer end()

	if !asked() {
		t.Error("the restyle takes the answer given before the class was set")
	}
}

func TestAnswersAreForgottenWhenTheLastPassEnds(t *testing.T) {
	row, asked := askedOfAMenu()
	BeginPass()
	asked()
	end := BeginRestyle()
	EndPass()
	end()

	row.AddClass("on")

	if !asked() {
		t.Error("the answer of a pass outlives it")
	}
}
