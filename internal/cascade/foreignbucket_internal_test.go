package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/selectors"
)

// TestABucketOfANameMayHoldAnElementOfAnyNamespace files a selector of a sheet by a name HTML
// has, and asks for elements of that name and of another.
func TestABucketOfANameMayHoldAnElementOfAnyNamespace(t *testing.T) {
	const svg = "http://www.w3.org/2000/svg"
	named := selectors.NewCompound(selectors.Parts{Type: "a", Everywhere: true})
	b := &buckets{}
	assert.True(t, b.file(&named, entry{}))

	assert.True(t, b.may(dom.NewElement(dom.A)), "an a of HTML")
	assert.True(t, b.may(dom.NewElementNS(svg, "a")), "an a of SVG")
	assert.False(t, b.may(dom.NewElementNS(svg, "g")), "a g of SVG")
	assert.False(t, b.may(dom.NewElement(dom.Div)), "a div")
}
