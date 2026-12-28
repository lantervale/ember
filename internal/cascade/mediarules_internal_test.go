package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/rules"
)

func TestAStartingRuleIsOffButForTheStartingStyleUnderItsMedia(t *testing.T) {
	t.Parallel()
	holding := conditions.On(conditions.ColorBits)
	failing := conditions.On(conditions.Grid)
	starting := rules.NewRule(rules.RuleParts{Starting: true})
	sheet := &rules.Sheet{
		Media: []*conditions.List{
			conditions.NewList("(color)", conditions.NewQuery(&holding)),
			conditions.NewList("(grid)", conditions.NewQuery(&failing)),
		},
		Rules: []rules.SheetRule{
			{},
			{Rule: starting},
			{Rule: starting, Media: []int{0}},
			{Rule: starting, Media: []int{1}},
			{Media: []int{1}},
		},
	}

	styled := rulesOff([]*rules.Sheet{sheet}, conditions.Media{}, false)
	started := rulesOff([]*rules.Sheet{sheet}, conditions.Media{}, true)

	assert.Equal(t, [][]bool{{false, true, true, true, true}}, styled)
	assert.Equal(t, [][]bool{{false, false, false, true, true}}, started)
}
