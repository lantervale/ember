package style_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func TestARuleGivesASelectorItsDeclarations(t *testing.T) {
	t.Parallel()

	rule := style.Rule(selector.Class("item"), style.Width.Px(120))

	require.Len(t, rule.Selectors(), 1)
	assert.Equal(t, selector.Class("item"), rule.Selectors()[0])
	require.Len(t, rule.Declarations(), 1)
	width := rule.Declarations()[0]
	assert.Equal(t, "width", width.Name())
	specified, read := width.Specified()
	require.True(t, read)
	assert.Equal(t, style.Px(120), specified)
}

func TestAGroupGivesARuleItsDeclarationsInTheirPlace(t *testing.T) {
	t.Parallel()
	first, second, third := style.Width.Px(1), style.Width.Px(2), style.Width.Px(3)

	rule := style.Rule(selector.Any(), style.Group{first, second}, third)

	assert.Equal(t, []style.Declaration{first, second, third}, rule.Declarations())
}

func TestAlsoAddsSelectorsAndLeavesTheRuleAsItWas(t *testing.T) {
	t.Parallel()
	item := style.Rule(selector.Class("item"), style.Width.Px(120))

	both := item.Also(selector.Class("card"), selector.Any().Before())
	other := item.Also(selector.Class("other"))

	assert.Len(t, item.Selectors(), 1)
	require.Len(t, both.Selectors(), 3)
	assert.Equal(t, selector.Class("card"), both.Selectors()[1])
	assert.Equal(t, "before", both.Selectors()[2].PseudoElement())
	assert.Equal(t, selector.Class("other"), other.Selectors()[1])
	assert.Equal(t, item.Declarations(), both.Declarations())
}

func TestWhileGivesTheRuleItsLookAndLeavesTheFirstAsItWas(t *testing.T) {
	t.Parallel()
	item := style.Rule(selector.Class("item"), style.Width.Px(120))

	native := item.While(style.NativeLook)

	assert.Equal(t, style.AnyLook, item.Look())
	assert.Equal(t, style.NativeLook, native.Look())
}

func TestAWidthTakesASizeOrAKeyword(t *testing.T) {
	t.Parallel()

	half := style.Width.Is(style.Percent(50))
	inherited := style.Width.As(style.Inherit)

	specified, read := half.Specified()
	assert.True(t, read)
	assert.Equal(t, style.Percent(50), specified)
	_, read = inherited.Specified()
	assert.False(t, read)
	assert.Equal(t, style.Inherit, inherited.Keyword())
	assert.True(t, inherited.MayInherit())
}
