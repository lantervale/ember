package main

import (
	"github.com/lantervale/ember/camera"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/kit"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/render"
	"github.com/lantervale/ember/scene"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
	"github.com/lantervale/ember/ui/style"
	"github.com/lantervale/ember/world"
)

// newSceneWindow is the primary window, added first, with its label and
// an orbit camera, which reads this window's mouse and draws in it because
// it is the window's child. Closing it leaves the map open: the program
// ends with its last window.
func newSceneWindow() *platform.Window {
	w := platform.NewWindow(
		platform.Title("ember · scene"),
		platform.Size(900, 600),
		platform.Position(60, 80),
		platform.Closing(platform.CloseQuitsIfLast),
	)
	w.Add(
		camera.NewOrbit(camera.Distance(11), camera.Angles(0.64, 0.46)),
		newLabel("scene"),
	)
	return w
}

// newMapWindow opens a second window with its own camera, looking down on
// the scene, and its own label. Both are the window's children, so they
// show in it and leave with it.
func newMapWindow() *platform.Window {
	w := platform.NewWindow(
		platform.Title("ember · map"),
		platform.Size(400, 400),
		platform.Position(980, 80),
		platform.Closing(platform.CloseQuitsIfLast),
	)
	w.Add(
		&Eye{world.NewBasic(), scene.At(0, 20, 0.01).LookingAt(geom.Zero3), render.Camera{OrthoHeight: 12}},
		newLabel("map"),
	)
	return w
}

// newLabel is a window's label: a kit Label in a Document of its own,
// padded 16 points from the corner.
func newLabel(text string) *ui.Document {
	padded := style.Rule(
		selector.Tag("body"),
		style.Padding(style.Px(16)),
	)
	doc := ui.NewDocument(
		ui.Defaults(
			html.Defaults(),
			kit.Base(),
			html.Controls(),
		),
		kit.Theme(),
		ui.Styles(style.Sheet("page", padded)),
	)
	doc.Body().Append(kit.Label(text))
	return doc
}
