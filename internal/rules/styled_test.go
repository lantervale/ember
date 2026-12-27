package rules_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

func setting(name string, value any) rules.Declaration {
	return rules.NewDeclaration(rules.Parts{Name: name, Specified: value, Read: true})
}

func styledOf(n *dom.Node) map[string]any {
	before, after := rules.Styled(n)
	out := map[string]any{}
	for _, d := range slices.Concat(before, after) {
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

	rules.SetStyled(n)
	assert.Zero(t, dom.Data(n).Dirty, "nothing given")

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
	assert.Nil(t, dom.Data(n).Styled())

	dom.Data(n).Dirty = 0
	rules.Unstyle(n, "top")
	assert.Zero(t, dom.Data(n).Dirty, "nothing to take off")
}

func namesOf(list []*rules.Declaration) []string {
	names := make([]string, len(list))
	for i, d := range list {
		names[i] = d.Name()
	}

	return names
}

func TestEachSettingKeepsItsPlaceAroundTheText(t *testing.T) {
	t.Parallel()
	n := dom.NewElement(dom.Div)
	rules.SetStyled(n, setting("left", 10), setting("top", 20))
	n.SetAttr("style", "left: 5px")

	rules.SetStyled(n, setting("z-index", 1))
	before, after := rules.Styled(n)
	assert.Equal(t, []string{"left", "top"}, namesOf(before), "still under the text")
	assert.Equal(t, []string{"z-index"}, namesOf(after))

	rules.SetStyled(n, setting("top", 20))
	before, after = rules.Styled(n)
	assert.Equal(t, []string{"left"}, namesOf(before))
	assert.Equal(t, []string{"z-index", "top"}, namesOf(after), "written again after the text")

	rules.Unstyle(n, "left")
	before, after = rules.Styled(n)
	assert.Empty(t, before)
	assert.Equal(t, []string{"z-index", "top"}, namesOf(after))
}
