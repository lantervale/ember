package rules_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

func colored(word string) rules.Declaration {
	return rules.NewDeclaration(rules.Parts{
		Name:      "color",
		Specified: word,
		Read:      true,
	})
}

func wordsOf(declarations []*rules.Declaration) []any {
	var words []any
	for _, d := range declarations {
		specified, _ := d.Specified()
		words = append(words, specified)
	}

	return words
}

// The one given last wins, a Style as a setting, and what an element has already last is
// no change.
func TestAStyleGivenAgainMovesLast(t *testing.T) {
	t.Parallel()
	first, second := rules.NewStyle(colored("first")), rules.NewStyle(colored("second"))
	n := dom.NewElement(dom.Div)
	declared := func() []any {
		_, after := rules.Styled(n)

		return wordsOf(after)
	}

	rules.SetStyled(n, first, second)
	assert.Equal(t, []any{"first", "second"}, declared())

	rules.SetStyled(n, first)
	assert.Equal(t, []any{"second", "first"}, declared())

	rules.SetStyled(n, colored("plain"))
	assert.Equal(t, []any{"second", "first", "plain"}, declared())

	dom.Data(n).Dirty = 0
	rules.SetStyled(n, colored("plain"))
	assert.Zero(t, dom.Data(n).Dirty, "the plain one again")

	rules.SetStyled(n, second)
	assert.Equal(t, []any{"first", "plain", "second"}, declared())
	dom.Data(n).Dirty = 0
	rules.SetStyled(n, second)
	assert.Zero(t, dom.Data(n).Dirty, "the last style again")

	rules.SetStyled(n, colored("plain"))
	assert.Equal(t, []any{"first", "second", "plain"}, declared())

	rules.Unstyle(n, "color")
	assert.Equal(t, []any{"first", "second"}, declared(), "a Style keeps its own")
}

// baseStylesOf are the declarations of n's base styles, whatever they ask.
func baseStylesOf(n *dom.Node) []*rules.Declaration {
	var given []*rules.Declaration
	rules.BaseStyles(n, func(s *rules.Style) {
		for _, part := range s.StyleParts() {
			given = append(given, part.Declarations...)
		}
	})

	return given
}

func TestABaseStyleGivenAgainMovesLast(t *testing.T) {
	t.Parallel()
	first, second := rules.NewStyle(colored("first")), rules.NewStyle(colored("second"))
	n := dom.NewElement(dom.Div)

	rules.AddBaseStyle(n, first)
	assert.Equal(t, []any{"first"}, wordsOf(baseStylesOf(n)))
	rules.AddBaseStyle(n, second)
	rules.AddBaseStyle(n, first)
	assert.Equal(t, []any{"second", "first"}, wordsOf(baseStylesOf(n)))

	rules.SetStyled(n, colored("own"))
	rules.Unstyle(n, "color")
	assert.Equal(t, []any{"second", "first"}, wordsOf(baseStylesOf(n)), "kept as the own come and go")
}

func TestAnElementWithoutAParentIsNotWhatIsAskedOfOne(t *testing.T) {
	t.Parallel()
	inHovered := rules.OfParent(rules.Condition{State: dom.Hover})
	child, parent := dom.NewElement(dom.Div), dom.NewElement(dom.Div)
	dom.SetState(child, dom.Hover, true)
	assert.False(t, inHovered.Holds(child))

	parent.Append(child)
	assert.False(t, inHovered.Holds(child), "the parent is not hovered")

	dom.SetState(parent, dom.Hover, true)
	assert.True(t, inHovered.Holds(child))
	assert.False(t, inHovered.Holds(parent))
}

func TestTwoConditionsOfAParentAreTheSameByWhatTheyAsk(t *testing.T) {
	t.Parallel()
	asked := func(state dom.State, levels int) *rules.ParentCondition {
		condition := rules.Condition{State: state}
		for range levels {
			condition = rules.OfParent(condition)
		}

		return condition.Parents[0]
	}

	assert.True(t, asked(dom.Hover, 1).Same(asked(dom.Hover, 1)))
	assert.False(t, asked(dom.Hover, 1).Same(asked(dom.Active, 1)))
	assert.False(t, asked(dom.Hover, 1).Same(asked(dom.Hover, 2)))
}

func TestWhatAsksAParentIsNotAlwaysThere(t *testing.T) {
	t.Parallel()
	inHovered := rules.OfParent(rules.Condition{State: dom.Hover})
	s := rules.NewStyle(
		colored("always"),
		rules.While(inHovered, colored("in a hovered one")),
	)
	n := dom.NewElement(dom.Div)
	rules.SetStyled(n, s)

	_, after := rules.Styled(n)

	assert.Equal(t, []any{"always"}, wordsOf(after))
}

// A kit gives each control it makes a base style: what a node keeps of the first is room in
// its own rare part, and nothing made for the style.
func TestTheFirstBaseStyleOfANodeMakesNothingOfItsOwn(t *testing.T) {
	s := rules.NewStyle()
	room := testing.AllocsPerRun(100, func() {
		dom.SetStyled(dom.NewElement(dom.Div), s, 0, 0)
	})

	given := testing.AllocsPerRun(100, func() {
		rules.AddBaseStyle(dom.NewElement(dom.Div), s)
	})

	assert.LessOrEqual(t, given, room)
}
