package css

import (
	"testing"

	"github.com/lantervale/ember/internal/dom"
)

// A sheet that goes in the frame an element loses what one of its selectors read still
// unstyles what it styled there.
func TestASheetThatGoesWithWhatItReadUnstylesWhatItStyled(t *testing.T) {
	red := hex("#f00")
	for name, c := range map[string]struct {
		src    string
		change func(list, first *dom.Node)
	}{
		"a class above": {
			".on p { color: #f00 }",
			func(list, _ *dom.Node) { list.RemoveClass("on") },
		},
		"an id above": {
			"#list p { color: #f00 }",
			func(list, _ *dom.Node) { list.SetAttr("id", "other") },
		},
		"an attribute above": {
			"[data-on] :not(.x) { color: #f00 }",
			func(list, _ *dom.Node) { list.RemoveAttr("data-on") },
		},
		"a class of its own": {
			".last { color: #f00 }",
			func(list, _ *dom.Node) { list.Children()[2].RemoveClass("last") },
		},
		"a class of the element before": {
			".first ~ p { color: #f00 }",
			func(_, first *dom.Node) { first.RemoveClass("first") },
		},
		"the element before": {
			".first ~ p b { color: #f00 }",
			func(_, first *dom.Node) { first.Remove() },
		},
	} {
		first, held := el(dom.P, "", "first"), el(dom.B, "")
		last := with(el(dom.P, "", "last"), held)
		list := with(el(dom.Div, "list", "on"), first, el(dom.P, ""), last)
		list.SetAttr("data-on", "")
		root := page(list)
		tr := NewTransitions()
		tr.Compute(root, []*Sheet{sheet(t, c.src)})
		if styleOf(held).Color != red {
			t.Fatalf("%s: what the last holds is not red to start with", name)
		}

		c.change(list, first)
		tr.Compute(root, []*Sheet{sheet(t, ".unrelated { margin-top: 1px }")})

		if styleOf(held).Color == red {
			t.Errorf("%s: what the last holds is still red once the sheet has gone", name)
		}
	}
}
