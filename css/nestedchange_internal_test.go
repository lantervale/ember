package css

import (
	"testing"

	"github.com/lantervale/ember/internal/dom"
)

// A selector two pseudo-classes deep reads the elements round its subject as one that is
// one deep: a change there restyles the subject.
func TestAChangeReadTwoPseudoClassesDeepRestyles(t *testing.T) {
	t.Parallel()

	for name, c := range map[string]struct {
		selector string
		change   func(page changedPage)
	}{
		"a class above": {
			":is(:root span:not(.off), .none) .label",
			func(p changedPage) { p.holder.AddClass("off") },
		},
		"an attribute above": {
			":is(:root span:not([hidden]), .none) .label",
			func(p changedPage) { p.holder.SetAttr("hidden", "") },
		},
		"a class before": {
			":is(:root b:not(.off), .none) + .label",
			func(p changedPage) { p.before.AddClass("off") },
		},
		"the first place above": {
			":is(:root span:not(:first-child), .none) .label",
			func(p changedPage) { p.root.Remove(p.root.Children()[0]) },
		},
		"the last place above": {
			":is(:root span:not(:last-child), .none) .label",
			func(p changedPage) { p.root.Remove(p.root.Children()[2]) },
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			page := newChangedPage()
			sheets := []*Sheet{sheet(t, c.selector+" { margin-top: 8px }")}
			tr := NewTransitions()
			tr.Compute(page.root, sheets)
			before := tr.Element(page.label).Style().Margin.Top.Px

			c.change(page)
			tr.Compute(page.root, sheets)

			if after := tr.Element(page.label).Style().Margin.Top.Px; before != 8 || after != 0 {
				t.Errorf("the label's margin is %v then %v, want 8 then 0", before, after)
			}
		})
	}
}

// changedPage is a label after an element in a holder, which stands between two others.
type changedPage struct {
	root, holder, before, label *dom.Node
}

func newChangedPage() changedPage {
	before := el(dom.B, "")
	label := el(dom.Div, "", "label")
	holder := with(el(dom.Span, ""), before, label)

	return changedPage{
		root:   with(el(dom.Div, ""), el(dom.Div, ""), holder, el(dom.Div, "")),
		holder: holder,
		before: before,
		label:  label,
	}
}
