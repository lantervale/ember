package css //nolint:testpackage // reads computed values off dom with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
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

		got, _ := Inspect(tr.Element(d)).ComputedValue("object-position")

		assert.Equal(t, c.want, got, c.value)
	}
}

func TestObjectPositionReadsAsItMoves(t *testing.T) {
	tr, _, d, _ := animationPage(t, `@keyframes k { from { object-position: 0% 0% } to { object-position: right 40% } }
div { animation: k 2s linear -1s paused }`)

	got, _ := Inspect(tr.Element(d)).ComputedValue("object-position")

	assert.Equal(t, "50% 20%", got)
}

func TestPositionsAddUp(t *testing.T) {
	for _, c := range []struct{ name, under, from, to, want string }{
		{"object-position", "40px 60px", "60px 40px", "160px 140px", "150px 150px"},
		{"object-position", "top 20% left 40%", "left 60% top 80%", "right 80% bottom 40%", "80% 90%"},
		{computed.PropBackgroundPositionX, "10px", "10px", "30px", "30px"},
	} {
		tr, _, d, _ := animationPage(t, "@keyframes k { from { "+c.name+": "+c.from+" } to { "+c.name+": "+c.to+
			" } }\ndiv { "+c.name+": "+c.under+"; animation: k 2s linear -1s paused; animation-composition: add }")

		got, _ := Inspect(tr.Element(d)).ComputedValue(c.name)

		assert.Equal(t, c.want, got, c.name+" "+c.under)
	}
}
