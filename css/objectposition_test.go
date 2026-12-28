package css //nolint:testpackage // reads computed values off dom with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

		got, _ := inspect(tr.Element(d)).ComputedValue("object-position")

		assert.Equal(t, c.want, got, c.value)
	}
}

func TestObjectPositionReadsAsItMoves(t *testing.T) {
	tr, _, d, _ := animationPage(t, `@keyframes k { from { object-position: 0% 0% } to { object-position: right 40% } }
div { animation: k 2s linear -1s paused }`)

	got, _ := inspect(tr.Element(d)).ComputedValue("object-position")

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

		got, _ := inspect(tr.Element(d)).ComputedValue(c.name)

		assert.Equal(t, c.want, got, c.name+" "+c.under)
	}
}

// As Chrome 158 writes each.
func TestAnObjectPositionIsWrittenAcrossThenDown(t *testing.T) {
	for written, want := range map[string]string{
		"10%":                  "10% center",
		"left":                 "left center",
		"top":                  "center top",
		"center":               "center center",
		"center left":          "left center",
		"top center":           "center top",
		"bottom right":         "right bottom",
		"10% bottom":           "10% bottom",
		"center 10%":           "center 10%",
		"left 1px top 2px":     "left 1px top 2px",
		"bottom 10% right 20%": "right 20% bottom 10%",
		"inherit":              "inherit",
	} {
		declarations, warnings := ParseInline("object-position: "+written, Browser())
		require.Empty(t, warnings, written)

		assert.Equal(t, want, SpecifiedOf(declarations[0]), written)
	}
}

// Chrome 158 refuses each, but takes three values in a background.
func TestAPositionGoesAcrossThenDownInOneTwoOrFourValues(t *testing.T) {
	for _, refused := range []string{
		"object-position: bottom 10%",
		"object-position: 10% left",
		"object-position: top 10%",
		"object-position: center left 1px",
		"object-position: right 3% center",
		"object-position: left 4px top",
		"object-position: bottom right 8%",
		"background-position: bottom 10%",
		"background-position: 10% left",
		"perspective-origin: right 3% center",
		"offset-position: right 3% center",
		"offset-anchor: bottom 10%",
		"background-image: radial-gradient(at right 3% center, red, blue)",
	} {
		_, warnings := ParseInline(refused, Browser())
		assert.Len(t, warnings, 1, refused)
	}

	_, warnings := ParseInline("background-position: right 3% center", Browser())
	assert.Empty(t, warnings)
}
