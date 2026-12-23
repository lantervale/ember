package rules_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/conditions"
	"github.com/lantervale/ember/ui/internal/rules"
	"github.com/lantervale/ember/ui/internal/selectors"
)

func TestARuleGivesWhatItWasMadeOf(t *testing.T) {
	width := rules.NewDeclaration(rules.Parts{Name: "width"})
	container := &conditions.ContainerRule{}
	scope := rules.NewScope(rules.ScopeParts{Written: "(.card)"})
	item := selectors.Of(selectors.Class("item"))

	rule := rules.NewRule(rules.RuleParts{
		Selectors:    []selectors.Selector{item},
		Declarations: []rules.Declaration{width},
		Pos:          rules.Pos{Line: 3, Col: 1},
		Containers:   []*conditions.ContainerRule{container},
		Scope:        scope,
		Starting:     true,
	})

	require.Len(t, rule.Selectors(), 1)
	require.Len(t, rule.Declarations(), 1)
	assert.Equal(t, "width", rule.Declarations()[0].Name())
	assert.Equal(t, rules.Pos{Line: 3, Col: 1}, rule.Pos())
	assert.Equal(t, []*conditions.ContainerRule{container}, rule.Containers())
	assert.Same(t, scope, rule.Scope())
	assert.True(t, rule.Starting())
}

func TestARuleOfNoConditionAppliesEverywhere(t *testing.T) {
	rule := rules.NewRule(rules.RuleParts{})

	assert.Empty(t, rule.Containers())
	assert.Nil(t, rule.Scope())
	assert.False(t, rule.Starting())
}
