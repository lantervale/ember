package desktop

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/platform"
)

func TestAHiddenRunIsOnTheSameScreenOnEveryComputer(t *testing.T) {
	win := platform.NewWindow()
	n := &native{window: win, driver: &driver{hidden: true}}

	n.syncScreen()

	assert.Equal(t, hiddenScreen, win.ScreenSize())
}
