package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/dom"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

const placesSheet = `
	* { width: auto }
	:nth-child(1) { margin-left: 1px }
	:nth-last-child(1) { margin-right: 2px }
	:nth-child(2 of .b) { margin-top: 3px }
	:first-of-type { margin-bottom: 4px }
	:only-child { padding-left: 5px }
	.b { width: calc(random(1px, 9px) * 0) }
`

func valueOf(d *ui.Document, n *ui.Node, property string) string {
	value, _ := css.ComputedValue(d, n, property)

	return value
}

// TestTheTopOfAPageGivenHasAPlaceAmongItsSiblings holds rules of places on the html of a page
// given, whose parent is a document node.
func TestTheTopOfAPageGivenHasAPlaceAmongItsSiblings(t *testing.T) {
	page := dom.NewOfKind(dom.KindDocument, "", "")
	html := dom.NewElement("html")
	html.SetAttr("class", "b")
	html.Append(dom.NewElement("body"))
	page.Append(dom.NewOfKind(dom.KindComment, "", "first"), html)
	d := usual.Document(css.CSS(placesSheet), ui.Page(page))

	d.Layout(geom.V2(300, 200))

	for property, want := range map[string]string{
		"margin-left": "1px", "margin-right": "2px", "margin-bottom": "4px", "padding-left": "5px",
	} {
		assert.Equal(t, want, valueOf(d, html, property), property)
	}
	d.SelectAll()
	assert.Empty(t, d.Selection().Text)
}

// TestTheChildrenOfAFragmentHaveTheirPlaces holds what a script asks of elements that stand in a
// fragment: their siblings there count, as in a browser, few as many.
func TestTheChildrenOfAFragmentHaveTheirPlaces(t *testing.T) {
	for _, count := range []int{3, 40} {
		fragment := dom.NewOfKind(dom.KindFragment, "", "")
		var made []*ui.Node
		for range count {
			n := dom.NewElement("div")
			n.SetAttr("class", "b")
			made = append(made, n)
			fragment.Append(n)
		}

		for selector, want := range map[string]int{
			":first-child": 0, ":nth-child(2)": 1, ":nth-child(3 of .b)": 2,
			":nth-last-child(1)": count - 1, ":nth-last-of-type(2)": count - 2,
		} {
			assert.Equal(t, []int{want}, matched(t, made, selector), "%s of %d", selector, count)
		}
	}
}

// matched are the places in nodes of those that a selector matches.
func matched(t *testing.T, nodes []*ui.Node, selector string) []int {
	t.Helper()
	selectors, err := css.ParseSelectors(selector)
	require.NoError(t, err)

	var places []int
	for i, n := range nodes {
		if selectors[0].Matches(n) {
			places = append(places, i)
		}
	}

	return places
}
