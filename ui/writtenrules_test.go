package ui_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestARulesSelectorsAreWrittenAsCSSOMWritesThem(t *testing.T) {
	d, _ := sheetsDoc()
	s := css.AddSheet(d, `li:nth-child( +n + 7 )   >   .x , p::before { color: red }
@media (min-width: 1px) { li:nth-child( +n + 7 ) { color: red } }
.a { & .b { color: red } }
[data-x="{"]:NTH-OF-TYPE(odd) { color: red }`)

	rules := s.Rules()

	require.Len(t, rules, 4)
	assert.Equal(t, `li:nth-child(n+7) > .x, p::before { color: red }`, rules[0], "a style rule's selectors")
	assert.Equal(t, `@media (min-width: 1px) { li:nth-child( +n + 7 ) { color: red } }`, rules[1], "an at-rule as written")
	assert.Equal(t, ".a {\n  & .b { color: red; }\n}", rules[2], "a rule with nested rules as CSSOM writes it")
	assert.Equal(t, `[data-x="{"]:nth-of-type(2n+1) { color: red }`, rules[3], "a brace in a string is no block")
}

func TestAnInsertedRuleIsWrittenAsCSSOMWritesIt(t *testing.T) {
	d, _ := sheetsDoc()
	s := css.AddSheet(d, `.box { width: 200px; }`)

	require.NoError(t, css.InsertRule(s, 1, `.box:nth-last-child( 2n + 0 ){}`))

	assert.Equal(t, `.box:nth-last-child(2n) {}`, s.Rules()[1])
	assert.Equal(t, s.Rules()[1], s.Rule(1), "one rule reads as in the list")
	assert.Empty(t, s.Rule(2), "a place past the rules")
}
