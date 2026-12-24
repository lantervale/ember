package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/rules"
)

func TestAKeyframesEasingIsTheOneItGives(t *testing.T) {
	t.Parallel()
	linear := computed.Easing{Kind: computed.Linear}
	easeIn := computed.Easing{Kind: computed.EaseIn}

	assert.Equal(t, linear, keyframeEasing(given([]computed.Easing{linear})))
	assert.Equal(t, computed.Easing{}, keyframeEasing(given([]computed.Easing{linear, easeIn})), "a list is ease")
	assert.Equal(t, computed.Easing{}, keyframeEasing(&rules.Declaration{}), "a value not read is ease")
}

func TestAKeyframesCompositionIsTheFirstItGives(t *testing.T) {
	t.Parallel()
	accumulated := given([]computed.Composite{computed.ComposeAccumulate, computed.ComposeReplace})

	assert.Equal(t, computed.ComposeAdd, keyframeComposite(given([]computed.Composite{computed.ComposeAdd})))
	assert.Equal(t, computed.ComposeAccumulate, keyframeComposite(accumulated))
	assert.Equal(t, computed.ComposeReplace, keyframeComposite(&rules.Declaration{}), "a value not read replaces")
}

// given is a declaration whose value was read as specified.
func given(specified any) *rules.Declaration {
	declaration := rules.NewDeclaration(rules.Parts{
		Specified: specified,
		Read:      true,
	})

	return &declaration
}
