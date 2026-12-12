package platform_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/platform/menu"
)

// A window's menus are its option's, and SetMenus puts others in their
// place; a window has none unless given.
func TestAWindowHoldsTheMenusItIsGiven(t *testing.T) {
	file := menu.New("",
		menu.Submenu("File",
			menu.NewItem("Open…"),
		),
	)
	view := menu.New("",
		menu.Submenu("View"),
	)

	plain := platform.NewWindow()
	withMenus := platform.NewWindow(platform.Menus(file))

	assert.Nil(t, plain.Menus())
	assert.Same(t, file, withMenus.Menus())

	withMenus.SetMenus(view)
	assert.Same(t, view, withMenus.Menus())
}
