package css

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

// countedPage is a box between paragraphs, each holding one, and the box.
func countedPage() (*dom.Node, *dom.Node) {
	holding := func(tag dom.Tag, name string) *dom.Node {
		return with(el(tag, name), el(dom.P, "in-"+name))
	}
	box := holding(dom.Div, "box")
	root := page(
		holding(dom.P, "first"),
		holding(dom.P, "before"),
		box,
		holding(dom.P, "after"),
		holding(dom.P, "last"),
	)

	return root, box
}

// What the S of an :nth-child(… of S) reads on an element moves the count of its siblings, on
// either side of it: they and what they hold are styled as on a page styled from nothing.
func TestACountedSelectorFollowsASibling(t *testing.T) {
	type step struct {
		name string
		do   func(*dom.Node)
	}
	class := []step{
		{"given the class", func(n *dom.Node) { n.AddClass("s") }},
		{"without it", func(n *dom.Node) { n.RemoveClass("s") }},
	}
	attribute := func(name string) []step {
		return []step{
			{"given the attribute", func(n *dom.Node) { n.SetAttr(name, "") }},
			{"with another value", func(n *dom.Node) { n.SetAttr(name, "color: red") }},
			{"without it", func(n *dom.Node) { n.RemoveAttr(name) }},
		}
	}
	id := []step{
		{"given the id", func(n *dom.Node) { n.SetAttr("id", "s") }},
		{"without it", func(n *dom.Node) { n.SetAttr("id", "box") }},
	}
	hover := []step{
		{"under the pointer", func(n *dom.Node) { dom.SetState(n, dom.Hover, true) }},
		{"left by it", func(n *dom.Node) { dom.SetState(n, dom.Hover, false) }},
	}
	holds := []step{
		{"holding the class", func(n *dom.Node) { n.Children()[0].AddClass("s") }},
		{"holding none", func(n *dom.Node) { n.Children()[0].RemoveClass("s") }},
	}
	reads := map[string][]step{
		".s": class, "#s": id, ":hover": hover, "[title]": attribute("title"), "[style]": attribute("style"),
		":has(.s)": holds,
	}
	shapes := []string{
		"p:nth-child(3 of :not(S))",
		"p:nth-child(3 of p, S)",
		"p:nth-child(even of :not(S))",
		"p:nth-last-child(3 of S, p)",
		"p:nth-last-child(even of :not(S))",
		":nth-child(3 of p, S) p",
		":nth-last-child(3 of S, p) p",
		"p:nth-child(4 of p, div:is(S))",
		"p:not(:nth-child(3 of :not(S)))",
		"p:nth-child(3 of :not(S)) + p",
		"p:nth-last-child(3 of p + p, S + p)",
		"p:nth-child(2 of S ~ p, #before)",
		"body:has(> p:nth-child(4 of :not(S))) p",
		"p:has(+ :nth-child(4 of :not(S)))",
		"p:nth-child(3 of :not(S))::before",
	}

	for read, steps := range reads {
		for _, shape := range shapes {
			selector := strings.ReplaceAll(shape, "S", read)
			if strings.Count(selector, ":has(") > 1 {
				continue // one inside another is refused
			}
			t.Run(selector, func(t *testing.T) {
				sheet, warns := Parse("test.css", selector+` { width: 50px; content: "x" }`)
				assert.Empty(t, warns)
				sheets := []*rules.Sheet{sheet}
				root, box := countedPage()
				moving := cascade.NewTransitions()
				moving.Compute(root, sheets)

				fresh, freshBox := countedPage()
				for _, step := range steps {
					step.do(box)
					moving.Compute(root, sheets)

					step.do(freshBox)
					cascade.NewTransitions().Compute(fresh, sheets)
					got, names := everyStyle(root)
					want, _ := everyStyle(fresh)
					assert.Len(t, got, len(want), step.name)
					for i := range min(len(got), len(want)) {
						assert.Empty(t, differing(want[i], got[i]), "%s, %s", step.name, names[i])
					}
				}
			})
		}
	}
}
