package css //nolint:testpackage // reads computed values off dom with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestOpacityComputesToAClampedNumber(t *testing.T) {
	for _, c := range []struct{ value, want string }{
		{"0.5", "0.5"},
		{"50%", "0.5"},
		{"300%", "1"},
		{"-2", "0"},
		{"calc(25% * 2)", "0.5"},
		{"min(-40%, 50%)", "0"},
		{"2.5e1%", "0.25"},
	} {
		tr, _, d, _ := animationPage(t, "div { opacity: "+c.value+" }")

		got, _ := Inspect(tr.Element(d)).ComputedValue(computed.PropOpacity)

		assert.Equal(t, c.want, got, c.value)
	}
}

func TestOpacityReadsAsItMoves(t *testing.T) {
	tr, _, d, _ := animationPage(t, `@keyframes k { from { opacity: 0 } to { opacity: 1 } }
div { animation: k 2s linear -0.6s paused }`)

	got, _ := Inspect(tr.Element(d)).ComputedValue(computed.PropOpacity)

	assert.Equal(t, "0.3", got)
}
