package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

// linkPage is an a holding a paragraph, between two others, and the a.
func linkPage(href bool) (*dom.Node, *dom.Node) {
	link := with(el(dom.A, "link"), el(dom.P, "inside"))
	if href {
		link.SetAttr("href", "x")
	}

	return page(el(dom.P, "before"), link, el(dom.P, "after")), link
}

func TestASelectorThatReadsALinkFollowsItsHref(t *testing.T) {
	selectors := []string{
		":link + p",
		":any-link ~ p",
		":link p",
		"a:not(:link) + p",
		"a:not(:link) > p",
		"p:has(+ :link)",
		"body:has(> :link) p",
		":link",
	}

	for _, selector := range selectors {
		t.Run(selector, func(t *testing.T) {
			sheet, warns := Parse("test.css", selector+" { width: 50px }")
			assert.Empty(t, warns)
			sheets := []*rules.Sheet{sheet}
			root, link := linkPage(false)
			moving := cascade.NewTransitions()
			moving.Compute(root, sheets)

			for _, href := range []bool{true, false} {
				if href {
					link.SetAttr("href", "x")
				} else {
					link.RemoveAttr("href")
				}
				moving.Compute(root, sheets)

				fresh, _ := linkPage(href)
				cascade.NewTransitions().Compute(fresh, sheets)
				got, names := everyStyle(root)
				want, _ := everyStyle(fresh)
				for i := range want {
					assert.Empty(t, differing(want[i], got[i]), "href %v, %s", href, names[i])
				}
			}
		})
	}
}
