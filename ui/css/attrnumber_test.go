package css //nolint:testpackage // reads computed styles off dom

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
)

func TestAttrReadsANumberAsOne(t *testing.T) {
	s := sheet(t, `.a { font-weight: attr(data-w number) }
.b { font-weight: attr(data-w number, 300) }
.c { order: attr(data-w number) }`)
	a, b, c := el(dom.Div, "", "a"), el(dom.Div, "", "b"), el(dom.Div, "", "c")
	a.SetAttr("data-w", "10")
	b.SetAttr("data-w", "10px")
	c.SetAttr("data-w", "3")
	cascade.Compute(page(a, b, c), []*Sheet{s})

	assert.Equal(t, float32(10), styleOf(a).Font.Weight, "a number")
	assert.Equal(t, float32(300), styleOf(b).Font.Weight, "a length is no number: the fallback")
	assert.Equal(t, 3, styleOf(c).Order, "an integer property")
}
