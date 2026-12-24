package cascade //nolint:testpackage // names the engine's interpolation

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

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
