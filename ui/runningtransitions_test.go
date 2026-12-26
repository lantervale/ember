package ui_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"
)

func TestAProgramListsAndSeeksAnElementsTransitions(t *testing.T) {
	win := platform.NewWindow(platform.Size(320, 200))
	doc := usual.Document(css.CSS(".card { width: 10px; transition: width 1s linear }" +
		" .card.wide { width: 110px }"))
	card := html.Div(ui.Class("card"))
	doc.Body().Append(card)
	win.Add(doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(1)

	card.AddClass("wide")
	w.RunFrames(1)
	running := doc.TransitionsOf(card)
	require.Len(t, running, 1)
	seeked := doc.SeekTransition(card, "width", 0.5)
	width, _ := css.ComputedValue(doc, card, "width")

	assert.Equal(t, "width", running[0].Property)
	assert.InDelta(t, 1, running[0].Duration, 0.001)
	assert.True(t, seeked)
	assert.Equal(t, "60px", width)
	assert.False(t, doc.SeekTransition(card, "height", 0.5), "no transition of height runs")
}

func TestATransitionSeekedToItsEndTellsItEnded(t *testing.T) {
	win := platform.NewWindow(platform.Size(320, 200))
	doc := usual.Document(css.CSS(".card { width: 10px; transition: width 1s linear }" +
		" .card.wide { width: 110px }"))
	card := html.Div(ui.Class("card"))
	doc.Body().Append(card)
	win.Add(doc)
	w := ember.New().AddEntities(win)
	var ended world.Reader[ui.TransitionEnded]
	w.RunFrames(1)

	card.AddClass("wide")
	w.RunFrames(1)
	doc.SeekTransition(card, "width", 1)
	_, _ = css.ComputedValue(doc, card, "width")
	var ends []ui.TransitionEnded
	for range 2 {
		w.RunFrames(1)
		ends = slices.AppendSeq(ends, ended.Read(w))
	}

	assert.Len(t, ends, 1)
}
