package style_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/style"
)

func TestAVariableIsNamedAsAWordOfASheet(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"", "--gap", "-", "1gap", "my gap", "gap;", "gäp:"} {
		assert.Panics(t, func() { style.Custom(name, style.Px(1)) }, "%q", name)
	}
	for _, name := range []string{"gap", "accent-color", "gap2", "_gap", "Écart"} {
		assert.NotPanics(t, func() { style.Custom(name, style.Px(1)) }, "%q", name)
	}
}

// @property refuses an initial value an element would have to measure.
func TestAVariablesFirstValueWaitsForNoElement(t *testing.T) {
	t.Parallel()

	assert.Panics(t, func() { style.Custom("gap", style.Em(2)) })
	assert.Panics(t, func() { style.Custom("gap", style.Rem(2)) })
	assert.NotPanics(t, func() { style.Custom("gap", style.Percent(50)) })
	assert.NotPanics(t, func() { style.Custom("gap", style.Auto) })
	assert.NotPanics(t, func() { style.Custom("tone", style.CurrentColor) })
}

func TestAVariableGivesTheSameLateValueEachTime(t *testing.T) {
	t.Parallel()
	gap := style.Custom("gap", style.Px(1))

	assert.Same(t, style.Var(gap), style.Var(gap))
}
