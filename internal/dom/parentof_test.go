package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/dom"
)

func TestTheEngineFindsNothingAboveTheTopOfAPage(t *testing.T) {
	for _, kind := range []dom.Kind{dom.KindDocument, dom.KindFragment} {
		above := dom.NewOfKind(kind, "", "")
		top, child := dom.NewElement(dom.HTML), dom.NewElement(dom.Body)
		above.Append(top)
		top.Append(child)

		assert.Same(t, above, top.Parent())
		assert.Same(t, above, dom.FamilyOf(top), "where it has its siblings")
		assert.Nil(t, dom.ParentOf(top))
		assert.Nil(t, dom.DrawnIn(top))
		assert.Same(t, top, dom.ParentOf(child))
	}
	assert.Nil(t, dom.ParentOf(dom.NewElement(dom.Div)))
}
