package css //nolint:testpackage // reads computed values off dom with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestObjectPositionComputesToOffsetsFromTheStart(t *testing.T) {
	for _, c := range []struct{ value, want string }{
		{"10% center", "10% 50%"},
		{"right 30% top 60px", "70% 60px"},
		{"-20% -30px", "-20% -30px"},
		{"left", "0% 50%"},
		{"center", "50% 50%"},
		{"right 20px bottom 10px", "calc(100% - 20px) calc(100% - 10px)"},
	} {
		tr, _, d, _ := animationPage(t, "div { object-position: "+c.value+" }")

		got, _ := tr.ComputedValue(d, "object-position")

		assert.Equal(t, c.want, got, c.value)
	}
}

func TestObjectPositionReadsAsItMoves(t *testing.T) {
	tr, _, d, _ := animationPage(t, `@keyframes k { from { object-position: 0% 0% } to { object-position: right 40% } }
div { animation: k 2s linear -1s paused }`)

	got, _ := tr.ComputedValue(d, "object-position")

	assert.Equal(t, "50% 20%", got)
}
