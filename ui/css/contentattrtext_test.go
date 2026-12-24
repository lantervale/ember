package css //nolint:testpackage // reads computed values off dom

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
)

func TestContentsComputedValueWritesAnAttributeAsAString(t *testing.T) {
	s := sheet(t, `.a { content: attr(data-foo) }
.b { content: attr(data-none) }
.c { content: "x" attr(data-foo) }`)
	a, b, c := el(dom.Div, "", "a"), el(dom.Div, "", "b"), el(dom.Div, "", "c")
	a.SetAttr("data-foo", "abc")
	c.SetAttr("data-foo", "7")
	root := page(a, b, c)
	tr := cascade.NewTransitions()
	tr.Compute(root, []*Sheet{s})

	got, _ := Inspect(tr.Element(a)).ComputedValue("content")
	assert.Equal(t, `"abc"`, got, "the attribute, as a string")
	got, _ = Inspect(tr.Element(b)).ComputedValue("content")
	assert.Equal(t, `""`, got, "an attribute the element lacks")
	got, _ = Inspect(tr.Element(c)).ComputedValue("content")
	assert.Equal(t, `"x" "7"`, got, "among other values")
}
