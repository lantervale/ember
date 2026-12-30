package cascade

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
)

func TestAnUnregisteredCustomPropertyFlipsHalfway(t *testing.T) {
	t.Parallel()
	tr := NewTransitions()

	move := tr.customMotion("--free")
	early, moves := move(computed.CustomEnd{Value: "a"}, computed.CustomEnd{Value: "b"}, 0.25)
	late, _ := move(computed.CustomEnd{Value: "a"}, computed.CustomEnd{Value: "b"}, 0.75)

	assert.Equal(t, "a", early)
	assert.False(t, moves)
	assert.Equal(t, "b", late)
}

func TestRedefiningHandsTheLanguageWhatItGaveBefore(t *testing.T) {
	t.Parallel()
	tr := NewTransitions()
	var before []any
	give := func(next any) func(any) (any, error) {
		return func(defined any) (any, error) {
			before = append(before, defined)

			return next, nil
		}
	}

	require.NoError(t, tr.Redefine(give("first")))
	require.NoError(t, tr.Redefine(give("second")))

	assert.Equal(t, []any{nil, "first"}, before)
}

func TestARefusedDefinitionChangesNothing(t *testing.T) {
	t.Parallel()
	tr := NewTransitions()
	tr.Compute(page(), nil)
	refused := errors.New("refused")
	wholes := len(tr.WholeRestyles())

	err := tr.Redefine(func(any) (any, error) { return "lost", refused })

	require.ErrorIs(t, err, refused)
	assert.Nil(t, tr.defined)
	assert.Len(t, tr.WholeRestyles(), wholes, "no whole restyle asked for")
}
