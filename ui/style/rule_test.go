package style_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/media"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func TestARuleGivesASelectorItsDeclarations(t *testing.T) {
	t.Parallel()

	rule := style.Rule(selector.Class("item"), style.Width(style.Px(120)))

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
	first, second, third := style.Width(style.Px(1)), style.Width(style.Px(2)), style.Width(style.Px(3))

	rule := style.Rule(selector.Any(), style.Group{first, second}, third)

	assert.Equal(t, []style.Declaration{first, second, third}, rule.Declarations())
}

func TestAlsoAddsSelectorsAndLeavesTheRuleAsItWas(t *testing.T) {
	t.Parallel()
	item := style.Rule(selector.Class("item"), style.Width(style.Px(120)))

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
	item := style.Rule(selector.Class("item"), style.Width(style.Px(120)))

	native := item.While(style.NativeLook)

	assert.Equal(t, style.AnyLook, item.Look())
	assert.Equal(t, style.NativeLook, native.Look())
}

func TestAWidthTakesASize(t *testing.T) {
	t.Parallel()

	half := style.Width(style.Percent(50))

	specified, read := half.Specified()
	assert.True(t, read)
	assert.Equal(t, style.Percent(50), specified)
	assert.Equal(t, style.NoKeyword, half.Keyword())
	assert.Nil(t, half.Late())
}

func TestAHeightTakesWhatAWidthDoes(t *testing.T) {
	t.Parallel()

	tall := style.Height(style.Px(40))

	specified, read := tall.Specified()
	assert.True(t, read)
	assert.Equal(t, "height", tall.Name())
	assert.Equal(t, style.Px(40), specified)
	inherited := style.Height(style.Inherit)
	assert.Equal(t, style.Inherit, inherited.Keyword())
}

func TestAWidthTakesAKeywordOfTheCascade(t *testing.T) {
	t.Parallel()

	inherited := style.Width(style.Inherit)
	unset := style.Width(style.Unset)

	_, read := inherited.Specified()
	assert.False(t, read)
	assert.Equal(t, style.Inherit, inherited.Keyword())
	assert.True(t, inherited.MayInherit())
	assert.False(t, unset.MayInherit())
}

func TestAWidthTakesALateValue(t *testing.T) {
	t.Parallel()
	late := &style.Late[style.Size]{
		For: func(style.Element) (style.Value[style.Size], bool) {
			return style.Value[style.Size]{Specified: style.Px(3)}, true
		},
	}

	width := style.Width(late)

	_, read := width.Specified()
	assert.False(t, read, "it is read on each element")
	assert.Same(t, late, width.Late())
	assert.True(t, width.MayInherit(), "it may settle to inherit")
}

func TestWhenGivesAnotherRuleAndLeavesTheFirstAsItWas(t *testing.T) {
	t.Parallel()
	item := style.Rule(selector.Class("item"), style.Width(style.Px(120)))

	narrow := item.When(media.MaxWidth(880))

	assert.Nil(t, item.Condition())
	require.NotNil(t, narrow.Condition())
	assert.Equal(t, media.MaxWidth(880), *narrow.Condition())
	sel := narrow.Selectors()[0]
	assert.Equal(t, item.Weight(sel), narrow.Weight(sel), "a condition weighs nothing")
}
