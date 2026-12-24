package css //nolint:testpackage // reads computed values off dom with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestContentVisibilityComputesToItsKeyword(t *testing.T) {
	for _, c := range []struct {
		value string
		want  computed.ContentVisibility
	}{
		{"visible", computed.ContentVisible},
		{"auto", computed.ContentAuto},
		{"Hidden", computed.ContentHidden},
	} {
		tr, _, d, _ := animationPage(t, "div { content-visibility: "+c.value+" }")

		got, _ := Inspect(tr.Element(d)).ComputedValue(propContentVisibility)

		assert.Equal(t, c.want, styleOf(d).ContentVisibility, c.value)
		assert.Equal(t, c.value == "Hidden", got == "hidden", c.value)
	}
	assert.Error(t, validate(propContentVisibility, componentsOf("none")))
}

func TestContentVisibilityShowsTheValueThatIsNotHiddenBetweenTheEnds(t *testing.T) {
	hidden, visible, auto := computed.ContentHidden, computed.ContentVisible, computed.ContentAuto
	for _, c := range []struct {
		from, to computed.ContentVisibility
		at       float32
		want     computed.ContentVisibility
		moves    bool
	}{
		{visible, hidden, 0.9, visible, true},
		{visible, hidden, 1, hidden, true},
		{hidden, visible, 0, hidden, true},
		{hidden, visible, 0.1, visible, true},
		{hidden, auto, 0.5, auto, true},
		{auto, visible, 0.3, auto, false},
	} {
		got, moves := lerpContentVisibility(c.from, c.to, c.at)

		assert.Equal(t, c.moves, moves, "%v to %v at %v", c.from, c.to, c.at)
		if moves {
			assert.Equal(t, c.want, got, "%v to %v at %v", c.from, c.to, c.at)
		}
	}
}
