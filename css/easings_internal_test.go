package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
)

func TestAnEasingWrittenFromItsValueReadsAsTheSame(t *testing.T) {
	t.Parallel()
	tests := map[string]string{
		"ease":                              "ease",
		"LINEAR":                            "linear",
		"ease-in":                           "ease-in",
		"ease-out":                          "ease-out",
		"ease-in-out":                       "ease-in-out",
		"step-start":                        "steps(1, start)",
		"step-end":                          "steps(1)",
		"cubic-bezier(0.1, -0.7, 1, 1e1)":   "cubic-bezier(0.1, -0.7, 1, 10)",
		"steps(4)":                          "steps(4)",
		"steps(4, end)":                     "steps(4)",
		"steps(4, jump-end)":                "steps(4)",
		"Steps(4, START)":                   "steps(4, start)",
		"steps(4, jump-start)":              "steps(4, jump-start)",
		"steps(4, jump-none)":               "steps(4, jump-none)",
		"steps(4, jump-both)":               "steps(4, jump-both)",
		"cubic-bezier(0.25, 0.1, 0.25, 1)":  "cubic-bezier(0.25, 0.1, 0.25, 1)",
		"cubic-bezier( 0 , 0 , 0.58 , 1.5)": "cubic-bezier(0, 0, 0.58, 1.5)",
	}

	for source, want := range tests {
		t.Run(source, func(t *testing.T) {
			t.Parallel()
			easing, ok := readEasing(componentsOf(source)[0])
			require.True(t, ok)

			text := valueDeclared([]computed.Easing{easing})
			again, ok := readEasing(componentsOf(text)[0])

			assert.Equal(t, want, text)
			assert.True(t, ok)
			assert.Equal(t, easing, again)
		})
	}
}

func TestATextThatIsNotOneEasingIsEase(t *testing.T) {
	t.Parallel()
	for _, text := range []string{
		"",
		"bounce",
		"linear, ease-in",
		"linear ease-in",
		"cubic-bezier(0, 0, 1)",
		"cubic-bezier(2, 0, 1, 1)",
		"cubic-bezier(,,,)",
		"steps()",
		"steps(0)",
		"steps(2, middle)",
		"steps(1, jump-none)",
		"steps(calc(0 / 0), jump-none)",
	} {
		assert.Equal(t, computed.Easing{}, easingOf(text), text)
	}
}

func TestAKeyframesEasingAndCompositionAreReadAtParse(t *testing.T) {
	t.Parallel()
	steps := computed.Easing{Kind: computed.Stepped, Steps: 2}
	linear := computed.Easing{Kind: computed.Linear}
	easeIn := computed.Easing{Kind: computed.EaseIn}

	for source, want := range map[string]any{
		"animation-timing-function: steps(2)":         []computed.Easing{steps},
		"animation-timing-function: linear, ease-in":  []computed.Easing{linear, easeIn},
		"animation-timing-function: var(--e, linear)": nil,
		"animation-timing-function: inherit":          nil,
		"animation-composition: add":                  []computed.Composite{computed.ComposeAdd},
		"animation-composition: accumulate, replace": []computed.Composite{
			computed.ComposeAccumulate,
			computed.ComposeReplace,
		},
		"animation-composition: var(--c, add)": nil,
		"animation-composition: inherit":       nil,
	} {
		declarations, warnings := ParseInline(source)
		require.Empty(t, warnings, source)

		specified, read := declarations[0].Specified()

		assert.Equal(t, want, specified, source)
		assert.Equal(t, want != nil, read, source)
	}
}

func TestATransitionsBehavioursReadBackAsWritten(t *testing.T) {
	t.Parallel()
	text := "allow-discrete, normal"
	behaviours, read := languageProps[computed.PropTransitionBehavior].read(items(componentsOf(text)))
	require.True(t, read)

	assert.Equal(t, text, specifiedInGo(computed.PropTransitionBehavior, behaviours))
}
