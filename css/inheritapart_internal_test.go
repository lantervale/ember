package css //nolint:testpackage // reads Style off dom with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
)

// A child given inherit on one transition or animation longhand takes its parent's value
// of that longhand alone; the rest of its list is its own, or initial.
func TestATransitionOrAnimationLonghandInheritsOnItsOwn(t *testing.T) {
	t.Parallel()
	ease := computed.Easing{}
	tests := map[string]struct {
		transitions []computed.Transition
		animations  []computed.Animation
	}{
		"transition: inherit":          {transitions: []computed.Transition{{Property: "width", Duration: 2, Easing: ease}}},
		"transition-property: inherit": {transitions: []computed.Transition{{Property: "width", Easing: ease}}},
		"transition-duration: inherit": {transitions: []computed.Transition{{Property: "all", Duration: 2, Easing: ease}}},
		"transition-property: width, height; transition-duration: inherit": {transitions: []computed.Transition{
			{Property: "width", Duration: 2, Easing: ease},
			{Property: "height", Duration: 4, Easing: ease},
		}},
		"animation-duration: inherit": {animations: nil},
		"animation-name: inherit":     {animations: []computed.Animation{{Name: "spin", Easing: ease, Iterations: 1}}},
		"animation: inherit": {animations: []computed.Animation{
			{Name: "spin", Duration: 3, Easing: ease, Iterations: 1},
		}},
	}

	for declared, want := range tests {
		t.Run(declared, func(t *testing.T) {
			t.Parallel()
			child := el(dom.Div, "c")
			root := page(with(el(dom.Div, "p"), child))
			sheets := []*Sheet{sheet(t, `
				@keyframes spin { to { opacity: 0 } }
				#p { transition: width 2s; transition-duration: 2s, 4s; animation: spin 3s }
				#c { `+declared+` }`)}

			warns := Compute(root, sheets)

			require.Empty(t, warns)
			if want.transitions == nil {
				want.transitions = []computed.Transition{{Property: "all", Easing: ease}}
			}
			assert.Equal(t, want.transitions, styleOf(child).Transitions, "transitions")
			assert.Equal(t, want.animations, styleOf(child).Animations, "animations")
		})
	}
}

// A child inheriting one longhand follows a change of its parent's list, where the
// parent's joined transitions read the same.
func TestAChildInheritingALonghandFollowsItsParentsList(t *testing.T) {
	t.Parallel()
	child := el(dom.Div, "c")
	parent := with(el(dom.Div, "p"), child)
	root := page(parent)
	sheets := []*Sheet{sheet(t, `
		#p { transition-property: width; transition-duration: 1s }
		#p.slow { transition-property: width; transition-duration: 1s, 2s }
		#c { transition-property: width, height; transition-duration: inherit }`)}
	tr := NewTransitions()
	tr.Compute(root, sheets)
	require.Equal(t, float32(1), styleOf(child).Transitions[1].Duration, "height's duration before")

	parent.AddClass("slow")
	tr.Compute(root, sheets)

	assert.Equal(t, float32(2), styleOf(child).Transitions[1].Duration, "height's duration after")
}
