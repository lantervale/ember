//go:build darwin

package desktop //nolint:testpackage // presses a chord as the Edit menu does

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/internal/inputfeed"
	"github.com/lantervale/ember/platform/menu"
)

// An Edit item presses its chord as typed: Command held while C goes
// down this frame, both up the next.
func TestAnEditItemPressesItsChordAsTyped(t *testing.T) {
	var in input.State
	feed := inputfeed.Of(&in)

	press(&in, menu.Chord{Key: input.KeyC, Mods: menu.Primary})
	feed.BeginFrame()
	assert.True(t, in.Down(input.KeySuper), "Command held")
	assert.True(t, in.Pressed(input.KeyC), "C pressed")

	feed.BeginFrame()
	assert.False(t, in.Down(input.KeyC), "C let go")
	assert.False(t, in.Down(input.KeySuper), "Command let go")
}
