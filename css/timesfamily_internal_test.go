package css

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/values"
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
		"transition-property: opacity, WIDTH, --Own": []string{"opacity", "width", "--Own"},
		"transition-duration: 1s, 200ms, calc(-1s)":  []float32{1, 0.2, -1},
		"transition-delay: -2s":                      []float32{-2},
		"transition-timing-function: ease-in, steps(3)": []computed.Easing{
			{Kind: computed.EaseIn},
			{Kind: computed.Stepped, Steps: 3},
		},
		"transition-behavior: normal, allow-discrete": []bool{false, true},
		"animation-duration: calc(1s + 500ms)":        []float32{1.5},
		"animation-delay: 1s":                         []float32{1},
		"animation-timing-function: linear":           []computed.Easing{{Kind: computed.Linear}},
		"animation-iteration-count: 2.5, infinite":    []float32{2.5, infinite},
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
		`animation-name: spin, none, "none", "two words"`: []values.AnimationName{
			{Name: "spin"},
			{None: true},
			{Name: "none"},
			{Name: "two words"},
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
	animated := resolvedOn(t, cascade.Element{}, `
		animation-name: a, none, b, c;
		animation-duration: 1s, 2s, calc(-3s);
		animation-composition: add, replace;
	`)

	assert.Equal(t, []computed.Animation{
		{Name: "a", Duration: 1, Iterations: 1, Composite: computed.ComposeAdd},
		{Name: "b", Duration: 0, Iterations: 1, Composite: computed.ComposeAdd},
		{Name: "c", Duration: 1, Iterations: 1},
	}, animated.Animations)
	assert.Equal(t, []computed.Animation{
		{Name: "a", Iterations: 1},
		{Name: "b", Iterations: 1},
		{Name: "c", Iterations: 1},
	}, inheriting(t, animated, "animation-name").Animations, "inherit on the names alone: the names, the rest initial")

	moved := resolvedOn(t, cascade.Element{}, "transition-property: opacity, width; transition-behavior: allow-discrete")

	assert.Equal(t, []computed.Transition{
		{Property: "opacity", Discrete: true},
		{Property: "width", Discrete: true},
	}, moved.Transitions)
}

func TestEveryLonghandOfATimeReachesTheStyle(t *testing.T) {
	t.Parallel()
	style := resolvedOn(t, cascade.Element{}, `
		animation-name: spin;
		animation-duration: 1s;
		animation-delay: 200ms;
		animation-timing-function: steps(3);
		animation-iteration-count: 2.5;
		animation-direction: reverse;
		animation-fill-mode: both;
		animation-play-state: paused;
		animation-composition: accumulate;
		transition-property: opacity;
		transition-duration: 2s;
		transition-delay: -1s;
		transition-timing-function: ease-in;
		transition-behavior: allow-discrete;
	`)

	assert.Equal(t, []computed.Animation{{
		Name:       "spin",
		Duration:   1,
		Delay:      0.2,
		Easing:     computed.Easing{Kind: computed.Stepped, Steps: 3},
		Iterations: 2.5,
		Direction:  computed.AnimateReverse,
		Fill:       computed.FillBoth,
		Paused:     true,
		Composite:  computed.ComposeAccumulate,
	}}, style.Animations)
	assert.Equal(t, []computed.Transition{{
		Property: "opacity",
		Duration: 2,
		Delay:    -1,
		Easing:   computed.Easing{Kind: computed.EaseIn},
		Discrete: true,
	}}, style.Transitions)
}

func TestAListThroughAVariableIsSettledOnTheElement(t *testing.T) {
	t.Parallel()
	style := resolvedOn(t, cascade.Element{}, `
		--times: 1s, 200ms;
		transition-property: opacity, width;
		transition-duration: var(--times);
	`)

	assert.Equal(t, []computed.Transition{
		{Property: "opacity", Duration: 1},
		{Property: "width", Duration: 0.2},
	}, style.Transitions)
}

func TestNoPropertyAloneIsNoTransition(t *testing.T) {
	t.Parallel()
	none := resolvedOn(t, cascade.Element{}, "transition-property: none; transition-duration: 1s")
	assert.Nil(t, none.Transitions)

	timed := resolvedOn(t, cascade.Element{}, "transition-duration: 1s")
	assert.Equal(t,
		[]computed.Transition{{Property: "all", Duration: 1}},
		timed.Transitions,
		"an element that names none has the initial one",
	)
}

func TestAnEntryThatReadsAsNothingMakesTheListReadAsNothing(t *testing.T) {
	t.Parallel()
	times := entriesOf(readTime)

	_, read := times.read(items(componentsOf("1s, none")))
	assert.False(t, read)

	_, read = times.read(nil)
	assert.False(t, read, "no entry at all")
}
