package css //nolint:testpackage // tests the unexported serialisation of a specified value

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAnAnchorFunctionIsSpecifiedWithItsNameFirst(t *testing.T) {
	for _, c := range []struct{ name, src, want string }{
		{"left", "anchor(inside --foo)", "anchor(--foo inside)"},
		{"left", "anchor(--foo inside)", "anchor(--foo inside)"},
		{"left", "anchor(50% --foo, 1px)", "anchor(--foo 50%, 1px)"},
		{"left", "anchor(right)", "anchor(right)"},
		{"left", "calc(anchor(top --a) + 1px)", "calc(anchor(--a top) + 1px)"},
		{"left", "anchor(left --a, anchor(right --b))", "anchor(--a left, anchor(--b right))"},
		{"width", "anchor-size(width --foo)", "anchor-size(--foo width)"},
		{"width", "anchor-size(--foo)", "anchor-size(--foo)"},
		{"width", "anchor-size(block --foo, 10px)", "anchor-size(--foo block, 10px)"},
	} {
		assert.Equal(t, c.want, specified(c.name, componentsOf(c.src)), c.src)
	}
}

func TestAnAnchorSideMayBeAMathFunctionOfPercentages(t *testing.T) {
	for _, src := range []string{"anchor(min(50%, 100%))", "anchor(--a max(10%, 20%))", "anchor(calc(50%))"} {
		assert.NoError(t, validate("left", componentsOf(src)), src)
	}
	assert.Error(t, validate("left", componentsOf("anchor(min(50%, 10px))")))
}
