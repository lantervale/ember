package ui_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
)

func TestATransitionTellsItRanStartedAndEnded(t *testing.T) {
	win := platform.NewWindow(platform.Size(320, 200))
	doc := usual.Document(css.CSS(".card { width: 10px; transition: width 0.25s 0.1s } .card.wide { width: 100px }"))
	card := html.Div(ui.Class("card"))
	doc.Body().Append(card)
	win.Add(doc)
	w := ember.New().AddEntities(win)
	var ran world.Reader[ui.TransitionRan]
	var started world.Reader[ui.TransitionStarted]
	var ended world.Reader[ui.TransitionEnded]
	w.RunFrames(1)

	card.AddClass("wide")
	var runs []ui.TransitionRan
	var starts []ui.TransitionStarted
	var ends []ui.TransitionEnded
	for range 40 {
		w.RunFrames(1)
		runs = slices.AppendSeq(runs, ran.Read(w))
		starts = slices.AppendSeq(starts, started.Read(w))
		ends = slices.AppendSeq(ends, ended.Read(w))
	}

	assert.Equal(t, []ui.TransitionRan{{Node: card, Property: "width"}}, runs)
	assert.Equal(t, []ui.TransitionStarted{{Node: card, Property: "width"}}, starts)
	assert.Equal(t, []ui.TransitionEnded{{Node: card, Property: "width", Elapsed: 0.25}}, ends)
}

func TestATransitionReplacedBeforeItsEndIsCanceled(t *testing.T) {
	win := platform.NewWindow(platform.Size(320, 200))
	doc := usual.Document(css.CSS(".card { width: 10px; transition: width 1s } .card.wide { width: 100px }"))
	card := html.Div(ui.Class("card"))
	doc.Body().Append(card)
	win.Add(doc)
	w := ember.New().AddEntities(win)
	var canceled world.Reader[ui.TransitionCanceled]
	w.RunFrames(1)

	card.AddClass("wide")
	w.RunFrames(10)
	card.RemoveClass("wide")
	var cancels []ui.TransitionCanceled
	for range 2 {
		w.RunFrames(1)
		cancels = slices.AppendSeq(cancels, canceled.Read(w))
	}

	assert.Len(t, cancels, 1)
	assert.Equal(t, "width", cancels[0].Property)
}

func TestATransitionOfAnElementMadeDisplayNoneIsCanceledNotEnded(t *testing.T) {
	win := platform.NewWindow(platform.Size(320, 200))
	doc := usual.Document(css.CSS(".card { width: 10px; transition: width 0.1s } .card.wide { width: 100px }" +
		" .card.gone { display: none }"))
	card := html.Div(ui.Class("card"))
	doc.Body().Append(card)
	win.Add(doc)
	w := ember.New().AddEntities(win)
	var canceled world.Reader[ui.TransitionCanceled]
	var ended world.Reader[ui.TransitionEnded]
	w.RunFrames(1)

	card.AddClass("wide")
	w.RunFrames(2)
	card.AddClass("gone")
	var cancels []ui.TransitionCanceled
	var ends []ui.TransitionEnded
	for range 20 {
		w.RunFrames(1)
		cancels = slices.AppendSeq(cancels, canceled.Read(w))
		ends = slices.AppendSeq(ends, ended.Read(w))
	}

	assert.Len(t, cancels, 1)
	assert.Empty(t, ends)
}
