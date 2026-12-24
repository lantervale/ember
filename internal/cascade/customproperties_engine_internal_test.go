package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

// An animation's override of a custom property is read in place of the one the
// element inherits, and an unset one takes it away: the customs are set typed
// on the parent, nothing is parsed.
func TestAnAnimatedCustomIsReadInPlaceOfTheInheritedOne(t *testing.T) {
	t.Parallel()

	inherited := computed.Customs{}.Edit(2)
	inherited.Set("--a", computed.Custom{Value: "1px"})
	inherited.Set("--b", computed.Custom{Value: "2px"})
	parent := computed.Blank()
	parent.Customs = inherited.Customs()
	x := &ctx{c: computed.Blank(), parent: parent, env: &measures{}}
	x.over = []override{
		{index: -1, custom: "--a", value: "6px"},
		{index: -1, custom: "--b", unset: true},
	}

	x.customs(cascaded{})

	moved, has := x.SettledCustom("--a")
	assert.True(t, has)
	assert.Equal(t, any("6px"), moved.Value)
	_, has = x.SettledCustom("--b")
	assert.False(t, has)
}
