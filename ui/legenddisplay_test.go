package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
)

func TestALegendsStartingStyleIsBlockifiedSoItsDisplayDoesNotMove(t *testing.T) {
	win := platform.NewWindow(platform.Size(320, 200))
	doc := usual.Document(css.CSS("legend { transition: display 1s step-end allow-discrete }" +
		" @starting-style { legend { display: inline } }"))
	legend := html.Legend()
	doc.Body().Append(legend)
	win.Add(doc)
	w := ember.New().AddEntities(win)

	w.RunFrames(2)

	assert.Empty(t, doc.TransitionsOf(legend))
}
