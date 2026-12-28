package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/dom"
)

// The styles are worked out once for all the values read after a change, before the
// frame lays out, and not at all while nothing changed.
func TestTheStylesAreWorkedOutOnceForTheReadsAfterAChange(t *testing.T) {
	d := usualDocument()
	first, second := dom.NewElement(dom.P), dom.NewElement(dom.P)
	d.Body().Append(first, second)
	d.Layout(geom.V2(400, 300))
	worked := func(read func()) int {
		before := len(d.costs.now.Runs)
		read()

		return len(d.costs.now.Runs) - before
	}
	readTwice := func() {
		d.restyled()
		d.restyled()
	}

	assert.Zero(t, worked(readTwice), "nothing changed")

	first.AddClass("on")
	assert.Equal(t, 1, worked(readTwice), "a class")
	assert.Zero(t, worked(readTwice), "read again before the layout")

	second.AddClass("on")
	assert.Equal(t, 1, worked(readTwice), "another")

	second.SetText("new")
	assert.LessOrEqual(t, worked(readTwice), 1, "a text")

	d.Layout(geom.V2(400, 300))
	assert.Zero(t, worked(readTwice), "laid out")
}
