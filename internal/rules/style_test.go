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

func TestADefaultStyleGivenAgainMovesLast(t *testing.T) {
	t.Parallel()
	first, second := rules.NewStyle(colored("first")), rules.NewStyle(colored("second"))
	n := dom.NewElement(dom.Div)

	rules.AddDefault(n, first)
	assert.Equal(t, []any{"first"}, wordsOf(rules.DefaultStyled(n)))
	rules.AddDefault(n, second)
	rules.AddDefault(n, first)
	assert.Equal(t, []any{"second", "first"}, wordsOf(rules.DefaultStyled(n)))

	rules.SetStyled(n, colored("own"))
	rules.Unstyle(n, "color")
	assert.Equal(t, []any{"second", "first"}, wordsOf(rules.DefaultStyled(n)), "kept as the own come and go")
}
