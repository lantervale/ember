package style_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

func TestASheetIsItsRulesInTheirOrder(t *testing.T) {
	t.Parallel()
	item := style.Rule(selector.Class("item"), style.Width(style.Px(1)))
	card := style.Rule(selector.Class("card"), style.Width(style.Px(2)))

	sheet := style.Sheet("shop", item, card)

	assert.Equal(t, "shop", sheet.Name())
	assert.Equal(t, []style.Ruleset{item, card}, sheet.Rules())
}

func TestAStylesheetNeverMadeHasNoRules(t *testing.T) {
	t.Parallel()

	assert.Empty(t, style.Stylesheet{}.Name())
	assert.Empty(t, style.Stylesheet{}.Rules())
}
