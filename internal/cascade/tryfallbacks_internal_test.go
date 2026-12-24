package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/properties"
	"github.com/lantervale/ember/internal/rules"
)

// Without the language no value is turned, so a fallback with a tactic is no
// fallback, and one without is its declarations as they are.
func TestNoTacticIsAppliedWithoutTheLanguage(t *testing.T) {
	t.Parallel()
	long := make([]*rules.Declaration, len(longhands))
	long[properties.Index["top"]] = &rules.Declaration{}

	same, turned := noTryTurner{}.Turned(readOf(&ctx{}), long, nil)
	assert.True(t, turned)
	assert.Equal(t, long, same)

	_, turned = noTryTurner{}.Turned(readOf(&ctx{}), long, []computed.Flip{computed.FlipBlock})
	assert.False(t, turned)
}
