package ui

import (
	"fmt"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
)

// loadingRooms are what the pictures of a test are in, each 200 by 60.
func loadingRooms() []string {
	return []string{
		"display: block",
		"display: grid",
		"display: flex",
		"display: flex; flex-direction: column",
	}
}

// loadingPicture is an element whose picture is on its way, and its size in each of the loadingRooms in
// Chrome 158.
type loadingPicture struct {
	build  func(src string) *Node
	chrome [4]geom.Vec2
}

func loadingPictures() map[string]loadingPicture {
	alt := Attr("alt", "Go now")
	wide := Attr("width", "90")
	high := Attr("height", "30")
	button := func(src string, args ...Arg) *Node {
		all := append([]Arg{Attr("type", "image"), Attr("src", src)}, args...)

		return Input(all...)
	}
	nothing := [4]geom.Vec2{{}, {}, {Y: 60}, {X: 200}}
	sized := [4]geom.Vec2{{X: 90, Y: 30}, {X: 90, Y: 30}, {X: 90, Y: 30}, {X: 90, Y: 30}}

	return map[string]loadingPicture{
		"an img": {
			build:  func(src string) *Node { return img(src) },
			chrome: nothing,
		},
		"an img with an alt": {
			build:  func(src string) *Node { return img(src, alt) },
			chrome: nothing,
		},
		"an img with an empty alt": {
			build:  func(src string) *Node { return img(src, Attr("alt", "")) },
			chrome: nothing,
		},
		"an img with an alt, as a block": {
			build:  func(src string) *Node { return img(src, alt, Attr("style", "display: block")) },
			chrome: nothing,
		},
		"an img with an alt and a width": {
			build:  func(src string) *Node { return img(src, alt, wide) },
			chrome: [4]geom.Vec2{{X: 90}, {X: 90}, {X: 90, Y: 60}, {X: 90}},
		},
		"an img with an alt, a width and a height": {
			build:  func(src string) *Node { return img(src, alt, wide, high) },
			chrome: sized,
		},
		"an img with an alt and proportions": {
			build: func(src string) *Node {
				return img(src, alt, Attr("style", "width: 90px; aspect-ratio: 2"))
			},
			chrome: [4]geom.Vec2{{X: 90, Y: 45}, {X: 90, Y: 45}, {X: 90, Y: 60}, {X: 90, Y: 45}},
		},
		"an img with an alt and its attributes' proportions": {
			build: func(src string) *Node {
				return img(src, alt, wide, high, Attr("style", "width: 50px; height: auto"))
			},
			chrome: [4]geom.Vec2{{X: 50, Y: 16.67}, {X: 50, Y: 16.67}, {X: 50, Y: 60}, {X: 50, Y: 16.67}},
		},
		"an img with an alt, sized by its attributes' proportions alone": {
			build: func(src string) *Node {
				return img(src, alt, wide, high, Attr("style", "width: auto; height: auto"))
			},
			chrome: [4]geom.Vec2{{}, {}, {X: 180, Y: 60}, {X: 200, Y: 66.67}},
		},
		"an img with an alt between its insets": {
			build: func(src string) *Node {
				return img(src, alt, Attr("style", "position: absolute; inset: 0"))
			},
		},
		"an image button": {
			build:  func(src string) *Node { return button(src) },
			chrome: nothing,
		},
		"an image button with an alt": {
			build:  func(src string) *Node { return button(src, alt) },
			chrome: nothing,
		},
		"an image button with a width and a height": {
			build:  func(src string) *Node { return button(src, wide, high) },
			chrome: sized,
		},
	}
}

// loadingPage is the picture in each of the loadingRooms.
func loadingPage(picture loadingPicture) []*Node {
	var rooms []*Node
	for i, style := range loadingRooms() {
		room := Div(Attr("style", style))
		room.Append(picture.build(fmt.Sprintf("gone%d.png", i)))
		rooms = append(rooms, room)
	}

	return rooms
}

const loadingCSS = `
	body {
		margin: 0;
	}

	div {
		position: relative;
		width: 200px;
		height: 60px;
	}
`

func TestAPictureOnItsWayHasTheRoomChromeGivesIt(t *testing.T) {
	for name, picture := range loadingPictures() {
		t.Run(name, func(t *testing.T) {
			a := arrive(t, loadingCSS, nil, func() []*Node { return loadingPage(picture) })

			for i, room := range slices.Collect(dom.ChildrenOf(a.d.Body())) {
				e := slices.Collect(dom.ChildrenOf(room))[0]
				at := a.d.BorderBox(e)
				assert.InDelta(t, picture.chrome[i].X, at.W, 0.02, "width, %s", loadingRooms()[i])
				assert.InDelta(t, picture.chrome[i].Y, at.H, 0.02, "height, %s", loadingRooms()[i])
			}
		})
	}
}

func TestAPictureThatFailsTakesTheRoomOfAMissingOne(t *testing.T) {
	for name, picture := range loadingPictures() {
		t.Run(name, func(t *testing.T) {
			build := func() []*Node { return loadingPage(picture) }
			a := arrive(t, loadingCSS, nil, build)
			a.land("gone0.png", "gone1.png", "gone2.png", "gone3.png")

			missing := usualDocument(sheetText(loadingCSS))
			missing.Body().Append(build()...)
			missing.Layout(a.size)
			assert.Equal(t, boxes(missing.tree.Root), boxes(a.d.tree.Root))
		})
	}
}

func TestAPictureThatFailsIsPaintedAgainInABoxOfItsOwnSize(t *testing.T) {
	picture := func() []*Node {
		return []*Node{img("gone.png", Attr("width", "90"), Attr("height", "30"))}
	}
	a := arrive(t, "", nil, picture)
	a.d.replay.repaint = false

	a.land("gone.png")
	assert.True(t, a.d.replay.repaint, "its frame and its icon show")
}

func TestAPictureSizedAsItIsLaidOutShowsThatItFailed(t *testing.T) {
	auto := func() []*Node {
		return []*Node{img("gone.png", Attr("loading", "lazy"), Attr("sizes", "auto"))}
	}
	a := arrive(t, "", nil, auto)
	a.layout()
	e := slices.Collect(dom.ChildrenOf(a.d.Body()))[0]
	assert.True(t, a.d.tree.Of[e].Loading, "no broken icon is drawn for it")

	a.land("gone.png")
	assert.False(t, a.d.tree.Of[e].Loading, "and now one may be")
}

func TestAnElementThatNamesNoPictureWaitsForNone(t *testing.T) {
	alt := Attr("alt", "Go now")
	elements := map[string]func() *Node{
		"an image button":                       func() *Node { return Input(Attr("type", "image"), alt) },
		"an image button without an alt":        func() *Node { return Input(Attr("type", "image")) },
		"an image button with an empty src":     func() *Node { return Input(Attr("type", "image"), Attr("src", ""), alt) },
		"an img without a src, but with an alt": func() *Node { return Img(alt) },
		"an img with an empty src":              func() *Node { return img("", alt) },
	}
	for name, element := range elements {
		t.Run(name, func(t *testing.T) {
			build := func() []*Node { return []*Node{element()} }
			a := arrive(t, loadingCSS, nil, build)

			missing := usualDocument(sheetText(loadingCSS))
			missing.Body().Append(build()...)
			missing.Layout(a.size)

			at := a.d.BorderBox(slices.Collect(dom.ChildrenOf(a.d.Body()))[0])
			assert.Positive(t, at.W, "its icon or its alternative text stands for it")
			assert.Equal(t, boxes(missing.tree.Root), boxes(a.d.tree.Root))
		})
	}
}
