package rules_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

func setting(name string, value any) rules.Declaration {
	return rules.NewDeclaration(rules.Parts{Name: name, Specified: value, Read: true})
}

func styledOf(n *dom.Node) map[string]any {
	out := map[string]any{}
	for _, d := range rules.Styled(n) {
		value, _ := d.Specified()
		out[d.Name()] = value
	}

	return out
}

func TestASettingTakesThePlaceOfItsPropertysAndLeavesTheOthers(t *testing.T) {
	t.Parallel()
	n := dom.NewElement(dom.Div)

	rules.SetStyled(n, setting("left", 10), setting("top", 20))
	rules.SetStyled(n, setting("left", 30))

	assert.Equal(t, map[string]any{"left": 30, "top": 20}, styledOf(n))
}

func TestSettingsAnElementHasAlreadyChangeNothing(t *testing.T) {
	t.Parallel()
	n := dom.NewElement(dom.Div)
	rules.SetStyled(n, setting("left", 10))
	dom.Data(n).Dirty = 0

	rules.SetStyled(n, setting("left", 10))
	assert.Zero(t, dom.Data(n).Dirty)

	rules.SetStyled(n, setting("left", 11))
	assert.Equal(t, dom.DirtyStyle, dom.Data(n).Dirty)
}

func TestUnstyleTakesOffOneProperty(t *testing.T) {
	t.Parallel()
	n := dom.NewElement(dom.Div)
	rules.SetStyled(n, setting("left", 10), setting("top", 20))

	rules.Unstyle(n, "left")
	assert.Equal(t, map[string]any{"top": 20}, styledOf(n))

	rules.Unstyle(n, "top")
	assert.Nil(t, dom.Data(n).Styled)

	dom.Data(n).Dirty = 0
	rules.Unstyle(n, "top")
	assert.Zero(t, dom.Data(n).Dirty, "nothing to take off")
}

func TestUnstyleLeavesTheBlockWrittenLastTheWinner(t *testing.T) {
	t.Parallel()
	n := dom.NewElement(dom.Div)
	rules.SetStyled(n, setting("left", 10), setting("top", 20))
	n.SetStyle("top: 5px")

	rules.Unstyle(n, "left")

	assert.True(t, dom.Data(n).TextLast)
}
