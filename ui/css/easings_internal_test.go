package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/rules"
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
		"steps(4, jump-start)":              "steps(4, start)",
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
	} {
		assert.Equal(t, computed.Easing{}, easingOf(text), text)
	}
}

func TestAKeyframesEasingAndCompositionComeFromTheirValues(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		easing    computed.Easing
		composite computed.Composite
	}{
		"animation-timing-function: steps(2)":         {easing: computed.Easing{Kind: computed.Stepped, Steps: 2}},
		"animation-timing-function: linear, ease-in":  {},
		"animation-timing-function: var(--e, linear)": {},
		"animation-timing-function: inherit":          {},
		"animation-composition: add":                  {composite: computed.ComposeAdd},
		"animation-composition: accumulate, replace":  {composite: computed.ComposeAccumulate},
		"animation-composition: var(--c, add)":        {},
		"animation-composition: inherit":              {},
	}

	for source, want := range tests {
		t.Run(source, func(t *testing.T) {
			t.Parallel()
			declarations, warnings := ParseInline(source)
			require.Empty(t, warnings)

			assert.Equal(t, want.easing, keyframeEasing(&declarations[0]))
			assert.Equal(t, want.composite, keyframeComposite(&declarations[0]))
		})
	}
}

// TestAKeyframeWrittenInGoGivesItsEasing has no text to read the easing from.
func TestAKeyframeWrittenInGoGivesItsEasing(t *testing.T) {
	t.Parallel()
	linear := computed.Easing{Kind: computed.Linear}
	declaration := rules.NewDeclaration(rules.Parts{
		Name:      propAnimationTiming,
		Specified: []computed.Easing{linear},
		Read:      true,
	})

	assert.Equal(t, linear, keyframeEasing(&declaration))
}
