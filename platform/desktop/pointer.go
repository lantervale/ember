package desktop

import (
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/platform"
)

// placePointer moves win's pointer to x, y, which a drag may take out of the window.
func placePointer(win *platform.Window, x, y float64) {
	in := win.Input()
	at := geom.V2(float32(x), float32(y))
	size := win.Size()
	content := geom.Rect{
		W: size.X,
		H: size.Y,
	}

	in.SetMouse(at)
	in.SetPointerInside(in.PointerLocked() || content.Contains(at))
}
