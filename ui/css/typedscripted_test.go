package css //nolint:testpackage // reads Shown and Style off dom with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/style"
)

func TestAScriptsTextIsReadIntoTypedKeyframesAndTiming(t *testing.T) {
	t.Parallel()
	frames := TypedKeyframes([]ScriptKeyframe{
		{Offset: 0, Declarations: "opacity: 0.1; width: 10px", Easing: "linear", Composite: "add"},
		{Offset: 1, Declarations: "opacity: 1"},
	})
	timing := TypedTiming(ScriptTiming{Duration: 2, Delay: 0.5, Iterations: 3, Direction: "alternate-reverse",
		Fill: "both", Easing: "cubic-bezier(0, 0.8, 1, 0.8)", Composite: "accumulate"})

	assert.Len(t, frames, 2)
	assert.InDelta(t, 0, frames[0].Offset, 0)
	assert.Len(t, frames[0].Declarations, 2, "the declarations read")
	assert.Equal(t, "opacity", frames[0].Declarations[0].Name())
	easing, eased := frames[0].Easing()
	assert.True(t, eased)
	assert.Equal(t, style.Easing{Kind: style.Linear}, easing)
	composite, composed := frames[0].Composite()
	assert.True(t, composed)
	assert.Equal(t, style.ComposeAdd, composite)
	_, eased = frames[1].Easing()
	assert.False(t, eased, "no text, the animation's own")
	_, composed = frames[1].Composite()
	assert.False(t, composed)

	assert.Equal(t, style.Timing{Duration: 2, Delay: 0.5, Iterations: 3, Direction: style.AnimateAlternateReverse,
		Fill: style.FillBoth, Easing: style.Bezier(0, 0.8, 1, 0.8), Composite: style.ComposeAccumulate}, timing)
}

func TestATypedScriptAnimationRunsAsTheTextOneDoes(t *testing.T) {
	tr, root, d, sheets := animationPage(t, `div { opacity: 0.2 }`)
	linear := style.Easing{Kind: style.Linear}
	timing := style.Timing{Duration: 100, Iterations: 1, Fill: style.FillForwards, Easing: linear}
	first := []style.Keyframe{style.Frame(0, style.Opacity(0.4)), style.Frame(1, style.Opacity(0.4))}
	added := []style.Keyframe{
		style.Frame(0, style.Opacity(0.1)).Composed(style.ComposeAdd),
		style.Frame(1, style.Opacity(0.1)).Composed(style.ComposeAdd).Eased(style.Steps(2, style.JumpEnd)),
	}

	tr.Animate(d, first, timing).Seek(50, true)
	tr.Animate(d, added, timing).Seek(50, true)
	tr.Compute(root, sheets)

	opacityAt(t, "the second added to the first", d, 0.5)
}
