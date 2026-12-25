package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
)

// withoutLanguage has the test run as a program without CSS does: it swaps the plugs
// of the custom properties, so it runs alone.
func withoutLanguage(t *testing.T) {
	t.Helper()
	worker, registry := CustomsWorkerPlug, RegistrarPlug
	CustomsWorkerPlug, RegistrarPlug = noCustomsWorker{}, noRegistrar{}
	t.Cleanup(func() { CustomsWorkerPlug, RegistrarPlug = worker, registry })
}

func compute(t *testing.T, root *dom.Node, given ...rules.Rule) {
	t.Helper()
	sheet, refused := SheetOf("variables", given...)
	require.Empty(t, refused)
	warns := NewTransitions().Compute(root, []*rules.Sheet{sheet})
	require.Empty(t, warns)
}

//nolint:paralleltest // swaps the plugs
func TestAVariableNeedsNoLanguage(t *testing.T) {
	withoutLanguage(t)
	gap := style.Custom("gap", style.Px(3))
	below := el(dom.Div, "below")
	set := with(el(dom.Div, "set"), below)
	apart := el(dom.Div, "apart")
	root := page(set, apart)

	compute(t, root,
		style.Rule(selector.ID("set"), style.FontSize(style.Px(10)), style.Set(gap, style.Em(2))),
		style.Rule(selector.ID("below"), style.FontSize(style.Px(30))),
		style.Rule(selector.Tag("div"), style.Width(style.Var(gap))),
	)

	assert.InDelta(t, 20, styleOf(below).Size.Width.Px, 0.01)
	assert.InDelta(t, 20, styleOf(set).Size.Width.Px, 0.01)
	assert.InDelta(t, 3, styleOf(apart).Size.Width.Px, 0.01)
}

//nolint:paralleltest // swaps the plugs
func TestAFontInAVariableOfItsOwnIsUnsetWithoutTheLanguage(t *testing.T) {
	withoutLanguage(t)
	size := style.Custom("size", style.Px(3))
	both := el(dom.Div, "both")

	compute(t, page(both),
		style.Rule(selector.ID("both"), style.Set(size, style.Em(2)), style.FontSize(style.Var(size))),
	)

	assert.InDelta(t, 16, styleOf(both).Font.Size, 0.01)
}

func TestElementsGivenTheSameValueShareTheirVariables(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(3))
	a, b := el(dom.Div, "a"), el(dom.Div, "b")
	small, large := el(dom.P, "small"), el(dom.P, "large")

	compute(t, page(a, b, small, large),
		style.Rule(selector.Tag("div"), style.Set(gap, style.Px(9))),
		style.Rule(selector.ID("b"), style.Opacity(0.5)),
		style.Rule(selector.Tag("p"), style.Set(gap, style.Em(1)), style.Width(style.Var(gap))),
		style.Rule(selector.ID("small"), style.FontSize(style.Px(10))),
		style.Rule(selector.ID("large"), style.FontSize(style.Px(30))),
	)

	assert.Equal(t, styleOf(a).Customs.Identity(), styleOf(b).Customs.Identity())
	assert.InDelta(t, 10, styleOf(small).Size.Width.Px, 0.01)
	assert.InDelta(t, 30, styleOf(large).Size.Width.Px, 0.01)
}
