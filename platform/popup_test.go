package platform_test

import (
	"image"
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/platform/menu"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// popper is a backend that pops up menus, or refuses to when can is false;
// it keeps the last one asked, for the test to close as the user would.
type popper struct {
	platform.Backend
	can   bool
	shown *platform.PopUp
}

func (p *popper) PopUpMenu(m *platform.PopUp) bool {
	if !p.can {
		return false
	}
	p.shown = m

	return true
}

func TestAWindowPopsUpAMenuThroughItsBackend(t *testing.T) {
	win := platform.NewWindow(platform.FramesOnDemand())
	backend := &popper{can: true}
	win.Attach(backend)
	copyItem := menu.NewItem("Copy")
	items := []*menu.Item{copyItem, menu.Separator(), menu.NewItem("Paste")}

	shown := win.PopUpMenu(items, geom.V2(40, 60))

	assert.True(t, shown)
	require.NotNil(t, backend.shown, "the backend shows it")
	assert.Same(t, win, backend.shown.Window())
	assert.Equal(t, items, backend.shown.Items())
	assert.Equal(t, geom.V2(40, 60), backend.shown.At())
	now, _ := win.TakeFrameRequest()
	assert.True(t, now, "it asks for the frame that shows it")
	assert.Empty(t, win.TakeClosedPopUps(), "open until the user closes it")

	backend.shown.Close(copyItem)
	backend.shown.Close(nil)

	closed := win.TakeClosedPopUps()
	require.Len(t, closed, 1)
	assert.Same(t, copyItem, closed[0].Chosen(), "only the first close counts")
	assert.Empty(t, win.TakeClosedPopUps(), "a close is taken once")
}

func TestAMenuSaysTheTextItOpensOver(t *testing.T) {
	win := platform.NewWindow()
	backend := &popper{can: true}
	win.Attach(backend)
	items := []*menu.Item{menu.NewItem("Copy")}

	win.PopUpMenu(items, geom.Vec2{})
	assert.Empty(t, backend.shown.SelectedText())

	win.PopUpMenu(items, geom.Vec2{}, platform.SelectedText("serendipity"))
	assert.Equal(t, "serendipity", backend.shown.SelectedText())
}

func TestAWindowWithNoMenuOfTheSystemsPopsUpNone(t *testing.T) {
	refusing := platform.NewWindow()
	refusing.Attach(&popper{})
	blindWindow := platform.NewWindow()
	blindWindow.Attach(&blind{})
	items := []*menu.Item{menu.NewItem("Copy")}

	assert.False(t, platform.NewWindow().PopUpMenu(items, geom.Vec2{}), "a window not open: the program draws its own")
	assert.False(t, refusing.PopUpMenu(items, geom.Vec2{}), "a backend that cannot now")
	assert.False(t, blindWindow.PopUpMenu(items, geom.Vec2{}), "a backend with no menus of its own")
	assert.Empty(t, refusing.TakeClosedPopUps())
}

func TestAnItemCarriesItsIcon(t *testing.T) {
	icon := image.NewRGBA(image.Rect(0, 0, 16, 16))

	it := menu.NewItem("Copy", menu.Icon(icon))

	assert.Equal(t, image.Image(icon), it.Icon())
	assert.Nil(t, menu.NewItem("Paste").Icon())
}
