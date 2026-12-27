package css_test

import (
	"slices"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui"
)

// colliding are two names of the kind, prefix first, that dom.NameHash
// gives one hash: found by counting, a few tens of thousands of names in.
func colliding(kind byte, prefix string) (string, string) {
	seen := map[uint32]string{}
	for i := 0; ; i++ {
		name := prefix + strconv.FormatInt(int64(i), 36)
		h := dom.NameHash(kind, name)
		if other, ok := seen[h]; ok {
			return other, name
		}
		seen[h] = name
	}
}

// Two names sharing a hash share a bucket of the cascade's index, and the
// selector tells them apart: the rule of the other name is tried for
// nothing, never applied, by its class, its id or its attribute.
func TestNamesSharingAHashAreToldApartByTheSelector(t *testing.T) {
	t.Parallel()
	classA, classB := colliding('c', "c")
	idA, idB := colliding('i', "i")
	attrA, attrB := colliding('a', "data-")
	require.NotEqual(t, classA, classB)
	require.Equal(t, dom.NameHash('c', classA), dom.NameHash('c', classB))

	item := html.Div(ui.Class(classA), ui.ID(idA), ui.Attr(attrA, "x"))
	other := html.Div(ui.Class(classB), ui.ID(idB), ui.Attr(attrB, "x"))
	doc := page(item, css.CSS(
		"."+classA+" { width: 20px } ."+classB+" { width: 30px }"+
			" #"+idA+" { height: 1px } #"+idB+" { height: 2px }"+
			" ["+attrA+"] { margin-left: 1px } ["+attrB+"] { margin-left: 2px }",
	))
	doc.Body().Append(other)

	for property, want := range map[string]string{"width": "20px", "height": "1px", "margin-left": "1px"} {
		got, known := css.ComputedValueBeforeLayout(doc, item, property)
		assert.True(t, known, property)
		assert.Equal(t, want, got, property+" of the first name")
	}
	for property, want := range map[string]string{"width": "30px", "height": "2px", "margin-left": "2px"} {
		got, _ := css.ComputedValueBeforeLayout(doc, other, property)
		assert.Equal(t, want, got, property+" of the second name")
	}

	named := []string{"." + classA, "." + classB, "#" + idA, "#" + idB, "[" + attrA + "]", "[" + attrB + "]"}
	assert.ElementsMatch(
		t,
		[]string{"." + classA, "#" + idA, "[" + attrA + "]"},
		matchedAmong(doc, item, named),
		"the first element's own rules alone",
	)
	assert.ElementsMatch(
		t,
		[]string{"." + classB, "#" + idB, "[" + attrB + "]"},
		matchedAmong(doc, other, named),
		"the second element's own rules alone",
	)

	other.AddClass(classA)
	other.SetAttr(attrA, "x")
	assert.ElementsMatch(
		t,
		[]string{"." + classA, "." + classB, "#" + idB, "[" + attrA + "]", "[" + attrB + "]"},
		matchedAmong(doc, other, named),
		"an element of both names matches each rule once",
	)
}

// matchedAmong are the selectors of the rules matching n that are among
// those named, leaving out the default sheet's.
func matchedAmong(doc *ui.Document, n *dom.Node, named []string) []string {
	var matched []string
	for _, m := range css.MatchedRules(doc, n) {
		if slices.Contains(named, m.Selector) {
			matched = append(matched, m.Selector)
		}
	}

	return matched
}
