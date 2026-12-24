package css //nolint:testpackage // reads Shown and Style off dom with the package's test helpers

import "testing"

func TestAScriptAnimationShowsWhereItIsSeekedTo(t *testing.T) {
	tr, root, d, sheets := animationPage(t, `div { opacity: 0.8 }`)
	frames := []ScriptKeyframe{
		{Offset: 0, Declarations: "opacity: 0"},
		{Offset: 1, Declarations: "opacity: 1"},
	}
	timing := ScriptTiming{Duration: 100, Iterations: 1, Fill: "forwards", Easing: "linear"}

	fade := tr.Animate(d, TypedKeyframes(frames), TypedTiming(timing))
	tr.Compute(root, sheets)
	opacityAt(t, "no effect before a seek", d, 0.8)

	fade.Seek(50, true)
	tr.Compute(root, sheets)
	opacityAt(t, "halfway", d, 0.5)

	fade.Seek(150, true)
	tr.Compute(root, sheets)
	opacityAt(t, "filled forwards", d, 1)

	fade.Seek(50, false)
	tr.Compute(root, sheets)
	opacityAt(t, "no effect when off", d, 0.8)

	if tr.Step(10) {
		t.Error("a script's animation is not stepped")
	}

	fade.Seek(50, true)
	fade.Remove()
	tr.Compute(root, sheets)
	opacityAt(t, "removed", d, 0.8)
}

func TestAScriptAnimationEasesItsProgressFromTheElementsOwnValue(t *testing.T) {
	tr, root, d, sheets := animationPage(t, `div { opacity: 0.2 }`)
	frames := []ScriptKeyframe{{Offset: 1, Declarations: "opacity: 1"}}
	timing := ScriptTiming{Duration: 100, Iterations: 1, Fill: "forwards", Easing: "cubic-bezier(0, 0.8, 1, 0.8)"}

	rise := tr.Animate(d, TypedKeyframes(frames), TypedTiming(timing))
	rise.Seek(50, true)
	tr.Compute(root, sheets)

	opacityAt(t, "from the element's own value, 72.5% of the way by the easing", d, 0.78)
}

func TestScriptAnimationsComposeOverWhatIsUnder(t *testing.T) {
	tr, root, d, sheets := animationPage(t, `div { opacity: 0.2 }`)
	timing := ScriptTiming{Duration: 100, Iterations: 1, Fill: "forwards", Easing: "linear"}
	first := []ScriptKeyframe{
		{Offset: 0, Declarations: "opacity: 0.4"},
		{Offset: 1, Declarations: "opacity: 0.4"},
	}
	added := []ScriptKeyframe{
		{Offset: 0, Composite: "add", Declarations: "opacity: 0.1"},
		{Offset: 1, Composite: "add", Declarations: "opacity: 0.1"},
	}

	tr.Animate(d, TypedKeyframes(first), TypedTiming(timing)).Seek(50, true)
	tr.Animate(d, TypedKeyframes(added), TypedTiming(timing)).Seek(50, true)
	tr.Compute(root, sheets)

	opacityAt(t, "the second added to the first", d, 0.5)
}
