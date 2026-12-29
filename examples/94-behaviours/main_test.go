package main

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/align"
	"github.com/lantervale/ember/world"
)

func TestBehavioursLineUp(t *testing.T) {
	for _, name := range names() {
		t.Run(name, func(t *testing.T) {
			doc := page(behaviours()[name])
			doc.Layout(geom.V2(windowWidth, windowHeight))

			assert.Empty(t, align.Check(doc))
			assert.Empty(t, doc.Warnings())
		})
	}
}

func TestTheCardIsBoughtByAClickAndByEnter(t *testing.T) {
	s := show(press)
	card := s.doc.ByID("lantern")

	s.click(card)
	assert.Contains(t, card.Text(), "1 owned")

	s.key(input.KeyEnter)
	assert.Contains(t, card.Text(), "2 owned")
}

func TestTheTorchIsLitAndPutOutByAClickAndBySpace(t *testing.T) {
	s := show(check)
	torch := s.doc.ByID("torch")
	assert.True(t, s.doc.Checked(torch))

	s.click(torch)
	assert.False(t, s.doc.Checked(torch))
	assert.Contains(t, torch.Text(), "out")

	s.key(input.KeySpace)
	assert.True(t, s.doc.Checked(torch))
	assert.Contains(t, torch.Text(), "lit")
}

func TestAClickOnTheSettingsWordsChecksItsBox(t *testing.T) {
	s := show(setting)
	row := s.doc.ByID("row")
	box := s.doc.ByID("fullscreen")
	words := row.Children()[0]

	s.click(words)
	assert.True(t, s.doc.Checked(box))
	assert.True(t, s.doc.Focused(box))

	s.click(box)
	assert.False(t, s.doc.Checked(box))
}

func TestTheTagIsRenamedInPlace(t *testing.T) {
	s := show(naming)
	tag := s.doc.ByID("tag")
	assert.Equal(t, "Ember of dawn", s.doc.Value(tag))

	s.click(tag)
	toLineEnd(s.win.Input(), s.key)
	for _, letter := range " II" {
		s.win.Input().AddText(letter)
	}
	s.w.RunFrames(2)

	assert.Equal(t, "Ember of dawn II", s.doc.Value(tag))
}

func TestANoteIsAddedOnALineOfItsOwn(t *testing.T) {
	s := show(noting)
	page := s.doc.ByID("page")

	s.click(page)
	s.key(input.KeyDown)
	s.key(input.KeyDown)
	toLineEnd(s.win.Input(), s.key)
	s.key(input.KeyEnter)
	for _, letter := range "Go." {
		s.win.Input().AddText(letter)
	}
	s.w.RunFrames(2)

	assert.Equal(t, "Find the old well.\nBring a rope.\nGo.", s.doc.Value(page))
}

func TestThePriceIsSteppedAndHeldInItsBounds(t *testing.T) {
	s := show(pricing)
	price := s.doc.ByID("price")

	s.click(price)
	s.key(input.KeyUp)
	assert.Equal(t, "20", s.doc.Value(price))

	toLineEnd(s.win.Input(), s.key)
	s.win.Input().AddText('0')
	s.key(input.KeyEnter)
	assert.Equal(t, "100", s.doc.Value(price), "200 typed")
}

func TestTheClassIsChosenFromItsList(t *testing.T) {
	s := show(calling)
	class := s.doc.ByID("class")
	assert.Equal(t, -1, s.doc.Selected(class))

	s.click(class)
	s.key(input.KeyDown)
	s.key(input.KeyEnter)

	assert.Equal(t, "mage", s.doc.Value(class))
}

func TestTheQuestShowsItsTextOnceItsTitleIsPressed(t *testing.T) {
	s := show(questing)
	quest := s.doc.ByID("quest")
	closed := s.doc.BorderBox(quest).H

	s.click(s.doc.ByID("quest-title"))

	assert.True(t, s.doc.Open(quest))
	assert.Greater(t, s.doc.BorderBox(quest).H, closed)
	assert.Empty(t, align.Check(s.doc))
}

func TestTheFrameShowsItsPictureThreeTimesItsSize(t *testing.T) {
	s := show(framing)
	frame := s.doc.ByID("frame")

	assert.InDelta(t, 72, s.doc.BorderBox(frame).W, 0.01)
	assert.InDelta(t, 72, s.doc.BorderBox(frame).H, 0.01, "its height keeps the picture's ratio")
	assert.Empty(t, s.doc.Warnings())
}

func TestTheBarFillsByItsValue(t *testing.T) {
	s := show(loading)
	bar := s.doc.ByID("loading")
	fill := bar.Children()[0]
	whole := s.doc.BorderBox(bar).W - 2
	assert.InDelta(t, 0.4*whole, s.doc.BorderBox(fill).W, 0.01)

	bar.SetAttr("value", "75")
	s.w.RunFrames(2)
	assert.InDelta(t, 0.75*whole, s.doc.BorderBox(fill).W, 0.01)

	bar.RemoveAttr("value")
	s.w.RunFrames(2)
	assert.InDelta(t, whole, s.doc.BorderBox(fill).W, 0.01, "with no value it is full and faded")
}

func TestTheQuestionOpensOverThePageAndClosesByAnAnswer(t *testing.T) {
	s := show(quitting)
	question := s.doc.ByID("question")
	assert.False(t, s.doc.Open(question))
	assert.Zero(t, s.doc.BorderBox(question).W)

	s.click(s.doc.ByID("quit"))
	assert.True(t, s.doc.Open(question))
	assert.True(t, s.doc.Focused(s.doc.ByID("answer-stay")))

	s.click(s.doc.ByID("answer-quit"))
	assert.False(t, s.doc.Open(question))
}

func TestTheOpenQuestionLinesUp(t *testing.T) {
	s := show(quitting)
	s.click(s.doc.ByID("quit"))

	assert.Empty(t, align.Check(s.doc))
}

func TestTheVolumesFillFollowsItsValue(t *testing.T) {
	s := show(volume)
	bar := s.doc.ByID("volume")
	fill := bar.Children()[0]

	s.click(bar)
	assert.Equal(t, "50", s.doc.Value(bar))
	assert.InDelta(t, 0.5, s.doc.BorderBox(fill).W/s.doc.BorderBox(bar).W, 0.01)

	s.key(input.KeyRight)
	assert.Equal(t, "51", s.doc.Value(bar))
	width, _ := fill.Attr("style")
	assert.Equal(t, "width: 51%", width)
}

// shown is a behaviour's page in a running World.
type shown struct {
	doc *ui.Document
	win *platform.Window
	w   *world.World
}

func show(build func(*ui.Document) *ui.Node) *shown {
	doc := page(build)
	win := platform.NewWindow(platform.Size(windowWidth, windowHeight))
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(2)

	return &shown{doc: doc, win: win, w: w}
}

func (s *shown) click(n *ui.Node) {
	in := s.win.Input()
	in.SetMouse(s.doc.BorderBox(n).Center())
	s.w.RunFrames(1)
	in.SetMouseButton(input.MouseLeft, true)
	s.w.RunFrames(1)
	in.SetMouseButton(input.MouseLeft, false)
	s.w.RunFrames(2)
}

func (s *shown) key(k input.Key) {
	in := s.win.Input()
	in.SetKey(k, true)
	s.w.RunFrames(1)
	in.SetKey(k, false)
	s.w.RunFrames(2)
}
