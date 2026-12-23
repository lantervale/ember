package css

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
)

// readAtParse is what a declaration reads at parse, with nothing of an element.
func readAtParse(t *testing.T, declaration string) any {
	t.Helper()
	declarations, warns := ParseInline(declaration)
	require.Empty(t, warns, declaration)
	require.Len(t, declarations, 1, declaration)

	specified, read := declarations[0].Specified()
	require.True(t, read, declaration)

	return specified
}

func TestTheTransitionAndAnimationLonghandsAreReadAtParse(t *testing.T) {
	t.Parallel()
	infinite := float32(math.Inf(1))
	for declaration, want := range map[string]any{
		"transition-property: opacity, WIDTH, --Own":    []string{"opacity", "width", "--Own"},
		"transition-duration: 1s, 200ms, calc(-1s)":     []float32{1, 0.2, -1},
		"transition-delay: -2s":                         []float32{-2},
		"transition-timing-function: ease-in, steps(3)": []string{"ease-in", "steps(3)"},
		"transition-behavior: normal, allow-discrete":   []bool{false, true},
		"animation-duration: calc(1s + 500ms)":          []float32{1.5},
		"animation-delay: 1s":                           []float32{1},
		"animation-timing-function: linear":             []string{"linear"},
		"animation-iteration-count: 2.5, infinite":      []float32{2.5, infinite},
		"animation-direction: reverse, alternate-reverse": []computed.AnimationDirection{
			computed.AnimateReverse,
			computed.AnimateAlternateReverse,
		},
		"animation-fill-mode: both, none":       []computed.AnimationFill{computed.FillBoth, computed.FillNone},
		"animation-play-state: paused, running": []bool{true, false},
		"animation-composition: add, accumulate, replace": []computed.Composite{
			computed.ComposeAdd,
			computed.ComposeAccumulate,
			computed.ComposeReplace,
		},
		`animation-name: spin, none, "none", "two words"`: []specifiedAnimationName{
			{name: "spin"},
			{none: true},
			{name: "none"},
			{name: "two words"},
		},
	} {
		assert.Equal(t, want, readAtParse(t, declaration), declaration)
	}
}

func TestATimeOnlyTheElementKnowsIsNotReadAtParse(t *testing.T) {
	t.Parallel()
	for _, declaration := range []string{
		"animation-duration: calc(sibling-index() * 1s)",
		"transition-delay: var(--delay)",
		"animation-name: inherit",
	} {
		declarations, warns := ParseInline(declaration)
		require.Empty(t, warns, declaration)

		_, read := declarations[0].Specified()

		assert.False(t, read, declaration)
	}
}

func TestShorterListsRepeatToReachTheNamesAndUnsetOnesAreInitial(t *testing.T) {
	t.Parallel()
	animations := animationList(&specifiedAnimations{
		names:      []specifiedAnimationName{{name: "a"}, {none: true}, {name: "b"}, {name: "c"}},
		durations:  []float32{1, 2, -3},
		composites: []computed.Composite{computed.ComposeAdd, computed.ComposeReplace},
	})

	assert.Equal(t, []computed.Animation{
		{Name: "a", Duration: 1, Easing: "ease", Iterations: 1, Composite: computed.ComposeAdd},
		{Name: "b", Duration: 0, Easing: "ease", Iterations: 1, Composite: computed.ComposeAdd},
		{Name: "c", Duration: 1, Easing: "ease", Iterations: 1},
	}, animations)

	transitions := transitionList(&specifiedTransitions{
		properties: []string{"opacity", "width"},
		discrete:   []bool{true},
	})

	assert.Equal(t, []computed.Transition{
		{Property: "opacity", Easing: "ease", Discrete: true},
		{Property: "width", Easing: "ease", Discrete: true},
	}, transitions)
}

func TestNoPropertyAloneIsNoTransition(t *testing.T) {
	t.Parallel()

	assert.Nil(t, transitionList(&specifiedTransitions{properties: []string{"none"}, durations: []float32{1}}))
	assert.Equal(t,
		[]computed.Transition{{Property: "all", Easing: "ease"}},
		transitionList(&specifiedTransitions{}),
		"an element that sets none has the initial one",
	)
}

func TestAPlacedListIsTheListSetFromItsTokens(t *testing.T) {
	t.Parallel()
	for _, declaration := range []string{"animation-duration: 1s, 2s", "animation-duration: 0s"} {
		declarations, _ := ParseInline(declaration)
		longhand := props[declarations[0].Name()]
		set, placed := &ctx{c: computed.Blank()}, &ctx{c: computed.Blank()}

		longhand.set(set, items(sourceOf(&declarations[0]).value))
		longhand.place(placed, readAtParse(t, declaration))

		assert.Equal(t, set.anims, placed.anims, declaration)
		assert.NotEmpty(t, placed.anims.durations, declaration)
	}

	assert.Panics(t, func() { props[propAnimationDuration].place(&ctx{}, "1s") }, "a value of another type")
}
