package main

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"
)

func TestAPictureTakesNoFocus(t *testing.T) {
	frame := ui.Element("wall-frame", ui.ShowPicture(), ui.Attr("alt", "A framed panel"))
	first := html.Input(ui.Type("text"))
	s := stageOf(first, frame)
	s.click(first)

	s.key(input.KeyTab)

	assert.False(t, s.doc.Focused(frame))
}

func TestAnImgGivenPressPressesAndShowsNoPicture(t *testing.T) {
	var pressed counter
	img := html.Img(ui.Press(), ui.Attr("alt", "Lantern"), ui.Text("x"), ui.OnClick(pressed.call))
	s := stageOf(img)

	s.click(img)

	assert.Equal(t, "press", ui.BehaviourOf(img).String())
	assert.Equal(t, 1, pressed.n)
}

func TestAPictureOnePressesIsAnElementThatPressesWithThePictureInIt(t *testing.T) {
	var pressed counter
	picture := html.Img(ui.Attr("alt", "Lantern"))
	card := ui.Element("shop-card", ui.Press(), ui.Text("x"), ui.OnClick(pressed.call), picture)
	s := stageOf(card)

	s.click(card)

	assert.Equal(t, 1, pressed.n)
	assert.Equal(t, "picture", ui.BehaviourOf(picture).String())
}

func pictureStage(nodes ...*ui.Node) *stage {
	return stageWith([]ui.DocumentOption{ui.Images(sheets)}, nodes...)
}

func TestAPictureIsAsBigAsItsPictureOrWhatTheStyleGivesKeepingItsRatio(t *testing.T) {
	natural := ui.Element("wall-frame", ui.ShowPicture(), ui.Attr("src", "panel.png"), ui.Attr("alt", "A panel"))
	wide := ui.Element(
		"wall-frame",
		ui.ShowPicture(),
		ui.Attr("src", "panel.png"),
		ui.Attr("alt", "A panel"),
		css.Style("width: 72px"),
	)
	s := pictureStage(natural, wide)

	assert.InDelta(t, 24, s.doc.BorderBox(natural).W, 0.01)
	assert.InDelta(t, 24, s.doc.BorderBox(natural).H, 0.01)
	assert.InDelta(t, 72, s.doc.BorderBox(wide).W, 0.01)
	assert.InDelta(t, 72, s.doc.BorderBox(wide).H, 0.01, "its ratio is kept where one side is set")
}

func TestWhatIsInsideAPictureIsNotShown(t *testing.T) {
	caption := html.Span(ui.Text("A long caption that would be wide"))
	frame := ui.Element("wall-frame", ui.ShowPicture(), ui.Attr("src", "panel.png"), ui.Attr("alt", "A panel"), caption)
	s := pictureStage(frame)

	assert.InDelta(t, 24, s.doc.BorderBox(frame).W, 0.01)
	assert.Zero(t, s.doc.BorderBox(caption).W)
}
