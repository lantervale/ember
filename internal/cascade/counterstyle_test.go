package cascade //nolint:testpackage // gathers the unexported counter styles

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/counterstyles"
	"github.com/lantervale/ember/internal/rules"
)

func TestTheCounterStylesOfEverySheetAreTheAuthors(t *testing.T) {
	first := &rules.Sheet{CounterStyles: []rules.SheetCounterStyle{
		{Rule: counterstyles.NewRule("mark", counterstyles.Symbols("a"))},
		{Rule: counterstyles.NewRule("other", counterstyles.Symbols("o"))},
	}}
	second := &rules.Sheet{CounterStyles: []rules.SheetCounterStyle{
		{Rule: counterstyles.NewRule("mark", counterstyles.Symbols("b"))},
	}}

	styles := authorStyles([]*rules.Sheet{first, second}, conditions.Media{})

	assert.Equal(t, "b", styles.Represent("mark", 1), "the last of a name wins")
	assert.Equal(t, "o", styles.Represent("other", 1))
	assert.Equal(t, "vii", styles.Represent("lower-roman", 7), "the predefined ones stand under them")
}

func TestWithNoCounterStyleOfTheirsThePredefinedOnesAreShared(t *testing.T) {
	styles := authorStyles([]*rules.Sheet{{}}, conditions.Media{})

	assert.Same(t, counterstyles.Predefined(), styles)
}
