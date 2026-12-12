package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
)

func TestADeadSelectorMatchesNothingAndItsNotEverything(t *testing.T) {
	para := ui.P(ui.ID("para"))
	d := ui.NewDocument(ui.BrowserSheets(), ui.CSS(`p { width: 10px; height: 10px; margin-top: 10px; left: 10px }
video, p.other { width: 20px }
p:not(video) { height: 20px }
p:is(video, .other) { margin-top: 20px }
p:has(video) { left: 20px }`))
	d.Body().Append(para)
	d.Layout(geom.V2(800, 600))

	width, _ := d.ComputedValue(para, "width")
	height, _ := d.ComputedValue(para, "height")
	margin, _ := d.ComputedValue(para, "margin-top")
	left, _ := d.ComputedValue(para, "left")

	assert.Equal(t, "10px", width, "a dead selector matches nothing")
	assert.Equal(t, "20px", height, ":not() of a dead selector matches everything")
	assert.Equal(t, "10px", margin, ":is() of a dead selector alone matches nothing")
	assert.Equal(t, "10px", left, ":has() of a dead selector matches nothing")
}
