package selectors_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/selectors"
)

func TestRefiningASelectorLeavesItAsItWas(t *testing.T) {
	base := selectors.Class("a").Class("b")

	left := base.Class("left")
	right := base.Class("right").ID("x")
	base.Child(left)

	assert.Equal(t, ".a.b", base.String())
	assert.Equal(t, ".a.b.left", left.String())
	assert.Equal(t, "#x.a.b.right", right.String())
	assert.Equal(t, selectors.Specificity{0, 2, 0}, base.Specificity())
	assert.Equal(t, selectors.Specificity{1, 3, 0}, right.Specificity())
}

func TestAskingForOneOfNoSelectors(t *testing.T) {
	e := dom.NewElement(dom.Div)

	assert.False(t, selectors.Any().Is().Matches(e))
	assert.False(t, selectors.Any().Where().Matches(e))
	assert.False(t, selectors.Any().Has(selectors.Child).Matches(e))
	assert.True(t, selectors.Any().Not().Matches(e))
}

func TestWhatFollowsAPseudoElementTakesItsPlace(t *testing.T) {
	before := selectors.NewSelector(selectors.Complex{
		Compounds:     []selectors.Compound{selectors.NewCompound(selectors.Parts{Type: "p"})},
		PseudoElement: "before",
	})

	assert.Equal(t, "p::before", before.String())
	assert.Equal(t, "p > .a", before.Child(selectors.Class("a")).String())
}
