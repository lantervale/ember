package rules_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/rules"
	"github.com/lantervale/ember/ui/internal/selectors"
)

// nested are elements of the classes, each in the one before it.
func nested(classes ...string) []*dom.Node {
	elements := make([]*dom.Node, len(classes))
	for i, class := range classes {
		elements[i] = dom.NewElement(dom.Div)
		elements[i].SetAttr("class", class)
		if i > 0 {
			elements[i-1].Append(elements[i])
		}
	}

	return elements
}

func classes(names ...string) []selectors.Selector {
	sels := make([]selectors.Selector, len(names))
	for i, name := range names {
		sels[i] = selectors.Class(name)
	}

	return sels
}

func TestAScopeHoldsFromItsNearestRootDownToItsEnd(t *testing.T) {
	tree := nested("page", "card", "card", "item", "end", "item")
	scope := rules.NewScope(rules.ScopeParts{
		Start: classes("card"),
		End:   classes("end"),
	})
	item := selectors.Class("item")

	near, inside := rules.MatchesInScope(scope, item, tree[3])
	_, pastTheEnd := rules.MatchesInScope(scope, item, tree[5])
	_, aboveTheRoot := rules.MatchesInScope(scope, selectors.Class("page"), tree[0])
	_, another := rules.MatchesInScope(scope, selectors.Class("other"), tree[3])

	assert.True(t, inside)
	assert.Equal(t, 1, near)
	assert.False(t, pastTheEnd)
	assert.False(t, aboveTheRoot)
	assert.False(t, another)
}

func TestAScopeOfNoStartIsRootedAtTheRootElement(t *testing.T) {
	tree := nested("page", "card", "item")
	scope := rules.NewScope(rules.ScopeParts{})

	near, ok := rules.MatchesInScope(scope, selectors.Class("item"), tree[2])

	assert.True(t, ok)
	assert.Equal(t, 2, near)
}

func TestAScopeInAnotherHasItsRootsThere(t *testing.T) {
	outer := rules.NewScope(rules.ScopeParts{
		Start: classes("card"),
		End:   classes("end"),
	})
	inner := rules.NewScope(rules.ScopeParts{
		Start:  classes("list"),
		Parent: outer,
	})
	item := selectors.Class("item")

	inBoth := nested("card", "list", "item")
	_, both := rules.MatchesInScope(inner, item, inBoth[2])

	inInner := nested("page", "list", "item")
	_, innerAlone := rules.MatchesInScope(inner, item, inInner[2])

	rootPastTheEnd := nested("card", "end", "list", "item")
	_, past := rules.MatchesInScope(inner, item, rootPastTheEnd[3])

	assert.True(t, both)
	assert.False(t, innerAlone)
	assert.False(t, past)
}

func TestAScopeSaysWhatItIsMadeOf(t *testing.T) {
	outer := rules.NewScope(rules.ScopeParts{Written: "(.card)"})
	inner := rules.NewScope(rules.ScopeParts{
		Written: "(.list) to (.end)",
		Start:   classes("list"),
		End:     classes("end"),
		Parent:  outer,
	})

	assert.Equal(t, "(.list) to (.end)", inner.Written())
	assert.Same(t, outer, inner.Parent())
	assert.Equal(t, []*rules.Scope{outer, inner}, rules.ScopeChain(inner))
	assert.Empty(t, rules.ScopeChain(nil))
	assert.Equal(t, classes("list", "end"), rules.ScopeSelectors(inner))
}
