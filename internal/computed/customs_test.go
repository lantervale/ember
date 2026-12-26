package computed_test

import (
	"maps"
	"runtime"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
)

func TestTheZeroCustomsHoldNothing(t *testing.T) {
	t.Parallel()
	var none computed.Customs

	_, has := none.Get("--x")

	assert.False(t, has)
	assert.Zero(t, none.Len())
	assert.Nil(t, none.Identity())
	assert.Empty(t, slices.Collect(none.Names()))
	assert.True(t, none.Equal(computed.Customs{}))
	assert.True(t, none.Equal(computed.NewCustoms(map[string]any{}, nil)), "none, nil or not")
}

func TestACustomIsReadWithItsTaint(t *testing.T) {
	t.Parallel()
	c := computed.NewCustoms(map[string]any{"--a": "1", "--b": "2"}, map[string]bool{"--b": true})

	a, hasA := c.Get("--a")
	b, hasB := c.Get("--b")
	_, hasC := c.Get("--c")

	assert.True(t, hasA)
	assert.Equal(t, computed.Custom{Value: "1"}, a)
	assert.True(t, hasB)
	assert.Equal(t, computed.Custom{Value: "2", Tainted: true}, b)
	assert.False(t, hasC)
	assert.Equal(t, 2, c.Len())
	assert.ElementsMatch(t, []string{"--a", "--b"}, slices.Collect(c.Names()))
	assert.Equal(t,
		map[string]computed.Custom{"--a": {Value: "1"}, "--b": {Value: "2", Tainted: true}},
		maps.Collect(c.All()))
}

func TestEditingLeavesTheCustomsAsTheyWere(t *testing.T) {
	t.Parallel()
	c := computed.NewCustoms(map[string]any{"--a": "1", "--b": "2"}, map[string]bool{"--b": true})

	e := c.Edit(1)
	e.Set("--c", computed.Custom{Value: "3", Tainted: true})
	e.Set("--b", computed.Custom{Value: "20"})
	e.Unset("--a")
	changed := e.Customs()

	assert.Equal(t,
		map[string]computed.Custom{"--a": {Value: "1"}, "--b": {Value: "2", Tainted: true}},
		maps.Collect(c.All()))
	assert.Equal(t,
		map[string]computed.Custom{"--b": {Value: "20"}, "--c": {Value: "3", Tainted: true}},
		maps.Collect(changed.All()))
	assert.NotSame(t, c.Identity(), changed.Identity())
	assert.False(t, c.Equal(changed))
}

func TestWithAndWithoutAreCopies(t *testing.T) {
	t.Parallel()
	var none computed.Customs

	one := none.With("--a", computed.Custom{Value: "1", Tainted: true})
	back := one.Without("--a")

	a, has := one.Get("--a")
	require.True(t, has)
	assert.Equal(t, computed.Custom{Value: "1", Tainted: true}, a)
	assert.Zero(t, back.Len())
	assert.True(t, back.Equal(none), "no name and no taint, as none has")
	assert.False(t, one.Equal(none))
}

func TestTheIdentityTellsSharedCustomsFromEqualOnes(t *testing.T) {
	t.Parallel()
	a := computed.NewCustoms(map[string]any{"--a": "1"}, nil)
	shared := a
	same := computed.NewCustoms(map[string]any{"--a": "1"}, nil)
	tainted := computed.NewCustoms(map[string]any{"--a": "1"}, map[string]bool{"--a": true})
	other := computed.NewCustoms(map[string]any{"--a": "2"}, nil)

	assert.Same(t, a.Identity(), shared.Identity())
	assert.NotSame(t, a.Identity(), same.Identity())
	assert.True(t, a.Equal(shared))
	assert.True(t, a.Equal(same))
	assert.False(t, a.Equal(tainted))
	assert.False(t, a.Equal(other))
	assert.False(t, a.Equal(computed.Customs{}))
}

func TestAnIdentityIsNotGivenAgainOnceItsCustomsAreGone(t *testing.T) {
	t.Parallel()
	const made, collectEvery = 2_000, 100

	seen := map[*computed.Identity]bool{}
	for i := range made {
		c := computed.NewCustoms(map[string]any{"--a": i}, nil)
		identity := c.Identity()

		require.False(t, seen[identity], "customs %d has the identity of one before it", i)
		seen[identity] = true

		if i%collectEvery == 0 {
			runtime.GC()
		}
	}
}
