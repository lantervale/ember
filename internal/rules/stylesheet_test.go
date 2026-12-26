package rules_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/rules"
)

func TestAHintedSheetKeepsItsNameItsRulesAndItsHints(t *testing.T) {
	hint := func(attribute string) rules.Hint {
		return rules.Hint{Attributes: []string{attribute}}
	}
	plain := rules.NewStylesheet("look", rules.Rule{})

	once := rules.Hinted(plain, hint("width"))
	twice := rules.Hinted(once, hint("height"))

	assert.Equal(t, "look", twice.Name())
	assert.Len(t, twice.Rules(), 1)
	assert.Len(t, rules.HintsOf(twice), 2)
	assert.Equal(t, []string{"height"}, rules.HintsOf(twice)[1].Attributes)
	assert.Len(t, rules.HintsOf(once), 1, "the sheet it is made from is left as it was")
	assert.Empty(t, rules.HintsOf(plain))
	assert.Empty(t, rules.HintsOf(rules.Stylesheet{}))
}

func TestWithKeyframesLeavesTheSheetItIsAskedOfAsItWas(t *testing.T) {
	t.Parallel()
	first, second := rules.NewKeyframeSet("first", nil), rules.NewKeyframeSet("second", nil)
	plain := rules.NewStylesheet("sheet", rules.Rule{})

	held := plain.WithKeyframes(first).WithKeyframes(second)

	assert.Empty(t, rules.SetOf(plain).Keyframes)
	assert.Equal(t, []rules.KeyframeSet{first, second}, rules.SetOf(held).Keyframes)
	assert.Equal(t, "sheet", held.Name())
	assert.Len(t, held.Rules(), 1)
}
